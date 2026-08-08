package tokenprovider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestClientFetchTokenHappyPath(t *testing.T) {
	t.Parallel()

	var sawAuthHeader bool
	var requestBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Method; got != http.MethodPost {
			t.Fatalf("method = %s", got)
		}
		if got := r.Header.Get("Content-Type"); !strings.Contains(got, "application/json") {
			t.Fatalf("content type = %q", got)
		}
		if r.Header.Get("Authorization") != "" {
			sawAuthHeader = true
		}
		var err error
		requestBody, err = io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{
			"token":          "token-123",
			"auth_target_id": "VisionLink",
			"retrieved_at":   "2026-07-07T17:58:58.391523Z",
			"source":         "cache",
			"entitlements":   "notes:read notes:write",
		})
	}))
	defer srv.Close()

	client := NewClient(Config{
		URL:  srv.URL,
		Auth: AuthConfig{Type: AuthTypeNone},
	})
	token, err := client.FetchToken(context.Background(), TokenRequest{UserType: "readwrite:TD00"})
	if err != nil {
		t.Fatalf("FetchToken error = %v", err)
	}
	if token.Token != "token-123" {
		t.Fatalf("token = %q", token.Token)
	}
	if token.Entitlements != "notes:read notes:write" {
		t.Fatalf("entitlements = %q", token.Entitlements)
	}

	var request map[string]string
	if err := json.Unmarshal(requestBody, &request); err != nil {
		t.Fatalf("unmarshal request body: %v", err)
	}
	if request["userType"] != "readwrite:TD00" || len(request) != 1 {
		t.Fatalf("request body = %#v", request)
	}
	if _, ok := request["clientId"]; ok {
		t.Fatalf("request body unexpectedly included client credentials: %#v", request)
	}
	if sawAuthHeader {
		t.Fatal("request unexpectedly included Authorization header")
	}
}

func TestClientFetchTokenFailureModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		handler    http.HandlerFunc
		wantSubstr string
	}{
		{
			name: "non-2xx status",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "upstream unavailable", http.StatusServiceUnavailable)
			},
			wantSubstr: "status 503",
		},
		{
			name: "invalid JSON",
			handler: func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
			},
			wantSubstr: "invalid JSON",
		},
		{
			name: "missing token",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(map[string]string{"auth_target_id": "VisionLink"})
			},
			wantSubstr: "missing token",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(tc.handler)
			defer srv.Close()

			client := NewClient(Config{
				URL:  srv.URL,
				Auth: AuthConfig{Type: AuthTypeNone},
			})
			_, err := client.FetchToken(context.Background(), TokenRequest{UserType: "readwrite:TD00"})
			if err == nil || !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error = %v, want substring %q", err, tc.wantSubstr)
			}
		})
	}
}

func TestClientFetchTokenTimeoutOrConnectionFailure(t *testing.T) {
	t.Parallel()

	var hitCount atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hitCount.Add(1)
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"token":"late-token"}`))
	}))
	defer srv.Close()

	client := NewClient(Config{
		URL:     srv.URL,
		Auth:    AuthConfig{Type: AuthTypeNone},
		Timeout: 25 * time.Millisecond,
	})
	_, err := client.FetchToken(context.Background(), TokenRequest{UserType: "readwrite:TD00"})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "timeout") &&
		!strings.Contains(strings.ToLower(err.Error()), "deadline") &&
		!strings.Contains(strings.ToLower(err.Error()), "request failed") {
		t.Fatalf("error = %v", err)
	}
	if hitCount.Load() == 0 {
		t.Fatal("expected token provider endpoint to be called")
	}
}

func TestClientFetchTokenWithOAuth2Authorization(t *testing.T) {
	t.Setenv(EntraClientIDEnvVar, "aex-client-id")
	t.Setenv(EntraClientSecretEnvVar, "aex-client-secret")

	var gotAuth string
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_ = json.NewEncoder(w).Encode(map[string]string{"token": "provider-token"})
	}))
	defer provider.Close()

	var gotForm url.Values
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Content-Type"); !strings.Contains(got, "application/x-www-form-urlencoded") {
			t.Fatalf("content type = %q", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		gotForm, err = url.ParseQuery(string(body))
		if err != nil {
			t.Fatalf("parse form: %v", err)
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"access_token": "entra-token"})
	}))
	defer tokenSrv.Close()

	client := NewClient(Config{
		URL: provider.URL,
		Auth: AuthConfig{
			Type:     AuthTypeOAuth2,
			TokenURL: tokenSrv.URL,
		},
	})

	_, err := client.FetchToken(context.Background(), TokenRequest{UserType: "readwrite:TD00"})
	if err != nil {
		t.Fatalf("FetchToken error = %v", err)
	}
	if gotAuth != "Bearer entra-token" {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotForm.Get("grant_type") != "client_credentials" {
		t.Fatalf("grant_type = %q", gotForm.Get("grant_type"))
	}
	if gotForm.Get("scope") != "aex-client-id/.default" {
		t.Fatalf("scope = %q", gotForm.Get("scope"))
	}
	if gotForm.Get("client_id") != "aex-client-id" {
		t.Fatalf("client_id = %q", gotForm.Get("client_id"))
	}
	if gotForm.Get("client_secret") != "aex-client-secret" {
		t.Fatalf("client_secret = %q", gotForm.Get("client_secret"))
	}
}

func TestClientFetchTokenOAuth2MissingEnvironment(t *testing.T) {
	client := NewClient(Config{
		URL: "https://token-provider.example.com/v1/tokens",
		Auth: AuthConfig{
			Type:     AuthTypeOAuth2,
			TokenURL: "https://login.microsoftonline.com/tenant/oauth2/v2.0/token",
		},
	})

	if _, err := client.FetchToken(context.Background(), TokenRequest{UserType: "readwrite:TD00"}); err == nil {
		t.Fatal("expected missing-env error")
	}
}
