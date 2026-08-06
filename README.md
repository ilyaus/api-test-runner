# API Test Runner

A pure-Go runner that executes REST API test scenarios written in Markdown. It
compiles human-readable scenario files into HTTP requests, runs them with bounded
concurrency while honoring cross-scenario preconditions, semantically asserts the
responses, and emits a structured JSON run report to stdout. Successful non-dry
CLI runs also persist durable JSON and CSV report artifacts on disk. The same
engine ships as a CLI and as an AWS Lambda handler.

## Features

- **Markdown scenarios** — author tests in a strict, reviewable template (one file
  per endpoint). See [`docs/templates/api-scenario-template.md`](docs/templates/api-scenario-template.md)
  and samples in [`docs/samples/`](docs/samples/).
- **Semantic assertions** — match status, headers, and JSON bodies with semantic
  tokens such as `<uuid>`, `<present_string>`, and exact values.
- **Auth injection** — `<NAME>` placeholders in headers resolve verbatim from a
  runtime auth config (tokens, entitlement values), supplied as a file or
  environment variables — never committed to scenario files.
- **Runtime preconditions** — a `create` scenario can produce a value (e.g. a new
  resource id) that dependent `get`/`update`/`delete` scenarios consume via
  `{VARIABLE}` tokens. The runner builds a producer→consumer DAG, validates
  resolvability, detects cycles, and orders execution accordingly.
- **Bounded concurrency** — independent scenarios run in parallel up to a
  configurable limit; dependent scenarios are strictly ordered. Shared runtime
  state is thread-safe.
- **Strict validation** — malformed files abort the run with a precise,
  author-actionable diagnostic (file + section + rule).
- **Report artifacts** — CLI runs without global errors create a detailed JSON
  report plus a CSV summary under `reports/<run-id>/`.
- **Pure Go, zero CGO** — one static binary; deploys to Lambda on a custom
  runtime.

## Build

```bash
make build      # builds bin/api-test-runner (CLI) and bin/bootstrap (Lambda)
make test       # runs the unit + integration test suites
make vet fmt    # static analysis and formatting
```

Both binaries are built with `CGO_ENABLED=0`.

## CLI usage

```text
api-test-runner \
  --scenarios <path>        # required: file or directory (recursively discovered)
  --base-url <url>          # required: target REST API base URL (authoritative)
  --auth-config <path>      # required: path to auth config JSON
  [--dry-run]               # optional: validate parsing/planning only; send no HTTP requests
  [--max-parallelism <n>]   # optional: concurrency bound (default 8, min 1)
  [--timeout <duration>]    # optional: per-request timeout (default 30s, Go duration syntax)
```

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `--scenarios` | yes | — | Scenario file or directory (recursively discovered). |
| `--base-url` | yes | — | Authoritative target base URL. All requests go here regardless of any `Base URL` written inside a scenario file. |
| `--auth-config` | yes | — | Path to the auth-config JSON (see [`contracts/auth-config.schema.json`](specs/001-api-test-runner/contracts/auth-config.schema.json)). |
| `--dry-run` | no | `false` | Parse and validate execution readiness only; send no HTTP requests. |
| `--max-parallelism` | no | `8` | Upper bound on concurrent independent scenarios. |
| `--timeout` | no | `30s` | Per-request HTTP timeout (Go duration syntax). |

CLI stdout is always a single structured JSON run report. For non-dry runs
without global errors, the runner also writes a detailed JSON report and CSV
summary under `reports/<run-id>/`; the stdout JSON includes
`reportDirectory`, `summaryCsvPath`, and `detailedJsonPath`. Global-error runs,
dry runs, and report-write failures create no report files. Diagnostics go to
**stderr**.

When `--dry-run` is set, the runner still parses scenarios, validates auth and
request placeholders, and verifies precondition planning, but it stops before
sending any HTTP requests. Successful dry runs set `"dryRun": true` in the
structured stdout report and produce no artifact files.

### Examples

