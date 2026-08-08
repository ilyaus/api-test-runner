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
  --scenarios <path>                  # required: file or directory (recursively discovered)
  --base-url <url>                    # required: target REST API base URL (authoritative)
  (--auth-config <path> | --token-provider-config <path>)
                                      # required for non-dry runs: choose exactly one
  [--dry-run]                         # optional: validate parsing/planning only; send no HTTP requests
  [--use-entitlements]                # optional: send entitlements in x-cat-entitlements header
  [--use-test-header]                 # optional: send X-Cat-Development: True on every API request
  [--domain <domain>]                 # required when --use-entitlements is used with token provider
  [--use-session-id]                  # optional: request and include x-cat-session-id header; requires --token-provider-config
  [--max-parallelism <n>]             # optional: concurrency bound (default 8, min 1)
  [--timeout <duration>]              # optional: per-request timeout (default 30s, Go duration syntax)
```

| Flag | Required | Default | Description |
| --- | --- | --- | --- |
| `--scenarios` | yes | — | Scenario file or directory (recursively discovered). |
| `--base-url` | yes | — | Authoritative target base URL. All requests go here regardless of any `Base URL` written inside a scenario file. |
| `--auth-config` | one auth source | — | Path to the auth-config JSON. Mutually exclusive with `--token-provider-config`. |
| `--token-provider-config` | one auth source | — | Path to token-provider JSON. Mutually exclusive with `--auth-config`. |
| `--dry-run` | no | `false` | Parse and validate execution readiness only; send no HTTP requests. |
| `--use-entitlements` | no | `false` | Send auth-config values in `x-cat-entitlements`; in token-provider mode, use returned entitlements when available and otherwise retain `Authorization`. |
| `--use-test-header` | no | `false` | Add `X-Cat-Development: True` to every API request. |
| `--domain` | conditional | — | Domain to send to token provider for entitlements context. Required when `--use-entitlements` is used with `--token-provider-config`. |
| `--use-session-id` | no | `false` | Request a session ID from the token provider and include it in the `x-cat-session-id` header. Requires `--token-provider-config`; incompatible with `--auth-config`. |
| `--max-parallelism` | no | `8` | Upper bound on concurrent independent scenarios. |
| `--timeout` | no | `30s` | Per-request HTTP timeout (Go duration syntax). |

CLI stdout is always a single structured JSON run report. For non-dry runs
without global errors, the runner also writes a detailed JSON report and CSV
summary under `reports/<run-id>/`; the stdout JSON includes
`reportDirectory`, `summaryCsvPath`, and `detailedJsonPath`. Global-error runs,
dry runs, and report-write failures create no report files. Diagnostics go to
**stderr**.

### HTTP Headers

The runner automatically injects the following headers into all HTTP requests based on configuration:

| Header | Source | Condition | Example |
| --- | --- | --- | --- |
| `Authorization` | Auth config or token provider | Always (unless `--use-entitlements` suppresses it) | Bearer token or value from `<NAME>` placeholder |
| `x-cat-entitlements` | Token provider or auth config | When `--use-entitlements` is set | `notes:read notes:write` |
| `X-Cat-Development` | CLI flag | When `--use-test-header` is set | `True` |
| `x-cat-session-id` | Token provider response | When `--use-session-id` is set | UUID or session identifier from provider |
| `x-cat-api-key` | Environment variable `X_CAT_API_KEY` | When environment variable is present | API key value |

**Note:** An authorization header can use `"Authorization": "<USERTYPE|readwrite:TD00>"`. Token-provider mode sends `{"userType":"readwrite:TD00"}` to the provider. Auth-config mode looks up the exact `readwrite:TD00` key.

Token-provider mode requires `tokenProviderAuth` in the JSON config.

```json
{
  "tokenProviderUrl": "https://token-provider.example.com/v1/tokens",
  "tokenProviderAuth": {
    "type": "OAuth2.0",
    "authUrl": "https://login.microsoftonline.com/<tenant-id>/oauth2/v2.0/token"
  },
  "defaultAuthTargetId": "test",
  "timeoutMs": 10000
}
```

For local providers that do not require auth:

```json
{
  "tokenProviderUrl": "http://localhost:8090/token",
  "tokenProviderAuth": {
    "type": "None"
  }
}
```

When `type` is `OAuth2.0`, the runner reads Entra credentials from
`AEX_CLIENT_ID` and `AEX_CLIENT_SECRET` and requests scope
`<AEX_CLIENT_ID>/.default`.

When `--dry-run` is set, the runner still parses scenarios, validates auth and
request placeholders, and verifies precondition planning, but it stops before
sending any HTTP requests. Successful dry runs set `"dryRun": true` in the
structured stdout report and produce no artifact files.

### Examples

```bash
# Single file with auth config
api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json

# Token provider with entitlements and session ID
api-test-runner --scenarios ./scenarios \
  --base-url https://api.example.com \
  --token-provider-config ./token-provider.json \
  --use-entitlements --domain notes --use-session-id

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
  "tokenProvider": {
    "tokenProviderUrl": "https://token-provider.example.com/v1/tokens",
    "tokenProviderAuth": {
      "type": "None"
    },
    "timeoutMs": 10000
  },
  "maxParallelism": 8,
  "timeoutSeconds": 30
}
```

| Field | Required | Notes |
| --- | --- | --- |
| `scenariosInline` | one of `scenariosInline` / `scenarios` | Inline `{path, content}` files; avoids filesystem access in Lambda. |
| `scenarios` | one of `scenariosInline` / `scenarios` | Path/URI form when files are mounted/available. |
| `baseUrl` | yes | Authoritative target. |
| `authConfig` | one auth source | Inline JSON object (auth-config schema). |
| `tokenProvider` | one auth source | Provider object containing `tokenProviderUrl`, required `tokenProviderAuth`, optional `defaultAuthTargetId`, and optional `timeoutMs`. |
| `maxParallelism` | no | Default 8. |
| `timeoutSeconds` | no | Default 30. |

The invocation itself succeeds for both `success` and `failure` outcomes; callers
inspect the report's `outcome` field. A returned Go `error` is reserved for
unexpected internal faults only.

Deploy `bin/bootstrap` on a `provided.al2`/`al2023` custom runtime.

## Project layout

```text
cmd/runner      CLI entry point (thin adapter over engine.Run)
cmd/lambda      AWS Lambda entry point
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
