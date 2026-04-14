package auth

import (
	"strings"
	"testing"
)

func TestCredentialsFromCookieHeader(t *testing.T) {
	creds, err := CredentialsFromCookieHeader("Cookie: auth_token=abc123; ct0=csrf456; twid=u%3D789", "minzi", "", "")
	if err != nil {
		t.Fatalf("CredentialsFromCookieHeader returned error: %v", err)
	}
	if creds.CSRFToken != "csrf456" {
		t.Fatalf("expected csrf token csrf456, got %q", creds.CSRFToken)
	}
	if creds.UserID != "789" {
		t.Fatalf("expected user ID 789, got %q", creds.UserID)
	}
	if creds.ScreenName != "@minzi" {
		t.Fatalf("expected normalized handle @minzi, got %q", creds.ScreenName)
	}
	if !strings.Contains(creds.Cookies, "auth_token=abc123") {
		t.Fatalf("expected cookies to include auth_token, got %q", creds.Cookies)
	}
	if creds.BearerToken != DefaultBearerToken {
		t.Fatalf("expected default bearer token, got %q", creds.BearerToken)
	}
}

func TestCredentialsFromCookieHeaderRejectsMissingRequiredCookies(t *testing.T) {
	_, err := CredentialsFromCookieHeader("ct0=csrf456", "", "", "")
	if err == nil {
		t.Fatal("expected error for missing auth_token cookie")
	}

	_, err = CredentialsFromCookieHeader("auth_token=abc123", "", "", "")
	if err == nil {
		t.Fatal("expected error for missing ct0 cookie")
	}
}

func TestCredentialsFromCookieHeaderAllowsEmptyNonCriticalCookieValues(t *testing.T) {
	creds, err := CredentialsFromCookieHeader("auth_token=abc123; ct0=csrf456; personalization_id=", "", "", "")
	if err != nil {
		t.Fatalf("expected empty non-critical cookie values to be allowed, got error: %v", err)
	}
	if !strings.Contains(creds.Cookies, "personalization_id=") {
		t.Fatalf("expected normalized cookies to preserve empty personalization_id, got %q", creds.Cookies)
	}
}

func TestValidateCredentialsRejectsMismatchedCSRF(t *testing.T) {
	err := ValidateCredentials(&Credentials{
		BearerToken: DefaultBearerToken,
		CSRFToken:   "wrong",
		Cookies:     "auth_token=abc123; ct0=csrf456",
	})
	if err == nil {
		t.Fatal("expected csrf mismatch error")
	}
}