```bash
# Single file
api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json

# Validation only
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --dry-run

# Recursive folder, higher parallelism, capture the structured CLI report
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --max-parallelism 16 > cli-output.json
echo "exit=$?"
```

Successful, scenario-failed, and skipped-scenario runs that have no global errors
and are not dry runs produce:

```text
reports/<run-id>/<run-id>_summary.csv
reports/<run-id>/<run-id>_run.json
```

The stdout JSON report includes `outcome`, aggregate `summary`, scenario
`results`, any `globalErrors`, and, when reports are created, the
`reportDirectory`, `summaryCsvPath`, and `detailedJsonPath` fields.

### Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Run completed and `outcome == "success"` (every executed scenario passed). |
| `1` | Run completed but `outcome == "failure"` (≥1 scenario failed). |
| `2` | Run aborted with global errors or failed while persisting report artifacts. |

### Auth config

A flat JSON map of placeholder name → literal value. A scenario header value
`<NAME>` resolves to the value of key `NAME`, is verified present (else the run
fails before any request), substituted verbatim, and included in the report.

```json
{
  "valid_oauth2_token": "eyJhbGciOi...",
  "ENTITLEMENTS_USER_1": "notes:read notes:write",
  "ENTITLEMENTS_INVALID": "notes:read"
}
```

Values may also be supplied via environment variables of the same `NAME`.

## Lambda usage

The Lambda entry point (`cmd/lambda`) decodes an invocation event into the same
`RunInput` and returns the `RunReport` as the function result. Report artifact
creation is a CLI concern; Lambda continues to return the detailed report.

Handler signature:

```text
func Handle(ctx context.Context, req RunRequest) (RunReport, error)
```

Request event:

```json
{
  "scenariosInline": [
    { "path": "POST-notes.md", "content": "# POST /notes - Test Scenarios\n..." }
  ],
  "baseUrl": "https://api.example.com",
  "authConfig": { "valid_oauth2_token": "eyJhbGciOi..." },
  "maxParallelism": 8,
  "timeoutSeconds": 30
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `scenariosInline` | one of `scenariosInline` / `scenarios` | Inline `{path, content}` files; avoids filesystem access in Lambda. |
| `scenarios` | one of `scenariosInline` / `scenarios` | Path/URI form when files are mounted/available. |
| `baseUrl` | yes | Authoritative target. |
| `authConfig` | yes | Inline JSON object (auth-config schema). |
| `maxParallelism` | no | Default 8. |
| `timeoutSeconds` | no | Default 30. |

The invocation itself succeeds for both `success` and `failure` outcomes; callers
inspect the report's `outcome` field. A returned Go `error` is reserved for
unexpected internal faults only.

Deploy `bin/bootstrap` on a `provided.al2`/`al2023` custom runtime.

## Experimental web UI (spike)

`cmd/webui` serves a small embedded single-page form plus `POST /api/run`, a thin
adapter over `engine.Run`. It is an **exploratory spike**, not a production feature:
no auth, local-filesystem access, localhost only.

```sh
make build && ./bin/webui --addr :8080
```

See [`docs/webui.md`](docs/webui.md).

## Project layout

```text
cmd/runner      CLI entry point (thin adapter over engine.Run)
cmd/lambda      AWS Lambda entry point
cmd/webui       Experimental web UI (spike; thin adapter over engine.Run)
internal/parser     Markdown → model compilation + strict validation
internal/model      Core domain types (no net/http)
internal/planner    Producer→consumer DAG, cycle detection, topological levels
internal/engine     Orchestration: load, plan, execute (bounded concurrency), report
internal/httpexec   Decoupled HTTP transport layer
internal/assert     Semantic response matcher
internal/interpolate  <NAME> auth and {VARIABLE} runtime token substitution
internal/auth       Auth config loading
internal/state      Thread-safe runtime value store
internal/report     JSON report types + outcome computation
```

See [`specs/001-api-test-runner/`](specs/001-api-test-runner/) for the full
specification, plan, data model, and contracts.
