package tokenprovider

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

const (
	EntraClientIDEnvVar     = "AEX_CLIENT_ID"
	EntraClientSecretEnvVar = "AEX_CLIENT_SECRET"
)

// Token is the response payload returned by the token provider.
type Token struct {
	Token        string `json:"token"`
	SessionId    string `json:"sessionId,omitempty"`
	AuthTargetID string `json:"auth_target_id,omitempty"`
	RetrievedAt  string `json:"retrieved_at,omitempty"`
	Source       string `json:"source,omitempty"`
	Entitlements string `json:"entitlements,omitempty"`
}

// TokenRequest is the payload sent to the token provider.
type TokenRequest struct {
	UserType         string `json:"userType"`
	ProvideSessionId bool   `json:"provideSessionId,omitempty"`
	Domain           string `json:"domain,omitempty"`
}

// Client resolves user types into bearer tokens.
type Client struct {
	url    string
	auth   AuthConfig
	client *http.Client
}

// NewClient constructs a token-provider client from config.
func NewClient(cfg Config) *Client {
	cfg = cfg.WithDefaults()
	base, ok := http.DefaultTransport.(*http.Transport)
	var transport *http.Transport
	if ok {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // test runner explicitly permits internal cert mismatch

	return &Client{
		url:  cfg.URL,
		auth: cfg.Auth,
		client: &http.Client{
			Timeout:   cfg.Timeout,
			Transport: transport,
		},
	}
}

// FetchToken resolves a token request into a token.
func (c *Client) FetchToken(ctx context.Context, req TokenRequest) (Token, error) {
	reqBody, err := json.Marshal(req)
	if err != nil {
		return Token{}, fmt.Errorf("marshal token provider request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(reqBody))
	if err != nil {
		return Token{}, fmt.Errorf("build token provider request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	authHeader, err := c.providerAuthorizationHeader(ctx)
	if err != nil {
		return Token{}, fmt.Errorf("acquire token provider authorization: %w", err)
	}
	if authHeader != "" {
		httpReq.Header.Set("Authorization", authHeader)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return Token{}, fmt.Errorf("token provider request failed for user type %q: %w", req.UserType, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			return Token{}, fmt.Errorf("token provider returned status %d for user type %q", resp.StatusCode, req.UserType)
		}
		return Token{}, fmt.Errorf(
			"token provider returned status %d for user type %q: %s",
			resp.StatusCode,
			req.UserType,
			msg,
		)
	}

	var token Token
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return Token{}, fmt.Errorf("token provider returned invalid JSON for user type %q: %w", req.UserType, err)
	}
	if strings.TrimSpace(token.Token) == "" {
		return Token{}, fmt.Errorf("token provider response missing token for user type %q", req.UserType)
	}
	return token, nil
}

func (c *Client) providerAuthorizationHeader(ctx context.Context) (string, error) {
	switch c.auth.Type {
	case AuthTypeNone, "":
		return "", nil
	case AuthTypeOAuth2:
		return c.fetchEntraClientCredentialsToken(ctx)
	default:
		return "", fmt.Errorf("unsupported token provider auth type %q", c.auth.Type)
	}
}

func (c *Client) fetchEntraClientCredentialsToken(ctx context.Context) (string, error) {
	clientID := strings.TrimSpace(os.Getenv(EntraClientIDEnvVar))
	if clientID == "" {
		return "", fmt.Errorf("%s is required", EntraClientIDEnvVar)
	}
	clientSecret := strings.TrimSpace(os.Getenv(EntraClientSecretEnvVar))
	if clientSecret == "" {
		return "", fmt.Errorf("%s is required", EntraClientSecretEnvVar)
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("scope", clientID+"/.default")
	form.Set("client_id", clientID)
	form.Set("client_secret", clientSecret)

	tokenReq, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.auth.TokenURL,
		strings.NewReader(form.Encode()),
	)
	if err != nil {
		return "", fmt.Errorf("build Entra token request: %w", err)
	}
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	entraClient := &http.Client{Timeout: c.client.Timeout}
	resp, err := entraClient.Do(tokenReq)
	if err != nil {
		return "", fmt.Errorf("Entra token request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		msg := strings.TrimSpace(string(body))
		if msg == "" {
			return "", fmt.Errorf("Entra token endpoint returned status %d", resp.StatusCode)
		}
		return "", fmt.Errorf("Entra token endpoint returned status %d: %s", resp.StatusCode, msg)
	}

	var payload struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return "", fmt.Errorf("decode Entra token response: %w", err)
	}
	if strings.TrimSpace(payload.AccessToken) == "" {
		return "", fmt.Errorf("Entra token response missing access_token")
	}
	return "Bearer " + payload.AccessToken, nil
}
