// This file implements strict template validation (User Story 4). Unlike the
// lenient Parse path, Validate enforces the structural rules of the scenario
// template and returns rich, locatable diagnostics (ParseError) instead of
// panicking, so a single malformed file aborts the run with an author-actionable
// message (FR-006, FR-008).
package parser

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

// ParseError is a typed, locatable template-validation failure.
type ParseError struct {
	File    string
	Section string
	Rule    string
	Message string
}

// Error renders a single diagnostic.
func (e ParseError) Error() string {
	loc := e.File
	if e.Section != "" {
		loc += " (" + e.Section + ")"
	}
	return fmt.Sprintf("%s: %s [%s]", loc, e.Message, e.Rule)
}

// Validate checks src against the strict scenario template and returns every
// violation found (empty slice means the file conforms). It never panics.
func Validate(path string, src []byte) []ParseError {
	doc := md.Parser().Parse(text.NewReader(src))
	var errs []ParseError

	add := func(section, rule, msg string) {
		errs = append(errs, ParseError{File: path, Section: section, Rule: rule, Message: msg})
	}

	// Rule: the document must open with a level-1 "# ... - Test Scenarios" heading.
	if h := firstHeading(doc); h == nil {
		add("document", "missing-h1", "file has no headings; expected a level-1 title")
	} else if h.Level != 1 {
		add("document", "missing-h1", fmt.Sprintf("file must start with a level-1 H1 title, found H%d", h.Level))
	}

	expectedNum := 1
	var (
		curNum int
		inScn  bool
		labels map[string]bool
		slot   string
	)
	finishScenario := func() {
		if !inScn {
			return
		}
		section := fmt.Sprintf("Scenario %d", curNum)
		for _, label := range []string{"Purpose", "Endpoint", "Expected Result"} {
			if !labels[label] {
				add(section, "missing-label", fmt.Sprintf("scenario is missing the **%s:** label", label))
			}
		}
	}

	for c := doc.FirstChild(); c != nil; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Heading:
			txt := strings.TrimSpace(inlineText(n, src))
			if n.Level == 2 {
				if m := scenarioHeadingRe.FindStringSubmatch(txt); m != nil {
					finishScenario()
					num, _ := strconv.Atoi(m[1])
					if num != expectedNum {
						add(fmt.Sprintf("Scenario %d", num), "scenario-numbering",
							fmt.Sprintf("scenarios must be numbered consecutively from 1; expected Scenario %d, found Scenario %d", expectedNum, num))
					}
					expectedNum = num + 1
					curNum = num
					inScn = true
					labels = map[string]bool{}
					slot = ""
				}
			}

		case *ast.Paragraph, *ast.TextBlock:
			txt := strings.TrimSpace(inlineText(n, src))
			if !inScn {
				continue
			}
			switch {
			case hasLabel(txt, "Purpose"):
				labels["Purpose"] = true
			case hasLabel(txt, "Endpoint"):
				labels["Endpoint"] = true
			case hasLabel(txt, "Expected Result"):
				labels["Expected Result"] = true
			case hasLabel(txt, "Payload"):
				if v, _ := afterLabel(txt, "Payload"); strings.EqualFold(strings.TrimSpace(v), "N/A") {
					slot = ""
				} else {
					slot = "payload"
				}
			case hasLabel(txt, "Headers"):
				slot = "headers"
			}

		case *ast.FencedCodeBlock:
			if !inScn || slot == "" {
				continue
			}
			content := codeBlockContent(n, src)
			if (slot == "payload" || slot == "headers") && !json.Valid([]byte(content)) {
				add(fmt.Sprintf("Scenario %d", curNum), "invalid-json",
					fmt.Sprintf("the **%s** fenced block must contain valid JSON", strings.Title(slot)))
			}
			slot = ""
		}
	}
	finishScenario()

	if expectedNum == 1 {
		add("document", "no-scenarios", "file declares no scenarios")
	}
	return errs
}

func firstHeading(doc ast.Node) *ast.Heading {
	for c := doc.FirstChild(); c != nil; c = c.NextSibling() {
		if h, ok := c.(*ast.Heading); ok {
			return h
		}
	}
	return nil
}
