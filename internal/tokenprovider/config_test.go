package tokenprovider

import (
	"testing"
	"time"
)

func TestLoadTokenProviderConfig(t *testing.T) {
	t.Parallel()

	cfg, err := Load([]byte(`{
		"tokenProviderUrl":"https://token-provider.test/v1/tokens",
		"tokenProviderAuth":{"type":"None"},
		"timeoutMs":15000
	}`))
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}
	if cfg.URL != "https://token-provider.test/v1/tokens" {
		t.Fatalf("config = %+v", cfg)
	}
	if cfg.Auth.Type != AuthTypeNone {
		t.Fatalf("auth type = %q", cfg.Auth.Type)
	}
	if cfg.Timeout != 15*time.Second {
		t.Fatalf("timeout = %s", cfg.Timeout)
	}
}

func TestLoadTokenProviderConfigDefaultTimeout(t *testing.T) {
	t.Parallel()

	cfg, err := Load([]byte(`{
		"tokenProviderUrl":"https://token-provider.test/v1/tokens",
		"tokenProviderAuth":{"type":"None"}
	}`))
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}
	if cfg.Timeout != 60*time.Second {
		t.Fatalf("timeout = %s, want 60s", cfg.Timeout)
	}
}

func TestLoadTokenProviderConfigOAuth(t *testing.T) {
	t.Parallel()

	cfg, err := Load([]byte(`{
		"tokenProviderUrl":"https://token-provider.test/v1/tokens",
		"tokenProviderAuth":{
			"type":"OAuth2.0",
			"authUrl":"https://login.microsoftonline.com/tenant/oauth2/v2.0/token"
		}
	}`))
	if err != nil {
		t.Fatalf("Load error = %v", err)
	}
	if cfg.Auth.Type != AuthTypeOAuth2 {
		t.Fatalf("auth type = %q", cfg.Auth.Type)
	}
	if cfg.Auth.TokenURL != "https://login.microsoftonline.com/tenant/oauth2/v2.0/token" {
		t.Fatalf("auth token url = %q", cfg.Auth.TokenURL)
	}
}

func TestLoadTokenProviderConfigRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	tests := []string{
		`{}`,
		`{"tokenProviderUrl":"bad-url"}`,
		`{"tokenProviderUrl":"/relative/path"}`,
		`{"tokenProviderUrl":"//no-scheme.example.com/path"}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens"}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"bad"}}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"OAuth2.0"}}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"OAuth2.0","authUrl":"bad-url"}}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"OAuth2.0","authUrl":"/relative/path"}}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"OAuth2.0","authUrl":"//no-scheme.example.com/path"}}`,
		`{"tokenProviderUrl":"https://token-provider.test/v1/tokens","tokenProviderAuth":{"type":"None"},"timeoutMs":-1}`,
		`{`,
	}

	for _, payload := range tests {
		payload := payload
		t.Run(payload, func(t *testing.T) {
			if _, err := Load([]byte(payload)); err == nil {
				t.Fatalf("expected Load error for payload %s", payload)
			}
		})
	}
}
