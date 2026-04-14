package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type harFile struct {
	Log struct {
		Entries []harEntry `json:"entries"`
	} `json:"log"`
}

type harEntry struct {
	Request struct {
		URL     string      `json:"url"`
		Headers []harHeader `json:"headers"`
		Cookies []harCookie `json:"cookies"`
	} `json:"request"`
	Response struct {
		Content struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"response"`
}

type harHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type harCookie struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// CredentialsFromHAR extracts importable X credentials from a HAR export.
func CredentialsFromHAR(path string, screenName string, userID string, bearerToken string) (*Credentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read har file: %w", err)
	}

	var har harFile
	if err := json.Unmarshal(data, &har); err != nil {
		return nil, fmt.Errorf("parse har file: %w", err)
	}

	cookieHeader := ""
	for _, entry := range har.Log.Entries {
		if !looksLikeAuthenticatedXRequest(entry.Request.URL) {
			continue
		}
		candidate := cookieHeaderFromEntry(entry)
		if candidate == "" {
			continue
		}
		if hasRequiredCookies(candidate) {
			cookieHeader = candidate
			break
		}
	}
	if cookieHeader == "" {
		return nil, fmt.Errorf("no authenticated X request with auth_token and ct0 cookies found in HAR")
	}

	if strings.TrimSpace(screenName) == "" {
		screenName = extractScreenNameFromHAR(har.Log.Entries)
	}

	return CredentialsFromCookieHeader(cookieHeader, screenName, userID, bearerToken)
}

func looksLikeAuthenticatedXRequest(rawURL string) bool {
	return strings.Contains(rawURL, "x.com/i/api/graphql/") || strings.Contains(rawURL, "api.x.com/")
}

func cookieHeaderFromEntry(entry harEntry) string {
	if len(entry.Request.Cookies) > 0 {
		parts := make([]string, 0, len(entry.Request.Cookies))
		for _, cookie := range entry.Request.Cookies {
			if strings.TrimSpace(cookie.Name) == "" {
				continue
			}
			parts = append(parts, cookie.Name+"="+cookie.Value)
		}
		return strings.Join(parts, "; ")
	}
	for _, header := range entry.Request.Headers {
		if strings.EqualFold(header.Name, "cookie") {
			return header.Value
		}
	}
	return ""
}

func hasRequiredCookies(cookieHeader string) bool {
	_, cookies, err := normalizeCookieHeader(cookieHeader)
	if err != nil {
		return false
	}
	return cookies["auth_token"] != "" && cookies["ct0"] != ""
}

func extractScreenNameFromHAR(entries []harEntry) string {
	const marker = `"screen_name":"`
	for _, entry := range entries {
		if !strings.Contains(entry.Request.URL, "account/settings.json") {
			continue
		}
		text := entry.Response.Content.Text
		idx := strings.Index(text, marker)
		if idx == -1 {
			continue
		}
		start := idx + len(marker)
		end := strings.Index(text[start:], `"`)
		if end == -1 {
			continue
		}
		return text[start : start+end]
	}
	return ""
}
