package auth

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// DefaultBearerToken is the well-known bearer token used by X's web app.
const DefaultBearerToken = "Bearer AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3D1Zv7ttfk8LF81IUq16cHjhLTvJu4FA33AGWWjCpTnA"

// CredentialsFromCookieHeader builds stored credentials from a raw Cookie header string.
func CredentialsFromCookieHeader(cookieHeader string, screenName string, userID string, bearerToken string) (*Credentials, error) {
	normalizedCookies, cookieValues, err := normalizeCookieHeader(cookieHeader)
	if err != nil {
		return nil, err
	}

	csrfToken := cookieValues["ct0"]
	if csrfToken == "" {
		return nil, fmt.Errorf("cookie header missing ct0 cookie")
	}
	if cookieValues["auth_token"] == "" {
		return nil, fmt.Errorf("cookie header missing auth_token cookie")
	}

	if userID == "" {
		userID = parseUserID(cookieValues["twid"])
	}
	if bearerToken == "" {
		bearerToken = DefaultBearerToken
	}
	if screenName != "" && !strings.HasPrefix(screenName, "@") {
		screenName = "@" + screenName
	}

	creds := &Credentials{
		BearerToken: bearerToken,
		CSRFToken:   csrfToken,
		Cookies:     normalizedCookies,
		ScreenName:  screenName,
		UserID:      userID,
		CreatedAt:   time.Now(),
	}
	if err := ValidateCredentials(creds); err != nil {
		return nil, err
	}
	return creds, nil
}

// ValidateCredentials verifies the stored credential shape before it is persisted or used.
func ValidateCredentials(c *Credentials) error {
	if c == nil {
		return fmt.Errorf("credentials are nil")
	}
	if strings.TrimSpace(c.BearerToken) == "" {
		return fmt.Errorf("missing bearer token")
	}
	if strings.TrimSpace(c.Cookies) == "" {
		return fmt.Errorf("missing cookies")
	}
	if strings.TrimSpace(c.CSRFToken) == "" {
		return fmt.Errorf("missing csrf token")
	}

	_, cookieValues, err := normalizeCookieHeader(c.Cookies)
	if err != nil {
		return fmt.Errorf("invalid cookies: %w", err)
	}
	if cookieValues["auth_token"] == "" {
		return fmt.Errorf("missing auth_token cookie")
	}
	if cookieValues["ct0"] == "" {
		return fmt.Errorf("missing ct0 cookie")
	}
	if cookieValues["ct0"] != c.CSRFToken {
		return fmt.Errorf("csrf token does not match ct0 cookie")
	}
	return nil
}

func normalizeCookieHeader(raw string) (string, map[string]string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil, fmt.Errorf("cookie header is empty")
	}
	if strings.HasPrefix(strings.ToLower(raw), "cookie:") {
		raw = strings.TrimSpace(raw[len("cookie:"):])
	}

	parts := strings.Split(raw, ";")
	normalizedParts := make([]string, 0, len(parts))
	cookieValues := make(map[string]string, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			return "", nil, fmt.Errorf("invalid cookie pair %q", part)
		}
		name = strings.TrimSpace(name)
		value = strings.TrimSpace(value)
		if name == "" {
			return "", nil, fmt.Errorf("invalid cookie pair %q", part)
		}
		normalizedParts = append(normalizedParts, name+"="+value)
		cookieValues[name] = value
	}

	if len(normalizedParts) == 0 {
		return "", nil, fmt.Errorf("cookie header is empty")
	}
	return strings.Join(normalizedParts, "; "), cookieValues, nil
}

func parseUserID(twid string) string {
	if twid == "" {
		return ""
	}
	decoded, err := url.QueryUnescape(twid)
	if err != nil {
		decoded = twid
	}
	decoded = strings.TrimSpace(decoded)
	decoded = strings.TrimPrefix(decoded, "u=")
	decoded = strings.TrimPrefix(decoded, "u%3D")
	decoded = strings.Trim(decoded, "\"")
	return decoded
}
