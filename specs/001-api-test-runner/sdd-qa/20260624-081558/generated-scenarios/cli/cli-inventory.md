# CLI Inventory

This inventory was generated from specification artifacts only. No implementation code or live CLI introspection was used.

## Contract Files Found

| File | Role | Commands / Flags / Shapes |
| --- | --- | --- |
| `specs/001-api-test-runner/contracts/cli.md` | Primary CLI contract | Defines the single command `api-test-runner` with required flags `--scenarios`, `--base-url`, `--auth-config`; optional flags `--max-parallelism`, `--timeout`; exit codes `0`, `1`, `2`; compact stdout JSON; report artifact locations |
| `specs/001-api-test-runner/contracts/auth-config.schema.json` | Auth config input schema | Defines `--auth-config` as a JSON object with at least one string property mapping placeholder names to literal values |
| `specs/001-api-test-runner/contracts/report.schema.json` | Detailed report artifact schema | Defines the required JSON shape for `reports/<run-id>/<run-id>_run.json`, including `outcome`, `baseUrl`, `summary`, `results`, and optional `globalErrors` |
| `specs/002-report-outputs/contracts/cli-output.schema.json` | Compact stdout schema | Defines the stdout JSON shape for success, failed-run, global-error, and report-write-error cases |

## Command Inventory

### `api-test-runner`

**Invocation shape:**

```text
api-test-runner \
  --scenarios <path> \
  --base-url <url> \
  --auth-config <path> \
  [--max-parallelism <n>] \
  [--timeout <duration>]
```

**Flags:**

| Flag | Required | Type | Default | Notes |
| --- | --- | --- | --- | --- |
| `--scenarios` | yes | path string | none | Accepts a single Markdown file or a directory discovered recursively |
| `--base-url` | yes | URL string | none | Authoritative for every request regardless of the documentary Base URL in scenario files |
| `--auth-config` | yes | path string | none | Must point to JSON matching `auth-config.schema.json` |
| `--max-parallelism` | no | integer | `8` | Minimum `1`; bounds concurrent independent scenarios |
| `--timeout` | no | duration string | `30s` | Uses Go duration syntax |

**Documented exit codes:**

| Code | Meaning |
| --- | --- |
| `0` | Run completed and every executed scenario passed |
| `1` | Run completed but one or more scenarios failed |
| `2` | Run aborted with global errors, or report persistence failed |

## Journey Sources Considered

| Source | Status | Notes |
| --- | --- | --- |
| `specs/001-api-test-runner/quickstart.md` | used | Provided the journey material for generated multi-step workflows |
| `specs/001-api-test-runner/spec.md` | used | Confirmed edge cases, user stories, and required exit behaviors |
