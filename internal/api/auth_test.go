package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestPasswordHashing(t *testing.T) {
	password := "supersecret123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("hashPassword failed: %v", err)
	}
	if !verifyPassword(hash, password) {
		t.Errorf("verifyPassword failed for valid password")
	}
	if verifyPassword(hash, "wrongpassword") {
		t.Errorf("verifyPassword succeeded for incorrect password")
	}
}

func TestAccessToken(t *testing.T) {
	secret := "test-secret-that-is-at-least-32-chars-long"
	userID := "user-12345"

	token, err := generateAccessToken(secret, userID)
	if err != nil {
		t.Fatalf("generateAccessToken failed: %v", err)
	}

	gotUserID, err := parseAccessToken(secret, token)
	if err != nil {
		t.Fatalf("parseAccessToken failed: %v", err)
	}
	if gotUserID != userID {
		t.Errorf("got userID %q, want %q", gotUserID, userID)
	}

	// Wrong secret must fail
	_, err = parseAccessToken("different-secret-key-that-is-32-chars", token)
	if err == nil {
		t.Errorf("parseAccessToken with wrong secret should fail")
	}

	// Expired token must fail
	expiredClaims := accessClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
		},
	}
	expiredToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, expiredClaims).SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign expired token failed: %v", err)
	}
	_, err = parseAccessToken(secret, expiredToken)
	if err == nil {
		t.Errorf("parseAccessToken on expired token should fail")
	}
}

func TestRefreshToken(t *testing.T) {
	token, hash, err := generateRefreshToken()
	if err != nil {
		t.Fatalf("generateRefreshToken failed: %v", err)
	}
	if token == "" || len(hash) == 0 {
		t.Fatalf("empty token or hash returned")
	}

	hashAgain := hashRefreshToken(token)
	if string(hash) != string(hashAgain) {
		t.Errorf("hashRefreshToken did not match generated hash")
	}
}

func TestValidation(t *testing.T) {
	// Username
	if err := validateUsername("valid_user1"); err != nil {
		t.Errorf("validateUsername failed for valid username: %v", err)
	}
	if err := validateUsername("ab"); err == nil {
		t.Errorf("validateUsername should fail for short username")
	}
	if err := validateUsername("invalid-user-name!"); err == nil {
		t.Errorf("validateUsername should fail for special characters")
	}

	// Password
	if err := validatePassword("pass1234"); err != nil {
		t.Errorf("validatePassword failed for valid password: %v", err)
	}
	if err := validatePassword("short"); err == nil {
		t.Errorf("validatePassword should fail for short password")
	}
	if err := validatePassword(strings.Repeat("a", 201)); err == nil {
		t.Errorf("validatePassword should fail for password > 200 chars")
	}

	// Email
	if err := validateEmail("user@example.com"); err != nil {
		t.Errorf("validateEmail failed for valid email: %v", err)
	}
	if err := validateEmail("not-an-email"); err == nil {
		t.Errorf("validateEmail should fail for invalid email")
	}

	// Display Name
	if err := validateDisplayName("Tamil Warrior"); err != nil {
		t.Errorf("validateDisplayName failed for valid name: %v", err)
	}
	if err := validateDisplayName(""); err == nil {
		t.Errorf("validateDisplayName should fail for empty name")
	}

	// Date of Birth
	now := time.Now()
	validDOB := now.AddDate(-25, 0, 0)
	if err := validateDateOfBirth(validDOB); err != nil {
		t.Errorf("validateDateOfBirth failed for valid DOB: %v", err)
	}
	futureDOB := now.AddDate(1, 0, 0)
	if err := validateDateOfBirth(futureDOB); err == nil {
		t.Errorf("validateDateOfBirth should fail for future date")
	}
	tooYoungDOB := now.AddDate(-10, 0, 0)
	if err := validateDateOfBirth(tooYoungDOB); err == nil {
		t.Errorf("validateDateOfBirth should fail for age < 13")
	}
}

