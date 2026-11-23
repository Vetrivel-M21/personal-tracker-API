package api

import (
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

