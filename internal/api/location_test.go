package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestValidateCountryCode(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{"us", "US", false},
		{" IN ", "IN", false},
		{"\x00d\te\n", "DE", false},
		{"", "", true},
		{"U", "", true},
		{"USA", "", true},
		{"U1", "", true},
		{"12", "", true},
	}
	for _, tc := range cases {
		got, err := validateCountryCode(tc.in)
		if (err != nil) != tc.wantErr {
			t.Errorf("validateCountryCode(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
			continue
		}
		if got != tc.want {
			t.Errorf("validateCountryCode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidateLocationPart(t *testing.T) {
	got, err := validateLocationPart("  \x00São Paulo\n\t ", "city")
	if err != nil || got != "São Paulo" {
		t.Fatalf("expected 'São Paulo', got %q (err=%v)", got, err)
	}

	if _, err := validateLocationPart("   \x00\t  ", "region"); err == nil {
		t.Errorf("expected error for empty/control-only region")
	}

	tooLong := strings.Repeat("a", maxLocationPartLen+1)
	if _, err := validateLocationPart(tooLong, "city"); err == nil {
		t.Errorf("expected error for > %d chars", maxLocationPartLen)
	}
}

func TestComputeCityKey(t *testing.T) {
	cc := "BR"
	reg := "São Paulo"
	city := "São Paulo"
	key := computeCityKey(&cc, &reg, &city)
	if key == nil || *key != "br|sao-paulo|sao-paulo" {
		t.Errorf("got %v, want 'br|sao-paulo|sao-paulo'", key)
	}

	cc2 := "IN"
	reg2 := "Tamil Nadu"
	city2 := "Chennai"
	key2 := computeCityKey(&cc2, &reg2, &city2)
	if key2 == nil || *key2 != "in|tamil-nadu|chennai" {
		t.Errorf("got %v, want 'in|tamil-nadu|chennai'", key2)
	}

	if computeCityKey(&cc2, &reg2, nil) != nil {
		t.Errorf("expected nil city_key when city is nil")
	}
}

func TestWeekStartUTC(t *testing.T) {
	cases := []struct {
		name string
		in   time.Time
		want time.Time
	}{
		{
			name: "Monday exact 00:00 UTC",
			in:   time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
			want: time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Wednesday afternoon UTC",
			in:   time.Date(2026, 11, 25, 15, 30, 45, 0, time.UTC),
			want: time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Sunday 23:59:59 UTC",
			in:   time.Date(2026, 11, 29, 23, 59, 59, 0, time.UTC),
			want: time.Date(2026, 11, 23, 0, 0, 0, 0, time.UTC),
		},
		{
			name: "Non-UTC timezone converts to UTC week",
			in:   time.Date(2026, 11, 23, 2, 0, 0, 0, time.FixedZone("IST", 5*3600+1800)), // Sunday 20:30 UTC
			want: time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := weekStartUTC(tc.in)
			if !got.Equal(tc.want) {
				t.Errorf("weekStartUTC(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestLeaderboardPagination(t *testing.T) {
	req := httptest.NewRequest("GET", "/api/competition/leaderboard?page=3&page_size=25", nil)
	p, err := parseLeaderboardParams(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Page != 3 || p.PageSize != 25 || p.Limit != 25 || p.Offset != 50 {
		t.Errorf("got page=%d page_size=%d limit=%d offset=%d", p.Page, p.PageSize, p.Limit, p.Offset)
	}

	// Clamping
	reqClamp := httptest.NewRequest("GET", "/api/competition/leaderboard?page=0&page_size=500", nil)
	pClamp, err := parseLeaderboardParams(reqClamp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pClamp.Page != 1 || pClamp.PageSize != maxLeaderboardLimit || pClamp.Offset != 0 {
		t.Errorf("expected clamped page=1 page_size=%d offset=0, got %+v", maxLeaderboardLimit, pClamp)
	}
}

func TestResolveLocationScopeAndPrivacy(t *testing.T) {
	cc := "US"
	reg := "California"
	city := "San Francisco"
	key := computeCityKey(&cc, &reg, &city)

	globalScope := resolveLocationScope(t.Context(), nil, "", leaderboardParams{
		Scope: "global", CountryCode: &cc, Region: &reg, City: &city, CityKey: key,
	})
	if globalScope.CountryCode != nil || globalScope.Region != nil || globalScope.CityKey != nil {
		t.Errorf("global scope should not filter by location: %+v", globalScope)
	}

	countryScope := resolveLocationScope(t.Context(), nil, "", leaderboardParams{
		Scope: "country", CountryCode: &cc, Region: &reg, City: &city, CityKey: key,
	})
	if countryScope.CountryCode == nil || *countryScope.CountryCode != "US" || countryScope.Region != nil || countryScope.CityKey != nil {
		t.Errorf("country scope mismatch: %+v", countryScope)
	}

	regionScope := resolveLocationScope(t.Context(), nil, "", leaderboardParams{
		Scope: "region", CountryCode: &cc, Region: &reg, City: &city, CityKey: key,
	})
	if regionScope.CountryCode == nil || regionScope.Region == nil || *regionScope.Region != "California" || regionScope.CityKey != nil {
		t.Errorf("region scope mismatch: %+v", regionScope)
	}

	cityScope := resolveLocationScope(t.Context(), nil, "", leaderboardParams{
		Scope: "city", CountryCode: &cc, Region: &reg, City: &city, CityKey: key,
	})
	if cityScope.CityKey == nil || *cityScope.CityKey != "us|california|san-francisco" {
		t.Errorf("city scope mismatch: %+v", cityScope)
	}

	// Non-global scopes require location_visible=true
	if !isGlobalLeaderboardScope("global") || !isGlobalLeaderboardScope("all") {
		t.Errorf("global and all should be global scopes")
	}
	for _, s := range []string{"country", "region", "city", "area", "district", "state"} {
		if isGlobalLeaderboardScope(s) {
			t.Errorf("scope %q must require location_visible=true", s)
		}
	}
}

func TestParseLocationSuggestParamsAndEscape(t *testing.T) {
	if got := escapeLikePrefix(`100%_test\`); got != `100\%\_test\\` {
		t.Errorf("escapeLikePrefix got %q", got)
	}

	reqOk := httptest.NewRequest("GET", "/api/locations/suggest?type=city&country_code=in&q=Che", nil)
	p, err := parseLocationSuggestParams(reqOk)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Type != "city" || p.CountryCode == nil || *p.CountryCode != "IN" || p.Query != "Che" {
		t.Errorf("unexpected params: %+v", p)
	}

	reqBad := httptest.NewRequest("GET", "/api/locations/suggest?type=planet", nil)
	if _, err := parseLocationSuggestParams(reqBad); err == nil {
		t.Errorf("expected error for invalid type")
	}
}

func TestLocationSuggestRateLimit(t *testing.T) {
	s := &Server{
		cfg: &Config{RateLimitEnabled: true},
		limiter: NewRateLimiter(&Config{
			RateLimitEnabled: true,
		}),
	}

	for i := 0; i < suggestRateLimitPerMin; i++ {
		req := httptest.NewRequest("GET", "/api/locations/suggest?type=city&q=Ch", nil)
		req = req.WithContext(contextWithUserID(req.Context(), "user-1"))
		rec := httptest.NewRecorder()
		s.handleLocationSuggest(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, rec.Code)
		}
	}

	reqBlocked := httptest.NewRequest("GET", "/api/locations/suggest?type=city&q=Ch", nil)
	reqBlocked = reqBlocked.WithContext(contextWithUserID(reqBlocked.Context(), "user-1"))
	recBlocked := httptest.NewRecorder()
	s.handleLocationSuggest(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429 on %dth request, got %d", suggestRateLimitPerMin+1, recBlocked.Code)
	}
}

func TestPhotonLocationSuggestFilterCacheAndFallback(t *testing.T) {
	var hits atomic.Int32
	mockPhoton := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Query().Get("q") == "boom" {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"features": [
				{
					"geometry": {"type": "Point", "coordinates": [80.27, 13.08]},
					"properties": {"name": "Chennai", "city": "Chennai", "state": "Tamil Nadu", "countrycode": "in", "osm_value": "city", "type": "city"}
				},
				{
					"geometry": {"type": "Point", "coordinates": [80.27, 13.08]},
					"properties": {"name": "Chennai", "city": "Chennai", "state": "Tamil Nadu", "countrycode": "IN", "osm_value": "district", "type": "district"}
				},
				{
					"geometry": {"type": "Point", "coordinates": [-97.74, 30.27]},
					"properties": {"name": "Austin", "city": "Austin", "state": "Texas", "countrycode": "us", "osm_value": "city", "type": "city"}
				},
				{
					"geometry": {"type": "Point", "coordinates": [78.65, 11.12]},
					"properties": {"name": "Tamil Nadu", "state": "Tamil Nadu", "countrycode": "in", "osm_value": "state", "type": "state"}
				}
			]
		}`))
	}))
	defer mockPhoton.Close()

	s := &Server{
		cfg: &Config{
			PhotonAPIURL:  mockPhoton.URL,
			PhotonEnabled: true,
		},
		locCache:     newLocationCache(),
		photonClient: mockPhoton.Client(),
	}

	// 1. Place search filtered by country_code=IN returns Chennai + Tamil Nadu only (deduped)
	req1 := httptest.NewRequest("GET", "/api/locations/suggest?type=place&country_code=IN&q=Che", nil)
	rec1 := httptest.NewRecorder()
	s.handleLocationSuggest(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec1.Code, rec1.Body.String())
	}

	var resp1 struct {
		Type        string          `json:"type"`
		Suggestions []string        `json:"suggestions"`
		Places      []LocationPlace `json:"places"`
	}
	if err := json.Unmarshal(rec1.Body.Bytes(), &resp1); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	if len(resp1.Places) != 2 {
		t.Fatalf("expected 2 IN places (Chennai + Tamil Nadu), got %+v", resp1.Places)
	}
	if resp1.Places[0].City != "Chennai" || resp1.Places[0].Region != "Tamil Nadu" || resp1.Places[0].CountryCode != "IN" {
		t.Errorf("unexpected first place: %+v", resp1.Places[0])
	}
	if resp1.Places[0].Label != "Chennai, Tamil Nadu, IN" {
		t.Errorf("unexpected label: %q", resp1.Places[0].Label)
	}
	if resp1.Suggestions[0] != "Chennai" {
		t.Errorf("expected backward-compatible suggestions[0]=Chennai, got %+v", resp1.Suggestions)
	}
	if hits.Load() != 1 {
		t.Errorf("expected 1 photon hit, got %d", hits.Load())
	}

	// 2. Identical query hits in-memory cache (still 1 photon hit)
	req2 := httptest.NewRequest("GET", "/api/locations/suggest?type=place&country_code=IN&q=che", nil)
	rec2 := httptest.NewRecorder()
	s.handleLocationSuggest(rec2, req2)
	if rec2.Code != http.StatusOK || hits.Load() != 1 {
		t.Fatalf("expected cache hit (hits=1, status=200), got hits=%d status=%d", hits.Load(), rec2.Code)
	}

	// 3. Upstream 500 falls back cleanly to 200 empty suggestions
	reqErr := httptest.NewRequest("GET", "/api/locations/suggest?type=city&q=boom", nil)
	recErr := httptest.NewRecorder()
	s.handleLocationSuggest(recErr, reqErr)
	if recErr.Code != http.StatusOK {
		t.Fatalf("expected graceful 200 on photon error, got %d", recErr.Code)
	}

	// 4. Short 1-char query skips Photon entirely
	before := hits.Load()
	reqShort := httptest.NewRequest("GET", "/api/locations/suggest?type=city&q=C", nil)
	recShort := httptest.NewRecorder()
	s.handleLocationSuggest(recShort, reqShort)
	if recShort.Code != http.StatusOK || hits.Load() != before {
		t.Errorf("expected 1-char query to skip Photon (before=%d after=%d)", before, hits.Load())
	}
}

