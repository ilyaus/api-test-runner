# Contract: CLI Invocation

**Feature**: API Test Runner | **Entry point**: `cmd/runner` | **Plan**: [../plan.md](../plan.md)

The CLI is a thin adapter over `engine.Run(ctx, RunInput)`. It parses flags, builds `RunInput`, runs the engine, writes the JSON report to stdout, and sets the process exit code.

## Synopsis

```text
api-test-runner \
  --scenarios <path>        # required: file or directory (recursively discovered)
  --base-url <url>          # required: target REST API base URL (authoritative)
  --auth-config <path>      # required: path to auth config JSON (see auth-config.schema.json)
  [--max-parallelism <n>]   # optional: bound for concurrent independent scenarios (default 8, min 1)
  [--timeout <duration>]    # optional: per-request timeout (default 30s, Go duration syntax)
```

## Flags

| Flag | Required | Type | Default | Maps to | Requirement |
|---|---|---|---|---|---|
| `--scenarios` | yes | string (path) | — | `RunInput.ScenariosPath` | FR-001, FR-002 |
| `--base-url` | yes | string (URL) | — | `RunInput.BaseURL` | FR-003 |
| `--auth-config` | yes | string (path) | — | `RunInput.Auth` | FR-004 |
| `--max-parallelism` | no | int | 8 | `RunInput.MaxParallelism` | FR-018a |
| `--timeout` | no | duration | 30s | http client timeout | network edge case |

## Behavior

- All requests are sent to `--base-url`, regardless of any `Base URL` written inside scenario files (FR-003; base-URL-mismatch edge case).
- On any missing/invalid required input, the CLI prints a single JSON object with `globalErrors` of kind `input` and exits non-zero **before** executing scenarios (FR-005).
- The full run report (see `report.schema.json`) is written to **stdout** as a single JSON document.
- Diagnostic/progress logging (if any) is written to **stderr** so stdout remains a clean JSON document.

## Exit Codes (FR-023, SC-009)

| Code | Meaning |
|---|---|
| `0` | Run completed and `outcome == "success"` (every executed scenario passed). |
| `1` | Run completed but `outcome == "failure"` (≥1 scenario failed). |
| `2` | Run aborted before/with global errors (invalid input, parse error, unresolved/circular precondition). |

## Examples

```bash
# Single file
api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json

# Recursive folder, higher parallelism, capture JSON
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --max-parallelism 16 > report.json
echo "exit=$?"
```
