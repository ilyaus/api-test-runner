// Package parser is the compilation layer: it turns Markdown scenario files
// (parsed via the goldmark AST) into model structs. This file implements the
// lenient baseline extractor for well-formed files; strict template validation
// with rich error context lives in validation.go.
package parser

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"

	"github.com/ilyaus/api-test-runner/internal/model"
)

var md = goldmark.New(goldmark.WithExtensions(extension.GFM))

var (
	scenarioHeadingRe = regexp.MustCompile(`^Scenario\s+(\d+)\s*:?\s*(.*)$`)
	variableTokenRe   = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
	statusCodeRe      = regexp.MustCompile(`^\s*(\d{3})\s*(.*)$`)
)

// Parse converts a single Markdown document into a model.ScenarioFile using the
// goldmark AST. It is lenient: structural problems surface as best-effort empty
// fields rather than errors (strict validation is performed separately).
func Parse(path string, src []byte) (model.ScenarioFile, error) {
	file := model.ScenarioFile{Path: path}
	doc := md.Parser().Parse(text.NewReader(src))

	var cur *model.Scenario
	pendingSlot := ""
	expectingPreconditions := false

	flush := func() {
		if cur != nil {
			var payload, body string
			if cur.Payload != nil {
				payload = string(*cur.Payload)
			}
			if cur.Expected.Body != nil {
				body = string(*cur.Expected.Body)
			}
			cur.Consumes = consumedVars(cur.PathAndQuery, payload, body)
			file.Scenarios = append(file.Scenarios, *cur)
			cur = nil
		}
	}

	for c := doc.FirstChild(); c != nil; c = c.NextSibling() {
		switch n := c.(type) {
		case *ast.Heading:
			txt := strings.TrimSpace(inlineText(n, src))
			if n.Level == 1 {
				file.Title = txt
				continue
			}
			if n.Level == 2 {
				if m := scenarioHeadingRe.FindStringSubmatch(txt); m != nil {
					flush()
					num, _ := strconv.Atoi(m[1])
					cur = &model.Scenario{Number: num, Title: strings.TrimSpace(m[2])}
					pendingSlot = ""
					expectingPreconditions = false
					continue
				}
				if strings.EqualFold(txt, "Runtime Preconditions") {
					expectingPreconditions = true
				}
			}

		case *east.Table:
			if expectingPreconditions && cur == nil {
				file.Preconditions = parsePreconditions(n, src)
				expectingPreconditions = false
			}

		case *ast.Paragraph, *ast.TextBlock:
			txt := strings.TrimSpace(inlineText(n, src))
			if cur == nil {
				if v, ok := afterLabel(txt, "Source"); ok {
					file.Source = v
				} else if v, ok := afterLabel(txt, "Base URL"); ok {
					file.DocumentaryBaseURL = v
				}
				continue
			}
			pendingSlot = applyScenarioLabel(cur, txt, pendingSlot)

		case *ast.List:
			if cur != nil {
				pendingSlot = parseExpectedList(cur, n, src)
			}

		case *ast.FencedCodeBlock:
			if cur == nil {
				continue
			}
			content := codeBlockContent(n, src)
			switch pendingSlot {
			case "payload":
				raw := json.RawMessage([]byte(content))
				cur.Payload = &raw
			case "headers":
				cur.Headers = parseHeadersJSON(content)
			case "body":
				raw := json.RawMessage([]byte(content))
				cur.Expected.Body = &raw
			}
			pendingSlot = ""
		}
	}
	flush()
	return file, nil
}

// applyScenarioLabel interprets a bold-label paragraph and returns the next
// pending fenced-block slot.
func applyScenarioLabel(cur *model.Scenario, txt, pending string) string {
	if v, ok := afterLabel(txt, "Purpose"); ok {
		cur.Purpose = v
		return ""
	}
	if v, ok := afterLabel(txt, "Endpoint"); ok {
		method, pathQuery := splitEndpoint(v)
		cur.Method = method
		cur.PathAndQuery = pathQuery
		return ""
	}
	if v, ok := afterLabel(txt, "Payload"); ok {
		if strings.EqualFold(strings.TrimSpace(v), "N/A") {
			return ""
		}
		return "payload"
	}
	if _, ok := afterLabel(txt, "Headers"); ok {
		return "headers"
	}
	if _, ok := afterLabel(txt, "Expected Result"); ok {
		return ""
	}
	return pending
}

