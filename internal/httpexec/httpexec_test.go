package httpexec

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestBuildURL(t *testing.T) {
	cases := []struct{ base, path, want string }{
		{"http://h:8080", "/notes", "http://h:8080/notes"},
		{"http://h:8080/", "/notes", "http://h:8080/notes"},
		{"http://h:8080", "notes", "http://h:8080/notes"},
		{"http://h:8080", "", "http://h:8080"},
		{"http://h:8080", "/notes?q=1", "http://h:8080/notes?q=1"},
	}
	for _, c := range cases {
		if got := BuildURL(c.base, c.path); got != c.want {
			t.Errorf("BuildURL(%q,%q)=%q want %q", c.base, c.path, got, c.want)
		}
	}
}

func TestDoSendsRequestAndCaptures(t *testing.T) {
	var gotMethod, gotAuth, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotAuth = r.Header.Get("Authorization")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("X-Reply", "yes")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	resp, err := Do(context.Background(), srv.Client(), Request{
		Method:  "POST",
		URL:     BuildURL(srv.URL, "/notes"),
		Headers: map[string]string{"Authorization": "Bearer t"},
		Body:    []byte(`{"name":"x"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if gotMethod != "POST" || gotAuth != "Bearer t" || gotBody != `{"name":"x"}` {
		t.Errorf("server saw method=%q auth=%q body=%q", gotMethod, gotAuth, gotBody)
	}
	if resp.StatusCode != http.StatusCreated {
		t.Errorf("status = %d", resp.StatusCode)
	}
	if resp.Headers["X-Reply"] != "yes" {
		t.Errorf("missing response header: %v", resp.Headers)
	}
	var m map[string]any
	if err := json.Unmarshal(resp.Body, &m); err != nil || m["ok"] != true {
		t.Errorf("body = %s err=%v", resp.Body, err)
	}
}

func TestDoRespectsContextTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if _, err := Do(ctx, srv.Client(), Request{Method: "GET", URL: srv.URL}); err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestDoRejectsInvalidRequestURL(t *testing.T) {
	tests := []struct {
		name   string
		url    string
		wantIn string
	}{
		{name: "relative URL", url: "/notes", wantIn: "URL must be absolute"},
		{name: "unsupported scheme", url: "ftp://example.com/notes", wantIn: "scheme must be http or https"},
		{name: "missing host", url: "http:///notes", wantIn: "host is required"},
		{name: "userinfo not allowed", url: "http://user:pass@example.com/notes", wantIn: "user info is not allowed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Do(context.Background(), http.DefaultClient, Request{Method: "GET", URL: tt.url})
			if err == nil {
				t.Fatalf("expected error for URL %q", tt.url)
			}
			if !strings.Contains(err.Error(), tt.wantIn) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.wantIn)
			}
		})
	}
}