func TestAccessTokenFromRequest(t *testing.T) {
	// 1. Authorization: Bearer <token>
	req1 := httptest.NewRequest("GET", "/api/me", nil)
	req1.Header.Set("Authorization", "Bearer my-token-123")
	token, ok := accessTokenFromRequest(req1)
	if !ok || token != "my-token-123" {
		t.Errorf("expected my-token-123, got %q (ok=%v)", token, ok)
	}

	// 2. Case insensitive "bearer <token>" with extra spaces
	req2 := httptest.NewRequest("GET", "/api/me", nil)
	req2.Header.Set("Authorization", "   bearer   my-token-456   ")
	token, ok = accessTokenFromRequest(req2)
	if !ok || token != "my-token-456" {
		t.Errorf("expected my-token-456, got %q (ok=%v)", token, ok)
	}

	// 3. Fallback to access_token cookie
	req3 := httptest.NewRequest("GET", "/api/me", nil)
	req3.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token-789"})
	token, ok = accessTokenFromRequest(req3)
	if !ok || token != "cookie-token-789" {
		t.Errorf("expected cookie-token-789, got %q (ok=%v)", token, ok)
	}

	// 4. Prefer Bearer header over cookie when both present
	req4 := httptest.NewRequest("GET", "/api/me", nil)
	req4.Header.Set("Authorization", "Bearer header-token")
	req4.AddCookie(&http.Cookie{Name: "access_token", Value: "cookie-token"})
	token, ok = accessTokenFromRequest(req4)
	if !ok || token != "header-token" {
		t.Errorf("expected header-token to take precedence, got %q", token)
	}
}

func TestMobileOriginBypass(t *testing.T) {
	secret := "test-secret-at-least-32-bytes-long-key"
	server := &Server{
		cfg: &Config{
			JWTSecret:      secret,
			PublicHostname: "localhost",
		},
	}

	validToken, err := generateAccessToken(secret, "user-123")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	dummyHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	originProtected := server.requireOrigin(dummyHandler)

	// Case 1: Mobile request with Bearer token skips Origin check
	req1 := httptest.NewRequest("POST", "/api/habits", nil)
	req1.Header.Set("X-Client", "mobile")
	req1.Header.Set("Authorization", "Bearer "+validToken)
	rec1 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Errorf("expected mobile with valid Bearer to pass origin check, got %d", rec1.Code)
	}

	// Case 2: Bearer-only request without cookie skips Origin check (authentication is handled by requireAuth)
	req2 := httptest.NewRequest("POST", "/api/habits", nil)
	req2.Header.Set("X-Client", "mobile")
	req2.Header.Set("Authorization", "Bearer some-token")
	rec2 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Errorf("expected bearer without cookie to pass origin check, got %d", rec2.Code)
	}

	// Case 3: Mobile request with cookie and missing/bad origin is rejected (403)
	req3 := httptest.NewRequest("POST", "/api/habits", nil)
	req3.Header.Set("X-Client", "mobile")
	req3.AddCookie(&http.Cookie{Name: "access_token", Value: validToken})
	rec3 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusForbidden {
		t.Errorf("expected request with cookie and missing origin to get 403, got %d", rec3.Code)
	}

	// Case 4: Web request with cookie and valid Origin header is allowed
	req4 := httptest.NewRequest("POST", "/api/habits", nil)
	req4.AddCookie(&http.Cookie{Name: "access_token", Value: validToken})
	req4.Header.Set("Origin", "http://localhost:5173")
	rec4 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Errorf("expected web request with valid origin to pass, got %d", rec4.Code)
	}

	// Case 5: Web request with cookie and bad Origin header is rejected (403)
	req5 := httptest.NewRequest("POST", "/api/habits", nil)
	req5.AddCookie(&http.Cookie{Name: "access_token", Value: validToken})
	req5.Header.Set("Origin", "http://evil-attacker.com")
	rec5 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec5, req5)
	if rec5.Code != http.StatusForbidden {
		t.Errorf("expected web request with bad origin to get 403, got %d", rec5.Code)
	}

	// Case 6: Mobile unauthenticated auth request (/api/auth/login) without cookies is allowed
	req6 := httptest.NewRequest("POST", "/api/auth/login", nil)
	req6.Header.Set("X-Client", "mobile")
	rec6 := httptest.NewRecorder()
	originProtected.ServeHTTP(rec6, req6)
	if rec6.Code != http.StatusOK {
		t.Errorf("expected unauthenticated mobile auth request without cookies to pass, got %d", rec6.Code)
	}
}

