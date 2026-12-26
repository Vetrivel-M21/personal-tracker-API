package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultPhotonAPIURL   = "https://photon.komoot.io/api"
	photonRequestTimeout  = 4 * time.Second
	photonMaxResponseSize = 256 * 1024 // 256 KiB safety cap
	photonFetchLimit      = 15
	locationCacheTTL      = 24 * time.Hour
	locationCacheMaxItems = 1024
	minPhotonQueryRunes   = 2
	photonUserAgent       = "E-Ranker/1.0 (+https://aurafits.arminfo.in)"
)

// LocationPlace represents a standardized city/region/country suggestion
// returned by GET /api/locations/suggest without exposing GPS coordinates.
type LocationPlace struct {
	Name        string `json:"name"`
	CountryCode string `json:"country_code,omitempty"`
	Region      string `json:"region,omitempty"`
	City        string `json:"city,omitempty"`
	Label       string `json:"label"`
}

type locationCache struct {
	mu      sync.RWMutex
	entries map[string]locCacheEntry
}

type locCacheEntry struct {
	places    []LocationPlace
	expiresAt time.Time
}

func newLocationCache() *locationCache {
	return &locationCache{
		entries: make(map[string]locCacheEntry),
	}
}

func (c *locationCache) get(key string) ([]LocationPlace, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.RLock()
	ent, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || time.Now().After(ent.expiresAt) {
		return nil, false
	}
	copied := make([]LocationPlace, len(ent.places))
	copy(copied, ent.places)
	return copied, true
}

