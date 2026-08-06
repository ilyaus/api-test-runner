# SDD QA — Spec-Driven Integration Testing

A speckit ("specify") extension that validates a service or tool **against its
contract** — without reading or repairing the application under test. It generates
test scenarios from the spec, emits a self-contained runner, executes it, classifies
failures, and (optionally) repairs only test-harness defects.

Two flows are supported, selected with `TEST_TARGET`:

- **API mode** (`TEST_TARGET=api`, default) — tests a REST service against its
  OpenAPI contract using a generated `bash + curl + jq` runner.
- **CLI mode** (`TEST_TARGET=cli`) — tests a command-line application against its CLI
  contract (`contracts/cli.md`) using a generated `bash` runner that checks exit
  codes, stdout, stderr, and output files. Supports **user journeys** (multi-command
  workflows with state flowing between steps). CLIs have **no auth concept**.

## Commands

The orchestrator runs the whole flow in one invocation; the sub-agents can also be
called individually.

| Command | Purpose |
|---|---|
| `speckit.sdd-qa.run` | End-to-end orchestrator (mode-aware via `TEST_TARGET`) |
| `speckit.sdd-qa.generate-api-tests` / `…generate-cli-tests` | Generate scenarios from the contract |
| `speckit.sdd-qa.analyze-spec` / `…analyze-cli-spec` | spec ↔ contract mismatch analysis, FR→scenario matrix |
| `speckit.sdd-qa.run-api-tests` / `…run-cli-tests` | Generate + run the test runner, write reports |
| `speckit.sdd-qa.analyze-test-results` / `…analyze-cli-test-results` | Classify failures, write one-page summaries |
| `speckit.sdd-qa.refine-api-tests` / `…refine-cli-tests` | Repair only harness defects and re-run; leave genuine drift intact |

## Quickstart

```text
# API — minimal (lifecycle discovered from repo docs, local default base URL)
/speckit.sdd-qa.run START_COMMAND=./scripts/start.sh STOP_COMMAND=./scripts/stop.sh

# CLI — minimal (no service needed)
/speckit.sdd-qa.run TEST_TARGET=cli CLI_BIN=mo-data-stats
```

---

## API mode parameters

Pass as natural language or `KEY=value`. Lifecycle commands are auto-discovered from
repo docs (README/QUICKSTART/Makefile/etc.) when not supplied.

**Required** (unless discoverable from repo documentation):

| Parameter | Description |
|---|---|
| `START_COMMAND=<command>` | Start the service/test environment under test |
| `STOP_COMMAND=<command>` | Stop the service/test environment |

**Optional:**

| Parameter | Default | Description |
|---|---|---|
| `TEST_TARGET=api\|cli` | `api` | Selects the flow |
| `HEALTHCHECK_COMMAND=<command>` | — | Readiness check run after startup |
| `SERVICE_BASE_URL=<url>` | runner's local default | Base URL for the generated runner |
| `OPENAPI_SPEC_PATH=<path>` | discovered under `specs/**/contracts/` | OpenAPI/Swagger contract to use |
| `AUTH_CONFIG_PATH=<path>` | `…/templates/corp-entitlements.json` | Entitlements/auth fixture |
| `ENTITLEMENTS_USER_1/USER_2/ADMIN/INVALID=<value>` | from fixture | Per-role entitlement overrides |
| `TEST_TEMPLATE=<path>` | `…/templates/api-scenario-template.md` | Scenario markdown template |
| `REFINE_TESTS=true\|false` | `false` | Repair harness defects and re-run after analysis |

### API examples

```text
# Explicit lifecycle + base URL override
/speckit.sdd-qa.run \
  START_COMMAND=./scripts/start-notes-service-background.sh \
  STOP_COMMAND=./scripts/stop-notes-service-background.sh \
  SERVICE_BASE_URL=http://localhost:8080 \
  OPENAPI_SPEC_PATH=specs/001-notes-access-service/contracts/openapi.yaml

# With per-role entitlements and harness refinement
/speckit.sdd-qa.run \
  START_COMMAND=./utility/start-full.sh STOP_COMMAND=./utility/stop-full.sh \
  ENTITLEMENTS_USER_1=<token> ENTITLEMENTS_ADMIN=<token> \
  REFINE_TESTS=true
```

