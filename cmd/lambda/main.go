// Command lambda is the AWS Lambda entry point. It decodes an invocation event
// into engine.RunInput, calls engine.Run, and returns the run report. Behavior
// is identical to the CLI (FR-025, SC-008). Build with CGO_ENABLED=0.
package main

import (
	"context"
	"time"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/ilyaus/api-test-runner/internal/auth"
	"github.com/ilyaus/api-test-runner/internal/engine"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// InlineFile is a {path, content} scenario file supplied inline in the event.
type InlineFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// RunRequest is the Lambda invocation event (see contracts/lambda-event.md).
type RunRequest struct {
	Scenarios       string            `json:"scenarios,omitempty"`
	ScenariosInline []InlineFile      `json:"scenariosInline,omitempty"`
	BaseURL         string            `json:"baseUrl"`
	AuthConfig      map[string]string `json:"authConfig"`
	MaxParallelism  int               `json:"maxParallelism,omitempty"`
	TimeoutSeconds  int               `json:"timeoutSeconds,omitempty"`
}

// Handle decodes the event, runs the engine, and returns the report. Expected
// failure modes are reported via the report's outcome/globalErrors; a returned
// Go error is reserved for unexpected internal faults.
func Handle(ctx context.Context, req RunRequest) (report.RunReport, error) {
	in := engine.RunInput{
		ScenariosPath:  req.Scenarios,
		BaseURL:        req.BaseURL,
		Auth:           auth.AuthConfig{Values: req.AuthConfig},
		MaxParallelism: req.MaxParallelism,
	}
	if req.TimeoutSeconds > 0 {
		in.Timeout = time.Duration(req.TimeoutSeconds) * time.Second
	}
	for _, f := range req.ScenariosInline {
		in.Inputs = append(in.Inputs, engine.FileInput{Path: f.Path, Content: f.Content})
	}
	return engine.Run(ctx, in)
}

func main() {
	lambda.Start(Handle)
}
