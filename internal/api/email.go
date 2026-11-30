package api

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"strings"
	"time"
)

// errEmailNotConfigured is returned when neither Bird API nor SMTP settings
// are configured.
var errEmailNotConfigured = errors.New("email sending is not configured on this server")

const verificationCodeLength = 6

var birdHTTPClient = &http.Client{Timeout: 15 * time.Second}

// generateVerificationCode returns a random N-digit numeric code using
// crypto/rand.
func generateVerificationCode() (string, error) {
	const digits = "0123456789"
	buf := make([]byte, verificationCodeLength)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	code := make([]byte, verificationCodeLength)
	for i, b := range buf {
		code[i] = digits[int(b)%len(digits)]
	}
	return string(code), nil
}

// hashVerificationCode SHA-256-hashes a code for storage.
func hashVerificationCode(code string) string {
	sum := sha256.Sum256([]byte(code))
	return hex.EncodeToString(sum[:])
}

// maskEmail returns a partially-hidden version of an email for safe display.
func maskEmail(email string) string {
	at := strings.IndexByte(email, '@')
	if at <= 1 {
		return email
	}
	return email[:1] + strings.Repeat("*", at-1) + email[at:]
}

type birdAddress struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type birdMessagePayload struct {
	From     birdAddress   `json:"from"`
	To       []birdAddress `json:"to"`
	Subject  string        `json:"subject"`
	HTML     string        `json:"html,omitempty"`
	Text     string        `json:"text,omitempty"`
	Category string        `json:"category"`
}

// sendEmail dispatches via Bird HTTP API when configured, falling back to SMTP.
func sendEmail(cfg *Config, toEmail, subject, htmlBody, textBody string) error {
	if cfg.BirdAPIKey != "" {
		if err := sendViaBird(cfg, toEmail, subject, htmlBody, textBody); err == nil {
			return nil
		} else {
			log.Printf("[Bird Mailer] HTTP API failed (%v); checking SMTP fallback", err)
			if cfg.SMTPHost == "" || cfg.SMTPPort == "" || cfg.SMTPFrom == "" {
				return err
			}
		}
	}
	return sendViaSMTP(cfg, toEmail, subject, textBody)
}

func sendViaBird(cfg *Config, toEmail, subject, htmlBody, textBody string) error {
	endpoint := cfg.BirdAPIURL
	if endpoint == "" {
		endpoint = "https://eu1.platform.bird.com/v1/email/messages"
	}
	fromEmail := cfg.BirdFromEmail
	if fromEmail == "" {
		fromEmail = cfg.SMTPFrom
	}
	if fromEmail == "" {
		return errEmailNotConfigured
	}
	fromName := cfg.BirdFromName
	if fromName == "" {
		fromName = "aurafit"
	}

	payload := birdMessagePayload{
		From:     birdAddress{Email: fromEmail, Name: fromName},
		To:       []birdAddress{{Email: toEmail}},
		Subject:  subject,
		HTML:     htmlBody,
		Text:     textBody,
		Category: "transactional",
	}

	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal bird payload: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("create bird request: %w", err)
	}

	authHeader := cfg.BirdAPIKey
	if !strings.HasPrefix(authHeader, "Bearer ") && !strings.HasPrefix(authHeader, "AccessKey ") {
		authHeader = "Bearer " + authHeader
	}
	req.Header.Set("Authorization", authHeader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := birdHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("bird http do: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("bird api status %d: %s", resp.StatusCode, string(respBody))
	}
	return nil
}

func sendViaSMTP(cfg *Config, toEmail, subject, body string) error {
	if cfg.SMTPHost == "" || cfg.SMTPPort == "" || cfg.SMTPFrom == "" {
		return errEmailNotConfigured
	}

	addr := net.JoinHostPort(cfg.SMTPHost, cfg.SMTPPort)
	var auth smtp.Auth
	if cfg.SMTPUsername != "" {
		auth = smtp.PlainAuth("", cfg.SMTPUsername, cfg.SMTPPassword, cfg.SMTPHost)
	}

	msg := fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s",
		cfg.SMTPFrom, toEmail, subject, body)

	return smtp.SendMail(addr, auth, cfg.SMTPFrom, []string{toEmail}, []byte(msg))
}

