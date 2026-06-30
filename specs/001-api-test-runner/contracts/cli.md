# Contract: CLI Invocation

**Feature**: API Test Runner | **Entry point**: `cmd/runner` | **Plan**: [../plan.md](../plan.md)

The CLI is a thin adapter over `engine.Run(ctx, RunInput)`. It parses flags, builds `RunInput`, runs the engine, conditionally writes report artifacts, writes the single structured JSON run report to stdout, and sets the process exit code.

## Synopsis

```text
api-test-runner \
  --scenarios <path>        # required: file or directory (recursively discovered)
  --base-url <url>          # required: target REST API base URL (authoritative)
  --auth-config <path>      # required: path to auth config JSON (see auth-config.schema.json)
  [--dry-run]               # optional: validate parsing/planning only; send no HTTP requests
  [--max-parallelism <n>]   # optional: bound for concurrent independent scenarios (default 8, min 1)
  [--timeout <duration>]    # optional: per-request timeout (default 30s, Go duration syntax)
```

## Flags

| Flag | Required | Type | Default | Maps to | Requirement |
| --- | --- | --- | --- | --- | --- |
| `--scenarios` | yes | string (path) | — | `RunInput.ScenariosPath` | FR-001, FR-002 |
| `--base-url` | yes | string (URL) | — | `RunInput.BaseURL` | FR-003 |
| `--auth-config` | yes | string (path) | — | `RunInput.Auth` | FR-004 |
| `--dry-run` | no | bool | `false` | `RunInput.DryRun` | FR-005a |
| `--max-parallelism` | no | int | 8 | `RunInput.MaxParallelism` | FR-018a |
| `--timeout` | no | duration | 30s | http client timeout | network edge case |

## Behavior

- All requests are sent to `--base-url`, regardless of any `Base URL` written inside scenario files (FR-003; base-URL-mismatch edge case).
- On any missing/invalid required input, the CLI prints a single JSON object with `globalErrors` of kind `input` and exits non-zero **before** executing scenarios (FR-005).
- Standard output is always the single structured run report defined by `report.schema.json`.
- When `--dry-run` is set, the CLI parses scenarios, validates auth placeholders, request placeholders, and precondition planning, then exits before sending any HTTP requests. Successful dry runs report `"dryRun": true` and create no report files.
- For non-dry runs without global errors, the same structured report is written to stdout and persisted to `reports/<run-id>/<run-id>_run.json`; a CSV summary is also written to `reports/<run-id>/<run-id>_summary.csv`. Stdout includes `reportDirectory`, `summaryCsvPath`, and `detailedJsonPath`.
- Runs with global errors or report-write failures create no report files.
- Diagnostic/progress logging (if any) is written to **stderr** so stdout remains a clean JSON document.

## Exit Codes (FR-023, SC-009)

| Code | Meaning |
| --- | --- |
| `0` | Run completed and `outcome == "success"` (every executed scenario passed). |
| `1` | Run completed but `outcome == "failure"` (≥1 scenario failed). |
| `2` | Run aborted before/with global errors, or report artifact persistence failed after execution. |

## Examples

```bash
# Single file
api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json

# Validation-only dry run
api-test-runner --scenarios docs/samples --base-url https://api.example.com \
  --auth-config ./auth.json --dry-run

# Recursive folder, higher parallelism, capture the structured CLI report
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --max-parallelism 16 > cli-output.json
echo "exit=$?"
```