func (c *locationCache) set(key string, places []LocationPlace) {
	if c == nil {
		return
	}
	copied := make([]LocationPlace, len(places))
	copy(copied, places)
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= locationCacheMaxItems {
		now := time.Now()
		for k, v := range c.entries {
			if now.After(v.expiresAt) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= locationCacheMaxItems {
			clear(c.entries)
		}
	}
	c.entries[key] = locCacheEntry{
		places:    copied,
		expiresAt: time.Now().Add(locationCacheTTL),
	}
}

func newPhotonHTTPClient() *http.Client {
	return &http.Client{
		Timeout: photonRequestTimeout,
	}
}

// photonFeatureCollection mirrors the subset of Photon's GeoJSON response we consume.
// Coordinates/geometry are intentionally omitted so raw lat/lng are never parsed or stored.
type photonFeatureCollection struct {
	Features []struct {
		Properties struct {
			Name        string `json:"name"`
			CountryCode string `json:"countrycode"`
			State       string `json:"state"`
			City        string `json:"city"`
			County      string `json:"county"`
			OSMValue    string `json:"osm_value"`
			Type        string `json:"type"`
		} `json:"properties"`
	} `json:"features"`
}

func (s *Server) photonEnabled() bool {
	if s.cfg == nil {
		return false
	}
	return s.cfg.PhotonEnabled && strings.TrimSpace(s.cfg.PhotonAPIURL) != ""
}

func (s *Server) fetchPhotonPlaces(ctx context.Context, params locationSuggestParams) ([]LocationPlace, error) {
	if len([]rune(params.Query)) < minPhotonQueryRunes || !s.photonEnabled() {
		return nil, nil
	}

	ccKey := ""
	if params.CountryCode != nil {
		ccKey = *params.CountryCode
	}
	cacheKey := fmt.Sprintf("%s|%s|%s", params.Type, ccKey, strings.ToLower(params.Query))
	if cached, ok := s.locCache.get(cacheKey); ok {
		return cached, nil
	}

	baseURL := strings.TrimRight(strings.TrimSpace(s.cfg.PhotonAPIURL), "/")
	if baseURL == "" {
		baseURL = defaultPhotonAPIURL
	}
	u, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	q.Set("q", params.Query)
	q.Set("lang", "en")
	q.Set("limit", fmt.Sprintf("%d", photonFetchLimit))
	if params.Type == "region" {
		q.Add("osm_tag", "place:state")
		q.Add("osm_tag", "place:province")
		q.Add("osm_tag", "place:region")
		q.Add("osm_tag", "boundary:administrative")
	} else if params.Type == "city" {
		q.Add("osm_tag", "place:city")
		q.Add("osm_tag", "place:town")
		q.Add("osm_tag", "place:village")
		q.Add("osm_tag", "place:municipality")
		q.Add("osm_tag", "place:district")
	} else {
		q.Add("osm_tag", "place:city")
		q.Add("osm_tag", "place:town")
		q.Add("osm_tag", "place:village")
		q.Add("osm_tag", "place:state")
		q.Add("osm_tag", "place:region")
		q.Add("osm_tag", "place:district")
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", photonUserAgent)

	client := s.photonClient
	if client == nil {
		client = newPhotonHTTPClient()
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("photon returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, photonMaxResponseSize))
	if err != nil {
		return nil, err
	}

	var fc photonFeatureCollection
	if err := json.Unmarshal(body, &fc); err != nil {
		return nil, err
	}

	places := parsePhotonPlaces(fc, params)
	s.locCache.set(cacheKey, places)
	return places, nil
}

func truncateLocationPart(raw string) string {
	cleaned := stripControlAndTrim(raw)
	runes := []rune(cleaned)
	if len(runes) > maxLocationPartLen {
		cleaned = strings.TrimSpace(string(runes[:maxLocationPartLen]))
	}
	return cleaned
}

func isRegionOSMValue(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "state", "province", "region", "administrative", "county":
		return true
	default:
		return false
	}
}

func isCityOSMValue(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "city", "town", "village", "municipality", "district", "borough", "suburb":
		return true
	default:
		return false
	}
}

func formatPlaceLabel(city, region, countryCode string) string {
	parts := make([]string, 0, 3)
	for _, p := range []string{city, region, countryCode} {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		dup := false
		for _, existing := range parts {
			if strings.EqualFold(existing, p) {
				dup = true
				break
			}
		}
		if !dup {
			parts = append(parts, p)
		}
	}
	return strings.Join(parts, ", ")
}

func parsePhotonPlaces(fc photonFeatureCollection, params locationSuggestParams) []LocationPlace {
	out := make([]LocationPlace, 0, maxLocationSuggestLen)
	seen := make(map[string]struct{}, maxLocationSuggestLen)

	for _, feat := range fc.Features {
		if len(out) >= maxLocationSuggestLen {
			break
		}
		p := feat.Properties
		cc := strings.ToUpper(truncateLocationPart(p.CountryCode))
		if len(cc) != 2 {
			cc = ""
		}
		if params.CountryCode != nil && cc != *params.CountryCode {
			continue
		}

		name := truncateLocationPart(p.Name)
		state := truncateLocationPart(p.State)
		city := truncateLocationPart(p.City)
		county := truncateLocationPart(p.County)
		osmVal := strings.ToLower(strings.TrimSpace(p.OSMValue))

		var place LocationPlace
		switch params.Type {
		case "region":
			region := state
			if region == "" && (isRegionOSMValue(osmVal) || strings.EqualFold(p.Type, "state")) {
				region = name
			}
			if region == "" {
				continue
			}
			place = LocationPlace{
				Name:        region,
				CountryCode: cc,
				Region:      region,
				Label:       formatPlaceLabel("", region, cc),
			}
			dedupKey := asciiFoldSlug(region) + "|" + cc
			if dedupKey == "|" {
				continue
			}
			if _, exists := seen[dedupKey]; exists {
				continue
			}
			seen[dedupKey] = struct{}{}

		case "city":
			resolvedCity := city
			if resolvedCity == "" && (isCityOSMValue(osmVal) || strings.EqualFold(p.Type, "city") || strings.EqualFold(p.Type, "district")) {
				resolvedCity = name
			}
			if resolvedCity == "" {
				continue
			}
			region := state
			if region == "" {
				region = county
			}
			place = LocationPlace{
				Name:        resolvedCity,
				CountryCode: cc,
				Region:      region,
				City:        resolvedCity,
				Label:       formatPlaceLabel(resolvedCity, region, cc),
			}
			dedupKey := asciiFoldSlug(resolvedCity) + "|" + asciiFoldSlug(region) + "|" + cc
			if _, exists := seen[dedupKey]; exists {
				continue
			}
			seen[dedupKey] = struct{}{}

		case "place":
			resolvedCity := city
			region := state
			if isRegionOSMValue(osmVal) || strings.EqualFold(p.Type, "state") {
				if region == "" {
					region = name
				}
			} else if resolvedCity == "" && name != "" {
				resolvedCity = name
			}
			if resolvedCity == "" && region == "" {
				continue
			}
			if region == "" && county != "" && !strings.EqualFold(county, resolvedCity) {
				region = county
			}
			displayName := resolvedCity
			if displayName == "" {
				displayName = region
			}
			place = LocationPlace{
				Name:        displayName,
				CountryCode: cc,
				Region:      region,
				City:        resolvedCity,
				Label:       formatPlaceLabel(resolvedCity, region, cc),
			}
			dedupKey := asciiFoldSlug(resolvedCity) + "|" + asciiFoldSlug(region) + "|" + cc
			if _, exists := seen[dedupKey]; exists {
				continue
			}
			seen[dedupKey] = struct{}{}
		}

		out = append(out, place)
	}
	return out
}

func mergeLocationResults(photonPlaces []LocationPlace, dbSuggestions []string, locType string, countryCode *string) ([]string, []LocationPlace) {
	suggestions := make([]string, 0, maxLocationSuggestLen)
	places := make([]LocationPlace, 0, maxLocationSuggestLen)
	seenSuggestions := make(map[string]struct{}, maxLocationSuggestLen)
	seenPlaces := make(map[string]struct{}, maxLocationSuggestLen)

	addSuggestion := func(s string) {
		s = truncateLocationPart(s)
		if s == "" || len(suggestions) >= maxLocationSuggestLen {
			return
		}
		k := asciiFoldSlug(s)
		if k == "" {
			k = strings.ToLower(s)
		}
		if _, exists := seenSuggestions[k]; exists {
			return
		}
		seenSuggestions[k] = struct{}{}
		suggestions = append(suggestions, s)
	}

	addPlace := func(p LocationPlace) {
		if len(places) >= maxLocationSuggestLen || p.Name == "" {
			return
		}
		k := asciiFoldSlug(p.City) + "|" + asciiFoldSlug(p.Region) + "|" + p.CountryCode + "|" + asciiFoldSlug(p.Name)
		if _, exists := seenPlaces[k]; exists {
			return
		}
		seenPlaces[k] = struct{}{}
		places = append(places, p)
	}

	for _, p := range photonPlaces {
		addPlace(p)
		addSuggestion(p.Name)
	}

	cc := ""
	if countryCode != nil {
		cc = *countryCode
	}
	for _, s := range dbSuggestions {
		addSuggestion(s)
		if locType == "region" {
			addPlace(LocationPlace{
				Name:        s,
				CountryCode: cc,
				Region:      s,
				Label:       formatPlaceLabel("", s, cc),
			})
		} else {
			addPlace(LocationPlace{
				Name:        s,
				CountryCode: cc,
				City:        s,
				Label:       formatPlaceLabel(s, "", cc),
			})
		}
	}

	return suggestions, places
}

func (s *Server) logPhotonFallback(err error) {
	if err != nil {
		log.Printf("location suggest photon fallback: %v", err)
	}
}