func aurafitOTPEmailHTML(badge, heading, message, code string) string {
	safeBadge := html.EscapeString(badge)
	safeHeading := html.EscapeString(heading)
	safeMessage := html.EscapeString(message)
	safeCode := html.EscapeString(code)

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8" /><meta name="viewport" content="width=device-width,initial-scale=1" /></head>
<body style="margin:0;padding:28px 14px;background-color:#080a0f;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#f1f5f9;">
  <table role="presentation" width="100%%" cellspacing="0" cellpadding="0" style="max-width:520px;margin:0 auto;background-color:#11151e;border:1px solid #1e293b;border-radius:16px;overflow:hidden;">
    <tr>
      <td style="padding:28px 28px 18px 28px;border-bottom:1px solid #1e293b;">
        <span style="display:inline-block;padding:4px 10px;border-radius:999px;background-color:#0e2f38;color:#22d3ee;font-size:11px;font-weight:700;letter-spacing:1.2px;text-transform:uppercase;">%s</span>
        <h1 style="margin:14px 0 0 0;font-size:22px;line-height:1.3;color:#ffffff;">%s</h1>
      </td>
    </tr>
    <tr>
      <td style="padding:24px 28px;">
        <p style="margin:0 0 20px 0;font-size:15px;line-height:1.6;color:#94a3b8;">%s</p>
        <div style="background-color:#0b1220;border:1px solid #22d3ee;border-radius:12px;padding:18px;text-align:center;">
          <div style="font-size:11px;letter-spacing:1.5px;color:#64748b;text-transform:uppercase;margin-bottom:6px;">One-Time Code</div>
          <div style="font-family:'Courier New',monospace;font-size:34px;font-weight:700;letter-spacing:8px;color:#22d3ee;">%s</div>
        </div>
        <p style="margin:20px 0 0 0;font-size:13px;line-height:1.5;color:#64748b;">This code expires in 15 minutes. If you did not request this email, you can safely ignore it.</p>
      </td>
    </tr>
    <tr>
      <td style="padding:14px 28px;background-color:#0b0e15;font-size:12px;color:#475569;text-align:center;">
        AuraFit &bull; Daily Discipline &amp; Fitness Tracker
      </td>
    </tr>
  </table>
</body>
</html>`, safeBadge, safeHeading, safeMessage, safeCode)
}

// sendVerificationEmail sends a signup-verification OTP email.
func sendVerificationEmail(cfg *Config, toEmail, code string) error {
	textBody := fmt.Sprintf(
		"Your AuraFit verification code is: %s\r\n\r\nThis code expires in 15 minutes.\r\nIf you didn't request this, you can safely ignore this email.\r\n",
		code)
	htmlBody := aurafitOTPEmailHTML(
		"EMAIL VERIFICATION",
		"Verify your AuraFit account",
		"Enter the 6-digit code below in the AuraFit app to verify your email address and activate your account.",
		code,
	)
	return sendEmail(cfg, toEmail, "Your AuraFit verification code", htmlBody, textBody)
}

// sendEmailLoginOTPEmail sends a passwordless sign-in OTP email.
func sendEmailLoginOTPEmail(cfg *Config, toEmail, code string) error {
	textBody := fmt.Sprintf(
		"Your AuraFit sign-in code is: %s\r\n\r\nThis code expires in 15 minutes.\r\nIf you didn't request this, you can safely ignore this email.\r\n",
		code)
	htmlBody := aurafitOTPEmailHTML(
		"SIGN-IN CODE",
		"Sign in to AuraFit",
		"Use this one-time code to sign in to your AuraFit account with your email address.",
		code,
	)
	return sendEmail(cfg, toEmail, "Your AuraFit sign-in code", htmlBody, textBody)
}

// sendPasswordResetEmail sends a password-reset OTP email.
func sendPasswordResetEmail(cfg *Config, toEmail, code string) error {
	textBody := fmt.Sprintf(
		"Your AuraFit password reset code is: %s\r\n\r\nThis code expires in 15 minutes.\r\nIf you didn't request this, you can safely ignore this email -- your password won't change.\r\n",
		code)
	htmlBody := aurafitOTPEmailHTML(
		"PASSWORD RESET",
		"Reset your AuraFit password",
		"Use the 6-digit code below to set a new password for your AuraFit account.",
		code,
	)
	return sendEmail(cfg, toEmail, "Your AuraFit password reset code", htmlBody, textBody)
}
