# Implementation Plan: Report Outputs

**Branch**: `002-report-outputs` | **Date**: 2026-06-23 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/002-report-outputs/spec.md`

## Summary

Add durable CLI report artifacts for API Test Runner runs that complete without global errors and are not dry runs. The CLI will continue to write the structured `RunReport` JSON to stdout for every run. For successful non-dry runs and non-global-error failure runs, it will also save that same detailed run report as JSON plus a compact CSV summary under a unique timestamped `./reports/<date-time>/` directory. Runs with global errors, dry runs, or report-write failures do not produce report files. Report JSON/CSV values must preserve readable placeholders such as `<string>` instead of HTML, Unicode, or URL escaping them, except for normal data-format escaping and actual URL values.

Technical approach: keep the core engine unchanged as the producer of `report.RunReport`; add a report-output layer that formats/writes artifacts using standard library JSON and CSV encoders; update the CLI adapter to decide whether to persist reports, emit the structured stdout report with or without report-path fields, and preserve existing exit-code semantics. Use deterministic UTC timestamps and collision-safe directory creation. Keep all file output code independent of the Markdown parser and network execution layer.

## Technical Context

**Language/Version**: Go 1.26.4 (constitution floor: Go 1.21+); pure Go, CGO disabled (`CGO_ENABLED=0`).

**Primary Dependencies**:

* Existing dependencies remain unchanged: `github.com/yuin/goldmark`, `github.com/aws/aws-lambda-go`, `github.com/santhosh-tekuri/jsonschema/v6`.
* Standard library for this feature: `encoding/json`, `encoding/csv`, `os`, `path/filepath`, `time`, `io`, `errors`, `fmt`.

**Storage**: Local filesystem artifacts under `./reports/<date-time>/`; no database or remote storage.

**Testing**: Native Go tests with `go test ./...`; package-level unit tests for CSV/JSON/report path generation; CLI integration tests using temporary working directories and `httptest` scenario runs.

**Target Platform**: CLI on Linux/macOS and existing AWS Lambda build remains unaffected. This feature changes CLI output behavior only; Lambda continues returning the run report unless a later feature updates that contract.

**Project Type**: Single Go project with library core plus thin CLI and Lambda entry points.

**Performance Goals**: Report writing should be linear in result count and add negligible overhead relative to scenario execution; CLI stdout remains a single parseable JSON document regardless of detailed report size.

**Constraints**: Pure Go; no CGO; standard-library priority; no panic-based report generation; preserve existing exit-code behavior; do not create report files for global-error or dry-run runs; preserve readable report values by disabling JSON HTML escaping and avoiding URL/HTML/Unicode escaping except where required by format or actual URL values.

**Scale/Scope**: Hundreds to low-thousands of scenario rows per run, one report directory per CLI invocation, two report files per non-global-error run.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Constitution Principle | Gate | Status |
| --- | --- | --- |
| Pure Go / Zero native C deps | Uses only Go standard library additions; existing deps are pure Go | PASS |
| Standard Library Priority | JSON, CSV, file paths, time, and file I/O use stdlib packages | PASS |
| Error Handling | Report write and directory errors return typed/wrapped errors to CLI; no panic/recover flow | PASS |
| Concurrency & Safety | Report writing happens after `engine.Run`; no shared mutable runtime state is introduced | PASS |
| Test-Driven Foundation | Unit and integration tests planned for path generation, CSV rows, JSON escaping, CLI stdout, and global-error behavior | PASS |
| Decoupled Interfaces | Parser/network packages remain unchanged; report output consumes `report.RunReport` only | PASS |
| Cloud Adaptation | CLI adapter handles local artifact persistence; engine API and Lambda adapter stay context-based and unchanged | PASS |

No violations. **Complexity Tracking is empty**.

## Project Structure

### Documentation (this feature)

```text
specs/002-report-outputs/
├── plan.md
├── spec.md
├── research.md
├── data-model.md
├── quickstart.md
├── contracts/
│   ├── cli-output.schema.json
│   ├── detailed-json.md
│   └── summary-csv.md
└── tasks.md
```

### Source Code (repository root)

```text
cmd/
└── runner/
    └── main.go                 # CLI emits structured stdout JSON and writes artifacts

internal/
├── report/
│   ├── report.go               # Existing detailed RunReport model
│   ├── output.go               # Planned artifact/CLI output data types and writers
│   └── output_test.go          # Planned unit tests for paths, CSV, JSON escaping
└── engine/                     # Unchanged producer of report.RunReport

tests/
└── integration/
    └── report_outputs_test.go  # Planned CLI/report artifact integration coverage
```

**Structure Decision**: Keep the single Go project and existing layered architecture. Add report artifact formatting under `internal/report` because it consumes and serializes `RunReport` without depending on parser or network packages. Keep command-line policy in `cmd/runner` because stdout shape, exit code, current working directory, and file creation are CLI adapter responsibilities.

## Complexity Tracking

> No constitution violations. No entries required.

| Violation | Why Needed | Simpler Alternative Rejected Because |
| --------- | ---------- | ------------------------------------ |
| - | - | - |
