package engine

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/ilyaus/api-test-runner/internal/parser"
	"github.com/ilyaus/api-test-runner/internal/report"
)

// validateInputs checks inputs needed for the selected run mode before any
// scenario executes. Dry runs only need scenario sources because they do not
// execute requests or resolve authentication.
func validateInputs(in RunInput) []report.GlobalError {
	var errs []report.GlobalError
	if len(in.Inputs) == 0 && in.ScenariosPath == "" {
		errs = append(errs, report.GlobalError{Kind: report.KindInput, Detail: "scenarios path is required (--scenarios)"})
	}
	if in.DryRun {
		return errs
	}
	if in.BaseURL == "" {
		errs = append(errs, report.GlobalError{Kind: report.KindInput, Detail: "base URL is required (--base-url)"})
	} else if u, err := url.ParseRequestURI(in.BaseURL); err != nil || u.Scheme == "" || u.Host == "" {
		errs = append(errs, report.GlobalError{Kind: report.KindInput, Detail: "base URL is not a valid absolute URL: " + in.BaseURL})
	}
	errs = append(errs, validateAuthenticationMode(in)...)
	if err := in.TokenProvider.Validate(); err != nil {
		errs = append(errs, report.GlobalError{
			Kind:   report.KindInput,
			Detail: "invalid token provider config: " + err.Error(),
		})
	}
	if in.UseSessionId && in.TokenProvider.IsZero() {
		errs = append(errs, report.GlobalError{
			Kind:   report.KindInput,
			Detail: "--use-session-id requires token provider config",
		})
	}
	if in.UseEntitlements && in.Domain == "" && in.TokenProvider.Enabled() {
		errs = append(errs, report.GlobalError{
			Kind:   report.KindInput,
			Detail: "--domain is required when --use-entitlements is used with token provider",
		})
	}
	return errs
}

// rawFile is an unparsed scenario source.
type rawFile struct {
	path    string
	content []byte
}

// gatherFiles resolves the scenario sources (in-memory Inputs or filesystem
// discovery), reads them, and parses each into a model.ScenarioFile. Discovery,
// read, and parse failures become global errors (kinds input/parse).
func gatherFiles(in RunInput) ([]*parsedFile, []report.GlobalError) {
	raws, gerrs := gatherSources(in)
	if len(gerrs) > 0 {
		return nil, gerrs
	}
	if len(raws) == 0 {
		return nil, []report.GlobalError{{Kind: report.KindInput, Detail: "no Markdown scenarios found at " + in.ScenariosPath}}
	}
	var files []*parsedFile
	var parseErrs []report.GlobalError
	for _, r := range raws {
		// Strict template validation (US4): any violation aborts the run before
		// execution as a parse-kind global error (FR-006, FR-008).
		for _, pe := range parser.Validate(r.path, r.content) {
			parseErrs = append(parseErrs, report.GlobalError{
				Kind:   report.KindParse,
				File:   pe.File,
				Detail: fmt.Sprintf("%s: %s [%s]", pe.Section, pe.Message, pe.Rule),
			})
		}
		sf, err := parser.Parse(r.path, r.content)
		if err != nil {
			parseErrs = append(parseErrs, report.GlobalError{Kind: report.KindParse, File: r.path, Detail: err.Error()})
			continue
		}
		files = append(files, &parsedFile{File: sf})
	}
	if len(parseErrs) > 0 {
		return nil, parseErrs
	}
	return files, nil
}

func resolveScenariosPath(userPath string) (string, error) {
	if userPath == "" {
		return "", fmt.Errorf("scenarios path is required (--scenarios)")
	}
	return filepath.Abs(userPath)
}

func gatherSources(in RunInput) ([]rawFile, []report.GlobalError) {
	if len(in.Inputs) > 0 {
		raws := make([]rawFile, 0, len(in.Inputs))
		for _, fi := range in.Inputs {
			raws = append(raws, rawFile{path: fi.Path, content: []byte(fi.Content)})
		}
		return raws, nil
	}
	scenariosPath, err := resolveScenariosPath(in.ScenariosPath)
	if err != nil {
		return nil, []report.GlobalError{{Kind: report.KindInput, Detail: err.Error()}}
	}
	paths, err := discover(scenariosPath)
	if err != nil {
		return nil, []report.GlobalError{{Kind: report.KindInput, Detail: "cannot read scenarios path: " + err.Error()}}
	}
	raws := make([]rawFile, 0, len(paths))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, []report.GlobalError{{Kind: report.KindInput, File: p, Detail: "cannot read file: " + err.Error()}}
		}
		raws = append(raws, rawFile{path: p, content: b})
	}
	return raws, nil
}
