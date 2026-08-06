# Quickstart & Validation Guide: API Test Runner

**Feature**: API Test Runner | **Date**: 2026-06-21 | **Plan**: [plan.md](./plan.md)

This guide proves the feature works end-to-end. It references the [data model](./data-model.md) and [contracts](./contracts/) rather than restating them. Implementation bodies live in the tasks/implementation phase, not here.

## Prerequisites

- Go 1.26 (constitution floor 1.21+); build with `CGO_ENABLED=0`.
- Module: `github.com/ilyaus/api-test-runner` (run `go mod init` if `go.mod` is absent).
- Dependencies: `github.com/yuin/goldmark`, `github.com/aws/aws-lambda-go` (both pure Go).
- Sample scenarios: `docs/samples/POST-notes.md`, `docs/samples/GET-notes-noteId.md`.
- Template reference: `docs/templates/api-scenario-template.md`.

## Build

```bash
# CLI binary
CGO_ENABLED=0 go build -o bin/api-test-runner ./cmd/runner

# Lambda binary (custom runtime: provided.al2 / al2023)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/bootstrap ./cmd/lambda
```

## Author the auth config

Create `auth.json` per [`contracts/auth-config.schema.json`](./contracts/auth-config.schema.json):

```json
{
  "ENTITLEMENTS_USER_1": "notes:read notes:write",
  "ENTITLEMENTS_INVALID": "notes:read",
  "valid_oauth2_token": "<paste-a-test-token>"
}
```

## Validation scenarios

Each scenario below maps to spec requirements/success criteria. Run against a reachable API (or the in-repo `httptest` mock used by integration tests).

### V0 — Dry-run validation only (FR-005a, FR-019, FR-020)

```bash
bin/api-test-runner --scenarios docs/samples \
  --base-url https://api.example.com --auth-config ./auth.json --dry-run
```

**Expected**: exit `0`; stdout is the structured run report, includes `"dryRun": true`, reports the discovered scenarios in `summary`, and creates no files under `reports/`.

### V1 — Execute a single file (US1 / FR-001, FR-014, FR-015, SC-001)

```bash
bin/api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json > report.json
echo "exit=$?"
```

**Expected**: stdout is a JSON document validating against [`report.schema.json`](./contracts/report.schema.json); one `results[]` entry per scenario; `reportDirectory`, `summaryCsvPath`, and `detailedJsonPath` are present; exit `0` if all passed, `1` if any failed.

### V2 — Recursive folder discovery (US1 / FR-002, SC-001, clarify Q5)

```bash
bin/api-test-runner --scenarios docs/samples \
  --base-url https://api.example.com --auth-config ./auth.json | jq '.summary'
```

**Expected**: scenarios from every `.md` under `docs/samples` (and any subfolders) are discovered and counted in `summary.total`.

### V3 — Named auth value substitution (US2 / FR-009, FR-012, SC-004)

**Expected**: a scenario header referencing `<ENTITLEMENTS_USER_1>` is sent with the configured `ENTITLEMENTS_USER_1` value; the read-only `<ENTITLEMENTS_INVALID>` scenario produces the expected `403`; the no-auth scenario produces `401`. Verify in `results[].request.headers` (full values, not redacted in v1) and `results[].actual.statusCode`.

### V4 — Undefined auth placeholder fails fast (US2 / FR-010, SC-004)

Remove `ENTITLEMENTS_USER_1` from `auth.json`, then re-run V1.

**Expected**: exit `2`; report has `globalErrors[]` with `kind: "input"` (or auth resolution error) naming the missing `ENTITLEMENTS_USER_1`; no dependent request is sent.

### V5 — Base URL is authoritative (US1 / FR-003, base-URL-mismatch edge case)

Run V1 with `--base-url https://staging.example.com` even though the files say `http://localhost:8080`.

**Expected**: every `results[].request.url` starts with `https://staging.example.com`.

### V6 — Cross-scenario preconditions resolve & order (US3 / FR-016–FR-018a, SC-007)

Run the folder so `POST-notes.md` Scenario 1 (produces `CREATED_NOTE_ID_1`) precedes `GET-notes-noteId.md` Scenario 1 (consumes it).

**Expected**: the GET happy-path request URL contains the captured note ID from the POST response; the producer always runs before the consumer across repeated runs.

### V7 — Unresolved precondition fails before requests (US3 / FR-019, SC-005)

Run only `docs/samples/GET-notes-noteId.md` (its `CREATED_NOTE_ID_1` producer in `POST-notes.md` is absent).

**Expected**: exit `2`; `globalErrors[]` with `kind: "precondition"` naming `CREATED_NOTE_ID_1` and the requiring scenario; no HTTP request is sent for the dependent scenario.

### V8 — Circular precondition detected (US3 / FR-020)

Use a crafted fixture where two scenarios produce/consume each other's variables.

**Expected**: exit `2`; `globalErrors[]` with `kind: "cycle"` naming both scenarios.

### V9 — Strict template validation (US4 / FR-006–FR-008, SC-006)

Use a malformed fixture (e.g., missing the `# [METHOD] [PATH] - Test Scenarios` H1).

**Expected**: exit `2`; `globalErrors[]` with `kind: "parse"`, the file path, and the specific rule violated.

### V10 — Semantic body matching (FR-015a, clarify Q1)

Point at a happy-path scenario whose expected body mixes concrete values and tokens (`<present_string>`, `<uuid>`).

**Expected**: pass when concrete fields match and token fields are present/correct-typed, even if the actual response contains additional fields not listed in the expected body.

## Automated test commands

```bash
# Unit tests (co-located *_test.go: parser, interpolate, planner, assert, state)
go test ./...

# Integration tests (engine end-to-end against net/http/httptest mock)
go test ./tests/integration/...

# Vet + build both entry points (CGO disabled)
go vet ./... && CGO_ENABLED=0 go build ./...
```

## Done-when checklist

- [ ] V0 behaves as described above.
- [ ] V1–V10 behave as described above.
- [ ] `go test ./...` passes with co-located unit tests for every parsing rule, interpolator, and assertion validator (constitution TDD).
- [ ] Report output validates against `contracts/report.schema.json`; auth input validates against `contracts/auth-config.schema.json`.
- [ ] CLI and Lambda produce structurally identical reports for equivalent inputs (SC-008).