---

## CLI mode parameters

Set `TEST_TARGET=cli`. There is **no auth/entitlement handling** — a credential or
config flag (e.g. `--config`, `--auth-config`) is just an ordinary scenario argument.
A backing service is **optional** and only started if you supply lifecycle commands
or the contract clearly requires one.

**Required:** none strictly — but supply at least `CLI_BIN` (otherwise the runner
falls back to a repo-relative default) and ensure a CLI contract exists.

| Parameter | Default | Description |
|---|---|---|
| `TEST_TARGET=cli` | — | **Must be set** to select CLI mode |
| `CLI_BIN=<path-or-name>` | runner's repo-relative default | Executable under test (analog of `SERVICE_BASE_URL`) |
| `CLI_CONTRACT=<path>` | `specs/{FEATURE}/contracts/cli.md` | CLI contract (analog of `OPENAPI_SPEC_PATH`) |
| `JOURNEYS_PATH=<path>` | auto-discovered | User-journey/scenario docs (file or dir) for end-to-end workflow tests |
| `TEST_TEMPLATE=<path>` | `…/templates/cli-scenario-template.md` | CLI scenario template |
| `REFINE_TESTS=true\|false` | `false` | Repair harness defects and re-run after analysis |
| `START_COMMAND` / `STOP_COMMAND` / `HEALTHCHECK_COMMAND` | — | Only if the CLI needs a backing service |

Journeys are auto-discovered when `JOURNEYS_PATH` is omitted, searched in order:
`specs/{FEATURE}/journeys/`, `specs/{FEATURE}/scenarios/`, `quickstart.md`, then the
**User Story / Acceptance Scenarios** sections of `spec.md`.

### CLI examples

```text
# Minimal — per-command coverage + auto-discovered journeys, no service
/speckit.sdd-qa.run TEST_TARGET=cli CLI_BIN=mo-data-stats

# Explicit contract + journey docs + refinement
/speckit.sdd-qa.run TEST_TARGET=cli \
  CLI_BIN=./tools/mlad_mo_stats/.venv/bin/mo-data-stats \
  CLI_CONTRACT=specs/001-s3-jsonl-reports/contracts/cli.md \
  JOURNEYS_PATH=specs/001-s3-jsonl-reports/journeys/ \
  REFINE_TESTS=true

# CLI that talks to a local backing service
/speckit.sdd-qa.run TEST_TARGET=cli CLI_BIN=my-cli \
  START_COMMAND=./scripts/start-localstack.sh \
  STOP_COMMAND=./scripts/stop-localstack.sh
```

---

## Outputs

Every run writes to a single timestamped per-run directory:

```text
specs/{FEATURE}/sdd-qa/{YYYYMMDD-HHmmss}/
  generated-scenarios/
    api/tests/                 # API: per-endpoint scenarios   (api mode)
    cli/tests/                 # CLI: per-command scenarios     (cli mode)
    cli/journeys/              # CLI: multi-step journeys       (cli mode)
  design/                      # mismatches, FR→scenario matrix, issues summary
  run-*-scenarios-*.sh         # generated runner script
  reports/{api|cli}/
    <scenario>-report.md       # per-scenario evidence (request/invocation, result)
    summary-report.md          # aggregate pass/fail/skip
    summary-report.csv         # machine-readable
    analysis/                  # failure categories, endpoint/command health
    refinement/                # refinement report (when REFINE_TESTS=true)
```

Sub-agents hand off via machine-readable completion blocks
(`RUN_DIR=`, `SCRIPT_PATH=`, `REPORT_DIR=`, …) so steps chain automatically.

## Principles

- **Non-destructive** — runs locally/in temp dirs; never targets production data.
- **Evidence-based** — every pass/fail cites concrete captured output.
- **Don't repair the application** — only generated-runner/harness defects are fixed;
  genuine spec-vs-service (API) or contract-vs-CLI drift is reported, never masked.
- **Secret-safe** — auth tokens and credential values are never printed to reports or
  logs.
