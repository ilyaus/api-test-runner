package tokenprovider

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

const defaultTimeout = 60 * time.Second

// AuthType declares how the runner authenticates against the token-provider
// endpoint.
type AuthType string

const (
	AuthTypeNone   AuthType = "None"
	AuthTypeOAuth2 AuthType = "OAuth2.0"
)

// AuthConfig declares outbound token-provider authentication behavior.
type AuthConfig struct {
	Type AuthType
	// TokenURL is the MS Entra OAuth2 token endpoint used in OAuth2.0 mode.
	TokenURL string
}

// Config holds the token-provider runtime settings.
type Config struct {
	URL                 string
	Timeout             time.Duration
	Auth                AuthConfig
	DefaultAuthTargetID string
}

type rawConfig struct {
	TokenProviderURL    string   `json:"tokenProviderUrl"`
	TokenProviderAuth   *rawAuth `json:"tokenProviderAuth,omitempty"`
	DefaultAuthTargetID string   `json:"defaultAuthTargetId,omitempty"`
	TimeoutMS           *float64 `json:"timeoutMs,omitempty"`
}

type rawAuth struct {
	Type    string `json:"type"`
	AuthURL string `json:"authUrl,omitempty"`
}

// IsZero reports whether no token-provider configuration is present.
func (c Config) IsZero() bool {
	return strings.TrimSpace(c.URL) == "" &&
		c.Timeout <= 0 &&
		strings.TrimSpace(string(c.Auth.Type)) == "" &&
		strings.TrimSpace(c.Auth.TokenURL) == "" &&
		strings.TrimSpace(c.DefaultAuthTargetID) == ""
}

// Enabled reports whether token-provider calls should be attempted.
func (c Config) Enabled() bool {
	return strings.TrimSpace(c.URL) != ""
}

// WithDefaults applies default values for optional fields.
func (c Config) WithDefaults() Config {
	if c.Timeout <= 0 {
		c.Timeout = defaultTimeout
	}
	return c
}

// Validate ensures a non-empty config is structurally valid.
func (c Config) Validate() error {
	if c.IsZero() {
		return nil
	}
	if strings.TrimSpace(c.URL) == "" {
		return fmt.Errorf("tokenProviderUrl is required")
	}
	if u, err := url.ParseRequestURI(c.URL); err != nil || u.Scheme == "" || u.Host == "" {
		if err != nil {
			return fmt.Errorf("tokenProviderUrl must be a valid absolute URL: %w", err)
		}
		return fmt.Errorf("tokenProviderUrl must be a valid absolute URL")
	}
	if c.Timeout < 0 {
		return fmt.Errorf("timeoutMs must be greater than or equal to 0 when provided")
	}

	switch c.Auth.Type {
	case AuthTypeNone:
		return nil
	case AuthTypeOAuth2:
		if strings.TrimSpace(c.Auth.TokenURL) == "" {
			return fmt.Errorf("tokenProviderAuth.authUrl is required when tokenProviderAuth.type is OAuth2.0")
		}
		if u, err := url.ParseRequestURI(c.Auth.TokenURL); err != nil || u.Scheme == "" || u.Host == "" {
			if err != nil {
				return fmt.Errorf("tokenProviderAuth.authUrl must be a valid absolute URL: %w", err)
			}
			return fmt.Errorf("tokenProviderAuth.authUrl must be a valid absolute URL")
		}
		return nil
	case "":
		return fmt.Errorf("tokenProviderAuth.type is required")
	default:
		return fmt.Errorf("tokenProviderAuth.type must be one of %q or %q", AuthTypeNone, AuthTypeOAuth2)
	}
}

// Load parses token-provider config JSON.
func Load(data []byte) (Config, error) {
	var raw rawConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("token provider config must be a JSON object: %w", err)
	}

	cfg := Config{
		URL:                 strings.TrimSpace(raw.TokenProviderURL),
		DefaultAuthTargetID: strings.TrimSpace(raw.DefaultAuthTargetID),
	}
	if cfg.URL == "" {
		return Config{}, fmt.Errorf("tokenProviderUrl is required")
	}
	if raw.TimeoutMS != nil {
		if *raw.TimeoutMS < 0 {
			return Config{}, fmt.Errorf("timeoutMs must be greater than or equal to 0")
		}
		cfg.Timeout = time.Duration(*raw.TimeoutMS * float64(time.Millisecond))
	}
	if raw.TokenProviderAuth == nil {
		return Config{}, fmt.Errorf("tokenProviderAuth is required")
	}

	cfg.Auth = AuthConfig{
		Type:     AuthType(strings.TrimSpace(raw.TokenProviderAuth.Type)),
		TokenURL: strings.TrimSpace(raw.TokenProviderAuth.AuthURL),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg.WithDefaults(), nil
}

// LoadFile reads and parses a token-provider config file.
func LoadFile(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return Load(b)
}