// parseExpectedList reads the Expected Result bullet list and returns the next
// pending slot ("body" when a fenced response body follows).
func parseExpectedList(cur *model.Scenario, list ast.Node, src []byte) string {
	pending := ""
	for li := list.FirstChild(); li != nil; li = li.NextSibling() {
		item := strings.TrimSpace(inlineText(li, src))
		switch {
		case hasLabel(item, "Status Code"):
			v, _ := afterLabel(item, "Status Code")
			if m := statusCodeRe.FindStringSubmatch(v); m != nil {
				cur.Expected.StatusCode, _ = strconv.Atoi(m[1])
				cur.Expected.ReasonPhrase = strings.TrimSpace(m[2])
			}
		case hasLabel(item, "Response Headers"):
			v, _ := afterLabel(item, "Response Headers")
			for name, value := range parseResponseHeaders(v) {
				if cur.Expected.Headers == nil {
					cur.Expected.Headers = map[string]string{}
				}
				cur.Expected.Headers[name] = value
			}
		case hasLabel(item, "Response Body"):
			v, _ := afterLabel(item, "Response Body")
			v = strings.TrimSpace(v)
			if v == "" {
				pending = "body"
			} else if strings.HasPrefix(strings.ToLower(v), "empty") {
				cur.Expected.BodyIsEmpty = true
			}
		}
	}
	return pending
}

// parsePreconditions reads the runtime-preconditions GFM table.
func parsePreconditions(table ast.Node, src []byte) []model.Precondition {
	var out []model.Precondition
	for row := table.FirstChild(); row != nil; row = row.NextSibling() {
		if _, ok := row.(*east.TableHeader); ok {
			continue
		}
		if _, ok := row.(*east.TableRow); !ok {
			continue
		}
		var cells []string
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			cells = append(cells, strings.TrimSpace(inlineText(cell, src)))
		}
		if len(cells) < 4 {
			continue
		}
		out = append(out, model.Precondition{
			Variable:      strings.Trim(cells[0], "` "),
			Source:        parseSource(cells[1]),
			RequiredBy:    parseRequiredBy(cells[2]),
			CleanupOwners: parseCleanupOwners(cells[2]),
			Behavior:      parseBehavior(cells[3]),
		})
	}
	return out
}

func parseSource(s string) model.PreconditionSource {
	src := model.PreconditionSource{Raw: s}
	low := strings.ToLower(s)
	if strings.Contains(low, "header") {
		src.IsHeader = true
		// e.g. "... response `ETag` header"
		if i := strings.Index(low, "response"); i >= 0 {
			rest := strings.TrimSpace(s[i+len("response"):])
			rest = strings.TrimSuffix(strings.TrimSpace(strings.TrimSuffix(rest, "header")), " ")
			src.ResponseField = strings.Trim(rest, "` ")
		}
	} else if i := strings.LastIndex(s, "."); i >= 0 {
		// e.g. "... response `.noteId`"
		field := strings.Trim(s[i:], "` ")
		src.ResponseField = field
	}
	if strings.Contains(low, "setup") || strings.Contains(low, "runner setup") {
		src.SetupOnly = true
	}
	// Producer operation: leading "METHOD /path" if present.
	if m := regexp.MustCompile("`?([A-Z]+)\\s+(/[^`\\s]*)`?").FindStringSubmatch(s); m != nil {
		src.ProducerOp = m[1] + " " + m[2]
	}
	return src
}

// scenarioSegmentRe matches an optional "METHOD /path" qualifier followed by
// "Scenario N" or "Scenarios N, M, ...", e.g. "DELETE /notes/{id} Scenario 1"
// or bare "Scenarios 1, 3". Table cell text is extracted from the parsed
// Markdown AST (see inlineText), which strips inline-code backtick markup, so
// this matches the qualifier as plain "METHOD /path" text, not literal
// backticks.
var scenarioSegmentRe = regexp.MustCompile(`(?:([A-Z]+)\s+(/\S+)\s+)?Scenarios?\s+([0-9,\s]+)`)

// parseScenarioRefs splits a Required By cell into ";"-separated segments and
// extracts the scenario numbers referenced by each, along with an optional
// cross-file "METHOD /path" operation qualifier. A bare "Scenario N" (no
// qualifier) resolves within the same file as the precondition declaration;
// a qualified reference (e.g. "`DELETE /notes/{id}` Scenario 1") resolves
// against that operation in any provided file, supporting a single
// documentation-style Required By cell that names consumers/owners living in
// other scenario files.
func parseScenarioRefs(s string) []model.ScenarioRef {
	var refs []model.ScenarioRef
	for _, part := range strings.Split(s, ";") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		m := scenarioSegmentRe.FindStringSubmatch(part)
		if m == nil {
			continue
		}
		var op string
		if m[1] != "" {
			op = m[1] + " " + strings.TrimSpace(m[2])
		}
		for _, numStr := range regexp.MustCompile(`\d+`).FindAllString(m[3], -1) {
			if n, err := strconv.Atoi(numStr); err == nil {
				refs = append(refs, model.ScenarioRef{Op: op, Number: n})
			}
		}
	}
	return refs
}

