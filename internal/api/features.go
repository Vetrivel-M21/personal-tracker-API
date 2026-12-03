package api

import "net/http"

// handleGetFeatureFlags returns public, cache-friendly runtime feature flags.
func (s *Server) handleGetFeatureFlags(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=60")
	var flags FeatureFlags
	if s.cfg != nil {
		flags = s.cfg.Features
	}
	writeJSON(w, http.StatusOK, flags)
}

// requireCompetitionEnabled gates /api/competition/* behind FEATURE_COMPETITION.
func (s *Server) requireCompetitionEnabled(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.cfg == nil || !s.cfg.Features.Competition {
			writeJSON(w, http.StatusServiceUnavailable, map[string]string{
				"error": "coming soon",
				"code":  "FEATURE_DISABLED",
			})
			return
		}
		next(w, r)
	}
}
