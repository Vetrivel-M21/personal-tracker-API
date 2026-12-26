package api

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	maxLocationPartLen    = 120
	maxLocationSuggestLen = 10
	suggestRateLimitPerMin = 30
)

// stripControlAndTrim removes Unicode control characters and trims surrounding whitespace.
func stripControlAndTrim(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
	}
	return strings.TrimSpace(b.String())
}

// validateCountryCode validates and normalizes an ISO 3166-1 alpha-2 country code.
func validateCountryCode(raw string) (string, error) {
	cleaned := strings.ToUpper(stripControlAndTrim(raw))
	if len(cleaned) != 2 {
		return "", errors.New("country_code must be a 2-letter ISO alpha-2 code")
	}
	for i := 0; i < 2; i++ {
		if cleaned[i] < 'A' || cleaned[i] > 'Z' {
			return "", errors.New("country_code must be a 2-letter ISO alpha-2 code")
		}
	}
	return cleaned, nil
}

// validateLocationPart strips control characters, trims, and enforces length limits.
func validateLocationPart(raw, field string) (string, error) {
	cleaned := stripControlAndTrim(raw)
	if cleaned == "" {
		return "", errors.New(field + " cannot be empty")
	}
	if len([]rune(cleaned)) > maxLocationPartLen {
		return "", errors.New(field + " must be 120 characters or fewer")
	}
	return cleaned, nil
}

// asciiFoldSlug folds Unicode accents to ASCII, lowercases, and normalizes
// non-alphanumeric runs to single hyphens.
func asciiFoldSlug(s string) string {
	decomposed := norm.NFD.String(stripControlAndTrim(s))
	var b strings.Builder
	b.Grow(len(decomposed))
	prevHyphen := false
	for _, r := range decomposed {
		if unicode.Is(unicode.Mn, r) {
			continue
		}
		r = unicode.ToLower(r)
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevHyphen = false
		} else if !prevHyphen && b.Len() > 0 {
			b.WriteByte('-')
			prevHyphen = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

// computeCityKey builds the canonical lowercase ASCII-folded slug of country|region|city.
// Returns nil if city is nil or empty after normalization.
func computeCityKey(countryCode, region, city *string) *string {
	if city == nil {
		return nil
	}
	citySlug := asciiFoldSlug(*city)
	if citySlug == "" {
		return nil
	}
	var countrySlug, regionSlug string
	if countryCode != nil {
		countrySlug = asciiFoldSlug(*countryCode)
	}
	if region != nil {
		regionSlug = asciiFoldSlug(*region)
	}
	key := countrySlug + "|" + regionSlug + "|" + citySlug
	if len(key) > 191 {
		key = key[:191]
	}
	return &key
}

// escapeLikePrefix escapes SQL LIKE wildcards (\, %, _) for safe prefix matching.
func escapeLikePrefix(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

type locationSuggestParams struct {
	Type        string
	CountryCode *string
	Query       string
}

func parseLocationSuggestParams(r *http.Request) (locationSuggestParams, error) {
	q := r.URL.Query()
	locType := strings.ToLower(strings.TrimSpace(q.Get("type")))
	if locType != "region" && locType != "city" && locType != "place" {
		return locationSuggestParams{}, errors.New("type must be 'region', 'city', or 'place'")
	}

	var ccPtr *string
	if rawCC := strings.TrimSpace(q.Get("country_code")); rawCC != "" {
		cc, err := validateCountryCode(rawCC)
		if err != nil {
			return locationSuggestParams{}, err
		}
		ccPtr = &cc
	}

	prefix := stripControlAndTrim(q.Get("q"))
	if len([]rune(prefix)) > maxLocationPartLen {
		return locationSuggestParams{}, errors.New("q must be 120 characters or fewer")
	}

	return locationSuggestParams{
		Type:        locType,
		CountryCode: ccPtr,
		Query:       prefix,
	}, nil
}

// handleLocationSuggest returns up to 10 distinct visible region or city values
// matching a prefix query.
func (s *Server) handleLocationSuggest(w http.ResponseWriter, r *http.Request) {
	params, err := parseLocationSuggestParams(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if s.limiter != nil {
		key := r.RemoteAddr
		if uid, ok := userIDFromContext(r.Context()); ok && uid != "" {
			key = "user:" + uid
		}
		allowed, _ := s.limiter.Allow("suggest:"+key, suggestRateLimitPerMin, time.Minute)
		if !allowed {
			writeError(w, http.StatusTooManyRequests, "too many location suggest requests, please slow down")
			return
		}
	}

	photonPlaces, photonErr := s.fetchPhotonPlaces(r.Context(), params)
	if photonErr != nil {
		s.logPhotonFallback(photonErr)
	}

	var dbSuggestions []string
	if s.pool != nil && len(photonPlaces) < maxLocationSuggestLen {
		col := "region"
		if params.Type == "city" || params.Type == "place" {
			col = "city"
		}
		escapedPrefix := escapeLikePrefix(params.Query)

		query := `SELECT DISTINCT ` + col + `
		FROM users
		WHERE profile_private = false
		  AND location_visible = true
		  AND ` + col + ` IS NOT NULL
		  AND ` + col + ` <> ''
		  AND (? IS NULL OR country_code = ?)
		  AND (? = '' OR ` + col + ` LIKE CONCAT(?, '%'))
		ORDER BY ` + col + ` ASC
		LIMIT ?`

		rows, err := s.pool.Query(r.Context(), query,
			params.CountryCode, params.CountryCode,
			escapedPrefix, escapedPrefix,
			maxLocationSuggestLen,
		)
		if err != nil {
			if len(photonPlaces) == 0 {
				writeError(w, http.StatusInternalServerError, "failed to load location suggestions")
				return
			}
		} else {
			defer rows.Close()
			dbSuggestions = make([]string, 0, maxLocationSuggestLen)
			for rows.Next() {
				var val string
				if err := rows.Scan(&val); err != nil {
					if len(photonPlaces) == 0 {
						writeError(w, http.StatusInternalServerError, "failed to scan location suggestion")
						return
					}
					break
				}
				dbSuggestions = append(dbSuggestions, val)
			}
			if err := rows.Err(); err != nil && len(photonPlaces) == 0 {
				writeError(w, http.StatusInternalServerError, "failed to load location suggestions")
				return
			}
		}
	}

	suggestions, places := mergeLocationResults(photonPlaces, dbSuggestions, params.Type, params.CountryCode)
	writeJSON(w, http.StatusOK, map[string]any{
		"type":        params.Type,
		"suggestions": suggestions,
		"places":      places,
	})
}


