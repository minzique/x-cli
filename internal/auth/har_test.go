package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCredentialsFromHAR(t *testing.T) {
	dir := t.TempDir()
	harPath := filepath.Join(dir, "capture.har")
	har := `{
  "log": {
    "entries": [
      {
        "request": {
          "url": "https://x.com/i/api/graphql/abc/HomeTimeline",
          "cookies": [
            {"name": "auth_token", "value": "auth123"},
            {"name": "ct0", "value": "csrf456"},
            {"name": "twid", "value": "u%3D789"}
          ]
        },
        "response": {"content": {"text": ""}}
      },
      {
        "request": {
          "url": "https://api.x.com/1.1/account/settings.json"
        },
        "response": {"content": {"text": "{\"screen_name\":\"minzicat\"}"}}
      }
    ]
  }
}`
	if err := os.WriteFile(harPath, []byte(har), 0600); err != nil {
		t.Fatalf("write har: %v", err)
	}

	creds, err := CredentialsFromHAR(harPath, "", "", "")
	if err != nil {
		t.Fatalf("CredentialsFromHAR returned error: %v", err)
	}
	if creds.UserID != "789" {
		t.Fatalf("expected user id 789, got %q", creds.UserID)
	}
	if creds.ScreenName != "@minzicat" {
		t.Fatalf("expected screen name @minzicat, got %q", creds.ScreenName)
	}
}
