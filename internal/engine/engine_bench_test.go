package engine

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ilyaus/api-test-runner/internal/auth"
)

// BenchmarkEngineRun measures per-scenario engine overhead against a local
// no-op server. The constitution targets sub-millisecond engine overhead per
// scenario (excluding real network latency); a loopback server keeps transport
// cost negligible so the measurement reflects compile/plan/assert work.
func BenchmarkEngineRun(b *testing.B) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	const file = "# GET /ping - Test Scenarios\n\nBase URL: `http://x`\n\n---\n\n" +
		"## Scenario 1: ping\n\n**Purpose:** ping.\n\n**Endpoint:** `GET /ping`\n\n**Payload:** N/A\n\n" +
		"**Headers:**\n\n```json\n{ \"Authorization\": \"Bearer <t>\" }\n```\n\n" +
		"**Expected Result:**\n\n- **Status Code:** 200 OK\n- **Response Body:** Empty (no content schema defined)\n"

	in := RunInput{
		Inputs:         []FileInput{{Path: "GET-ping.md", Content: file}},
		BaseURL:        srv.URL,
		Auth:           auth.AuthConfig{Values: map[string]string{"t": "tok"}},
		MaxParallelism: 1,
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Run(context.Background(), in); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()

	// Assert the constitution's sub-millisecond per-scenario overhead goal. The
	// loopback server makes transport cost negligible, so per-op time reflects
	// engine work (compile/plan/execute/assert).
	if b.N > 0 {
		perOp := b.Elapsed().Nanoseconds() / int64(b.N)
		if perOp > 1_000_000 {
			b.Fatalf("per-scenario overhead %d ns exceeds 1ms goal", perOp)
		}
	}
}
