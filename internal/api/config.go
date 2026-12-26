package api

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// FeatureFlags controls which optional product capabilities are enabled.
type FeatureFlags struct {
	Competition bool `json:"competition"`
	AICounter   bool `json:"ai_counter"`
}

// Config holds process configuration loaded from environment variables.
type Config struct {
	DatabaseURL    string
	JWTSecret      string
	PublicHostname string
	Port           string
	// GoogleClientID is optional - unset simply means "Sign in with Google"
	// is unavailable (handleGoogleLogin returns a clear 500 if it's hit
	// without one configured), so existing deployments aren't required to
	// set it.
	GoogleClientID string
	// SMTP* are optional at boot, same as GoogleClientID - unset means
	// handleSignup 500s with a clear message instead of trying (and failing)
	// to send a verification email.
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SMTPFrom     string

	// Bird Email API (preferred over SMTP when BIRD_API_KEY is set)
	BirdAPIKey    string
	BirdAPIURL    string
	BirdFromEmail string
	BirdFromName  string

	// Firebase Cloud Messaging (HTTP v1)
	FirebaseProjectID       string
	FirebaseCredentialsFile string
	FirebaseCredentialsJSON string

	// Dev convenience: auto-verify new accounts without SMTP (restricted to local dev)
	DevAutoVerify bool

	// Rate limiting
	RateLimitEnabled              bool
	RateLimitLoginPerMinute       int
	RateLimitSignupPerHour        int
	RateLimitPasswordResetPerHour int
	RateLimitWritePerMinute       int

	// Arena / Competition tuning
	ArenaMinCompetitorsPerRegion int
	ArenaMaxAttemptsPerHour      int

	// Location search autocomplete (Photon / OpenStreetMap proxy)
	PhotonAPIURL  string
	PhotonEnabled bool

	// Feature flags
	Features FeatureFlags
}

func parseEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return def
	}
	return n
}

func parseEnvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	v = strings.ToLower(v)
	return v == "true" || v == "1" || v == "yes"
}

// LoadConfig reads configuration from environment variables. DATABASE_URL,
// JWT_SECRET and PUBLIC_HOSTNAME are required; PORT defaults to "8080".
func LoadConfig() (*Config, error) {
	cfg := &Config{
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		PublicHostname: os.Getenv("PUBLIC_HOSTNAME"),
		Port:           os.Getenv("PORT"),
		GoogleClientID: os.Getenv("GOOGLE_CLIENT_ID"),
		SMTPHost:       os.Getenv("SMTP_HOST"),
		SMTPPort:       os.Getenv("SMTP_PORT"),
		SMTPUsername:   os.Getenv("SMTP_USERNAME"),
		SMTPPassword:   os.Getenv("SMTP_PASSWORD"),
		SMTPFrom:       os.Getenv("SMTP_FROM"),
		BirdAPIKey:              os.Getenv("BIRD_API_KEY"),
		BirdAPIURL:              os.Getenv("BIRD_API_URL"),
		BirdFromEmail:           os.Getenv("BIRD_FROM_EMAIL"),
		BirdFromName:            os.Getenv("BIRD_FROM_NAME"),
		FirebaseProjectID:       os.Getenv("FIREBASE_PROJECT_ID"),
		FirebaseCredentialsFile: os.Getenv("FIREBASE_CREDENTIALS_FILE"),
		FirebaseCredentialsJSON: os.Getenv("FIREBASE_CREDENTIALS_JSON"),

		RateLimitEnabled:              parseEnvBool("RATE_LIMIT_ENABLED", true),
		RateLimitLoginPerMinute:       parseEnvInt("RATE_LIMIT_LOGIN_PER_MINUTE", 10),
		RateLimitSignupPerHour:        parseEnvInt("RATE_LIMIT_SIGNUP_PER_HOUR", 10),
		RateLimitPasswordResetPerHour: parseEnvInt("RATE_LIMIT_PASSWORD_RESET_PER_HOUR", 5),
		RateLimitWritePerMinute:       parseEnvInt("RATE_LIMIT_WRITE_PER_MINUTE", 60),
		ArenaMinCompetitorsPerRegion:  parseEnvInt("ARENA_MIN_COMPETITORS_PER_REGION", 5),
		ArenaMaxAttemptsPerHour:       parseEnvInt("ARENA_MAX_ATTEMPTS_PER_HOUR", 15),
		PhotonAPIURL:                  strings.TrimRight(strings.TrimSpace(os.Getenv("PHOTON_API_URL")), "/"),
		PhotonEnabled:                 parseEnvBool("PHOTON_ENABLED", true),
	}

	competitionEnabled := parseEnvBool("FEATURE_COMPETITION", false)
	cfg.Features = FeatureFlags{
		Competition: competitionEnabled,
		AICounter:   competitionEnabled,
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}
	if cfg.PublicHostname == "" {
		return nil, fmt.Errorf("PUBLIC_HOSTNAME is required")
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	if cfg.BirdAPIURL == "" {
		cfg.BirdAPIURL = "https://eu1.platform.bird.com/v1/email/messages"
	}
	if cfg.BirdFromName == "" {
		cfg.BirdFromName = "aurafit"
	}
	if cfg.FirebaseProjectID == "" {
		cfg.FirebaseProjectID = "e-ranker"
	}
	if cfg.PhotonAPIURL == "" {
		cfg.PhotonAPIURL = "https://photon.komoot.io/api"
	}

	cfg.DevAutoVerify = parseEnvBool("DEV_AUTO_VERIFY", false)
	if cfg.DevAutoVerify {
		h := strings.ToLower(strings.TrimSpace(cfg.PublicHostname))
		if colon := strings.Index(h, ":"); colon != -1 {
			h = h[:colon]
		}
		isLocal := h == "localhost" || h == "127.0.0.1" || strings.HasPrefix(h, "10.") || strings.HasPrefix(h, "192.168.")
		if !isLocal {
			return nil, fmt.Errorf("DEV_AUTO_VERIFY=true is only allowed on local/private hostnames (localhost, 127.0.0.1, 10.x, 192.168.x), got %q", cfg.PublicHostname)
		}
	}

	return cfg, nil
}