func parseRequiredBy(s string) []model.ScenarioRef {
	return parseScenarioRefs(s)
}

// parseCleanupOwners returns the scenario refs from the ";"-separated
// segments of a Required By cell that are annotated "(cleanup owner)"
// (case-insensitive). The annotation is scoped to the specific segment it
// appears in, so a cell can mix ordinary consumers with a single
// cleanup-owner segment, e.g. "`PUT /notes/{id}` Scenario 1; `DELETE
// /notes/{id}` Scenario 1 (cleanup owner)".
func parseCleanupOwners(s string) []model.ScenarioRef {
	var refs []model.ScenarioRef
	for _, part := range strings.Split(s, ";") {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" || !strings.Contains(strings.ToLower(trimmed), "cleanup owner") {
			continue
		}
		refs = append(refs, parseScenarioRefs(trimmed)...)
	}
	return refs
}

func parseBehavior(s string) model.RunnerBehavior {
	low := strings.ToLower(s)
	switch {
	case strings.Contains(low, "setup"):
		return model.UseSetupResource
	case strings.Contains(low, "fetch live"):
		return model.FetchLive
	case strings.Contains(low, "null uuid"):
		return model.UseNullUUID
	default:
		return model.SkipIfUnavailable
	}
}

// consumedVars returns the distinct {VARIABLE} token names referenced across
// all provided sources (endpoint, payload, expected body), in first-seen order.
func consumedVars(parts ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, part := range parts {
		for _, m := range variableTokenRe.FindAllStringSubmatch(part, -1) {
			name := strings.TrimSpace(m[1])
			if name != "" && !seen[name] {
				seen[name] = true
				out = append(out, name)
			}
		}
	}
	return out
}

// --- text helpers ---

func inlineText(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(node ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch t := node.(type) {
		case *ast.Text:
			b.Write(t.Segment.Value(src))
			if t.SoftLineBreak() || t.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(t.Value)
		}
		return ast.WalkContinue, nil
	})
	return b.String()
}

func codeBlockContent(n *ast.FencedCodeBlock, src []byte) string {
	var b strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	return strings.TrimSpace(b.String())
}

// afterLabel returns the trimmed text following "<label>:" and whether txt
// starts with that label (case-insensitive on the label word).
func afterLabel(txt, label string) (string, bool) {
	if !hasLabel(txt, label) {
		return "", false
	}
	rest := txt[len(label):]
	rest = strings.TrimLeft(rest, ": \t")
	return strings.TrimSpace(rest), true
}

func hasLabel(txt, label string) bool {
	if len(txt) < len(label) {
		return false
	}
	if !strings.EqualFold(txt[:len(label)], label) {
		return false
	}
	rest := strings.TrimLeft(txt[len(label):], " \t")
	return strings.HasPrefix(rest, ":")
}

func splitEndpoint(v string) (method, pathQuery string) {
	fields := strings.Fields(v)
	if len(fields) == 0 {
		return "", ""
	}
	if len(fields) == 1 {
		return "", fields[0]
	}
	return fields[0], strings.Join(fields[1:], " ")
}

// headerBoundaryRe locates the start of each `Name:` entry within a Response
// Headers line, anchored to the string start or a preceding comma so that colons
// inside a header value are not mistaken for a new header.
var headerBoundaryRe = regexp.MustCompile(`(?:^|,\s*)([A-Za-z][A-Za-z0-9-]*):\s*`)

// parseResponseHeaders splits a Response Headers line that may list several
// comma-separated `Name: value` pairs (e.g. "Location: /notes/<uuid>,
// X-Cat-API-Tracking-Id: <present_string>") into a name→value map.
func parseResponseHeaders(v string) map[string]string {
	locs := headerBoundaryRe.FindAllStringSubmatchIndex(v, -1)
	if len(locs) == 0 {
		if name, value, ok := splitHeader(v); ok {
			return map[string]string{name: value}
		}
		return nil
	}
	out := map[string]string{}
	for i, loc := range locs {
		name := v[loc[2]:loc[3]]
		valueStart := loc[1]
		valueEnd := len(v)
		if i+1 < len(locs) {
			valueEnd = locs[i+1][0]
		}
		out[name] = strings.TrimSpace(v[valueStart:valueEnd])
	}
	return out
}

func splitHeader(v string) (name, value string, ok bool) {
	i := strings.Index(v, ":")
	if i < 0 {
		return "", "", false
	}
	return strings.TrimSpace(v[:i]), strings.TrimSpace(v[i+1:]), true
}

func parseHeadersJSON(content string) map[string]string {
	out := map[string]string{}
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return map[string]string{}
	}
	return out
}

// describe is a small helper for error messages (kept for validation reuse).
func describe(n ast.Node) string { return fmt.Sprintf("%T", n) }
