# Phase 0 Research: Report Outputs

**Feature**: Report Outputs | **Date**: 2026-06-23 | **Plan**: [plan.md](./plan.md)

The specification has no remaining `NEEDS CLARIFICATION` markers. Research focused on filesystem report persistence, structured CLI JSON output, CSV encoding, readable JSON output, and global-error behavior.

## R1. Report Persistence Boundary

* **Decision**: Persist reports in the CLI adapter after `engine.Run` returns and only when `RunReport.GlobalErrors` is empty. The engine remains the producer of `report.RunReport`; report-output code consumes that struct and writes artifacts.
* **Rationale**: Report file creation is a CLI artifact concern tied to current working directory and stdout shape. Keeping it outside `engine` preserves the existing engine/Lambda seam and avoids coupling execution logic to local filesystem layout.
* **Alternatives considered**: Writing files inside `engine.Run` was rejected because Lambda and tests use the engine without local artifact expectations. Writing detailed report directly from `cmd/runner` without reusable helpers was rejected because CSV/JSON escaping and path generation need focused unit tests.

## R2. Global-Error Runs

* **Decision**: Runs with any global error do not create CSV or detailed JSON report files. CLI stdout returns the structured failure report containing actionable error details.
* **Rationale**: The updated spec makes report artifacts a successful post-run persistence step for scenario-result runs, while global errors are direct command failures. Avoiding partial or empty reports keeps artifact semantics clear.
* **Alternatives considered**: Producing a global-error-only CSV/JSON report was rejected because FR-008 explicitly forbids report production for global-error runs.

## R3. Timestamped Directory and Collision Handling

* **Decision**: Generate one UTC timestamp per CLI run using a filesystem-safe sortable format such as `20060102-150405`. Attempt to create `reports/<timestamp>` with exclusive directory creation. If it already exists, choose a deterministic suffix such as `reports/<timestamp>-001`, then use the actual directory basename for both filenames.
* **Rationale**: A single run identifier keeps file paths easy to correlate and sortable. Exclusive directory creation avoids overwriting and handles same-second runs without relying on global state.
* **Alternatives considered**: Nanosecond timestamps reduce collision risk but make paths less readable. Random suffixes were rejected because deterministic suffixes are easier to test and troubleshoot.

## R4. Detailed JSON Encoding

* **Decision**: Serialize the existing `report.RunReport` to `<run-id>_run.json` using `encoding/json.Encoder` with indentation and `SetEscapeHTML(false)`.
* **Rationale**: `SetEscapeHTML(false)` preserves readable placeholder values such as `<string>` instead of emitting `\u003cstring\u003e`, satisfying FR-018 while still generating valid JSON. Existing report structs and schema remain the source of detailed data.
* **Alternatives considered**: Custom string post-processing was rejected because the standard encoder already supports the required behavior safely. URL-encoding or HTML-escaping all strings was rejected by FR-018.

## R5. CSV Summary Encoding

* **Decision**: Generate CSV with `encoding/csv.Writer`, a fixed header row, and one data row per scenario result. Use only summary fields named by FR-007.
* **Rationale**: The standard CSV writer correctly quotes commas, quotes, and line breaks, satisfying FR-009 without custom escaping. A fixed header makes the report easy for spreadsheets and automation.
* **Alternatives considered**: Manual string concatenation was rejected as unsafe for special characters. A wide CSV containing full request/response bodies was rejected because the CSV is meant for quick triage, not full diagnostics.

## R6. Structured CLI Output

* **Decision**: Keep CLI stdout as the structured `RunReport` JSON. For non-dry runs without global errors, add `reportDirectory`, `summaryCsvPath`, and `detailedJsonPath` after persistence succeeds. For dry runs, global-error runs, or report-write failures, omit artifact-path fields and include `dryRun` or `reportError` detail when applicable.
* **Rationale**: Stdout stays parseable and preserves the runner's established diagnostic shape while still giving automation the artifact locations it needs. Existing process exit codes continue to communicate success, scenario failure, or global failure.
* **Alternatives considered**: Printing human text was rejected because the spec requires JSON. Replacing stdout with a compact summary object was rejected because users want the direct CLI output to remain the structured run report.

## R7. Test Strategy

* **Decision**: Add unit tests for path planning, collision handling, CSV rows/escaping, JSON `SetEscapeHTML(false)`, and CLI output structs. Add integration tests that run the CLI in a temporary working directory and verify stdout, exit code, artifact presence/absence, and readable `<string>` output.
* **Rationale**: The constitution requires test-driven coverage for validators and output behavior. Temporary directories avoid polluting the repository and make filesystem assertions deterministic.
* **Alternatives considered**: Snapshot-only integration tests were rejected because unit tests need to isolate escaping and path edge cases.

## Resolved Unknowns Summary

| Topic | Decision |
| --- | --- |
| Report writer boundary | CLI adapter plus `internal/report` helpers, not engine internals |
| Global-error behavior | No reports; structured CLI error output only |
| Timestamp | One UTC filesystem-safe run ID per CLI run |
| Collision handling | Exclusive directory creation with deterministic suffix |
| Detailed JSON escaping | `encoding/json` with `SetEscapeHTML(false)` |
| CSV escaping | `encoding/csv.Writer` |
| CLI stdout | Structured JSON report; artifact paths only when files were created |
| Tests | Unit writer tests plus CLI integration tests |
