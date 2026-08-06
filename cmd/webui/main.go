// Command webui is an experimental HTTP entry point for the API Test Runner.
// It serves a single-page form and a JSON endpoint that builds an
// engine.RunInput (mirroring cmd/runner) and returns the report.RunReport.
// It is an exploratory spike, not a production feature.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"time"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

//go:embed static
var staticFS embed.FS

// runRequest is the JSON body accepted by POST /api/run; fields mirror the CLI
// flags of cmd/runner.
type runRequest struct {
	Scenarios      string            `json:"scenarios"`
	BaseURL        string            `json:"baseUrl"`
	AuthConfigPath string            `json:"authConfigPath,omitempty"`
	AuthInline     map[string]string `json:"authInline,omitempty"`
	MaxParallelism int               `json:"maxParallelism,omitempty"`
	Timeout        string            `json:"timeout,omitempty"`
	DryRun         bool              `json:"dryRun,omitempty"`
}

func main() {
	addr := flag.String("addr", ":8080", "listen address for the experimental web UI")
	flag.Parse()

	log.Printf("experimental web UI listening on %s", *addr)
	if err := http.ListenAndServe(*addr, newServer()); err != nil {
		log.Fatal(err)
	}
}

func newServer() http.Handler {
	sub, err := fs.Sub(staticFS, "static")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("/api/run", handleRun)
	return mux
}

func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req runRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, inputErrorReport(req.DryRun, "", "cannot decode request: "+err.Error()))
		return
	}

	in := engine.RunInput{
		ScenariosPath:  req.Scenarios,
		BaseURL:        req.BaseURL,
		MaxParallelism: req.MaxParallelism,
		DryRun:         req.DryRun,
	}
	if req.Timeout != "" {
		d, err := time.ParseDuration(req.Timeout)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, inputErrorReport(req.DryRun, "", "invalid timeout: "+err.Error()))
			return
		}
		in.Timeout = d
	}
	switch {
	case req.AuthConfigPath != "":
		cfg, err := auth.LoadFile(req.AuthConfigPath)
		if err != nil {
			writeJSON(w, http.StatusOK, inputErrorReport(req.DryRun, req.AuthConfigPath, "cannot load auth config: "+err.Error()))
			return
		}
		in.Auth = cfg
	case len(req.AuthInline) > 0:
		in.Auth = auth.AuthConfig{Values: req.AuthInline}
	}

	rep, err := engine.Run(context.Background(), in)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, inputErrorReport(req.DryRun, "", "internal error: "+err.Error()))
		return
	}
	writeJSON(w, http.StatusOK, report.PrintableASCIIReport(rep))
}

func inputErrorReport(dryRun bool, file, detail string) report.RunReport {
	return report.RunReport{
		Outcome:      report.OutcomeFailure,
		DryRun:       dryRun,
		Summary:      report.RunSummary{},
		Results:      []report.ScenarioResult{},
		GlobalErrors: []report.GlobalError{{Kind: report.KindInput, File: file, Detail: detail}},
	}
}

func writeJSON(w http.ResponseWriter, status int, rep report.RunReport) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = report.EncodeJSON(w, rep, true)
}
