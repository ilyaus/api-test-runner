# Loomwork Integration Design

How the **loomwork** orchestrator application (external repo `ilyaus/loomwork`, not
present in this checkout) drives this repository — `api-test-runner` — for its
"Testing" workflow.

This document is descriptive of `api-test-runner` as it exists today. Every claim
about the engine cites a file in this repo. Statements about loomwork itself are
design proposals, marked **[proposed]**, because that repo was not available while
writing this document (see [Open questions and assumptions](#8-open-questions-and-assumptions)).

No change to the Go engine is required by this design: both integration surfaces
(CLI and Lambda) already exist as thin adapters over `engine.Run`
(`cmd/runner/main.go`, `cmd/lambda/main.go`, `internal/engine/engine.go`).

---

## 1. What api-test-runner is, from loomwork's point of view

`api-test-runner` is a pure-Go engine that executes REST API test scenarios
authored in Markdown, resolves cross-scenario preconditions through a
producer→consumer DAG, semantically asserts responses, and emits a single
structured JSON run report on stdout (`README.md` lines 1–33; `docs/INTENT.md`).

The pipeline is parse → plan → execute → report
(`docs/architecture.md` section 1; `internal/engine/engine.go` `Run`):

1. `validateInputs`, then `gatherFiles` (`internal/engine/engine.go:74-85`,
   `internal/engine/load.go`, `internal/engine/discovery.go`).
2. Auth/`<NAME>` placeholder and `{VARIABLE}` substitution validation — auth
   validation is skipped for dry runs (`internal/engine/engine.go:87-105`).
3. `buildPlan` — precondition DAG, resolvability and cycle checks
   (`internal/engine/engine.go:109`, `internal/planner`).
4. Execution with bounded concurrency, or, for `DryRun`, one synthetic `passed`
   result per planned scenario and no HTTP traffic
   (`internal/engine/engine.go:115-127`, `dryRunResults` at
   `internal/engine/engine.go:135-148`).
5. `rep.Finalize()` recomputes the summary counts and the outcome
   (`internal/report/report.go:110-128`).

There are exactly two entry points loomwork can use, and they share the same
`engine.RunInput` seam:

| Surface | Entry point | Report artifacts on disk? |
| --- | --- | --- |
| CLI subprocess | `cmd/runner/main.go` | Yes, for non-dry runs without global errors (`cmd/runner/main.go:116-137`) |
| Lambda / service | `cmd/lambda/main.go` (`Handle`) | No — artifact writing is a CLI concern (`README.md:189-193`) |

---

## 2. Invoking api-test-runner as a CLI subprocess

**[proposed]** loomwork's Testing workflow shells out to the built binary
`bin/api-test-runner` (produced by `make build`, `README.md:34-42`), captures
stdout as JSON, captures stderr as diagnostics, and branches on the process exit
code.

### 2.1 Flags

Exactly as documented in `README.md:44-73`:

| Flag | Required | Default | Meaning |
| --- | --- | --- | --- |
| `--scenarios <path>` | yes | — | Scenario file or directory; directories are discovered recursively. |
| `--base-url <url>` | yes | — | Authoritative target base URL. It overrides any `Base URL` written inside a scenario file (`README.md:64`). |
| `--auth-config <path>` | one auth source | — | Path to the auth-config JSON. Mutually exclusive with `--token-provider-config`. |
| `--token-provider-config <path>` | one auth source | — | Path to token-provider JSON. Mutually exclusive with `--auth-config`. |
| `--dry-run` | no | `false` | Parse, validate auth/request placeholders, and verify precondition planning only; send no HTTP requests (`README.md:125-128`). |
| `--max-parallelism <n>` | no | `8` | Upper bound on concurrent independent scenarios (min 1). |
| `--timeout <duration>` | no | `30s` | Per-request HTTP timeout, Go duration syntax. |

One of `--auth-config` / `--token-provider-config` is required for non-dry runs
(`README.md:50-51`).

Additional flags loomwork may expose but which are outside the minimum contract,
also from `README.md:53-71`: `--use-entitlements`, `--use-test-header`,
`--domain <domain>` (required when `--use-entitlements` is combined with
`--token-provider-config`), and `--use-session-id` (requires
`--token-provider-config`).

Note the normalization the engine applies regardless of what loomwork passes:
`MaxParallelism` is clamped to `[1, 1000]` and a non-positive timeout becomes
`30s` (`internal/engine/engine.go:48-64`).

### 2.2 Streams and exit codes

- stdout is always a single structured JSON run report; diagnostics go to stderr
  (`README.md:75-80`). loomwork must parse stdout only.
- Exit codes (`README.md:165-171`, implemented in `cmd/runner/main.go:112-144`):

| Code | Meaning | Suggested loomwork treatment **[proposed]** |
| --- | --- | --- |
| `0` | Run completed, `outcome == "success"` | Green run; render report. |
| `1` | Run completed, `outcome == "failure"` (≥1 scenario failed) | Red run, but still a *valid* report — render failures, feed into analysis. |
| `2` | Aborted with global errors, or failed while persisting artifacts | Authoring/config error or infrastructure error — surface `globalErrors` / `reportError`; no artifacts exist. |

Exit code `1` must **not** be treated as a workflow crash; it is normal input for
the analysis stage (the same rule the QA orchestrator applies at
`.specify/extensions/sdd-qa/commands/run.md:454-456`).

### 2.3 Example invocations

From `README.md:130-151`:

```bash
# Single file with auth config
api-test-runner --scenarios docs/samples/POST-notes.md \
  --base-url https://api.example.com --auth-config ./auth.json

# Validation only (no HTTP)
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --dry-run

# Recursive folder, higher parallelism, capture the structured report
api-test-runner --scenarios ./scenarios --base-url https://api.example.com \
  --auth-config ./auth.json --max-parallelism 16 > cli-output.json
```

### 2.4 Working directory and artifacts

Report artifacts are written relative to the process working directory, under the
constant root `reports` and a directory named for the run id
(`report.ReportRoot = "reports"` at `internal/report/output.go:16-23`;
`NewReportArtifacts` at `internal/report/output.go:61-69`):

```text
reports/<run-id>/<run-id>_summary.csv
reports/<run-id>/<run-id>_run.json
```

The run id is the UTC timestamp `20060102-150405`
(`runIDTimeLayout`, `internal/report/output.go:18`, `FormatRunID` at
`internal/report/output.go:57-59`), with a `-NNN` suffix appended on collision,
retried up to 1000 times (`internal/report/output.go:81-101`).
**[proposed]** loomwork should therefore give each run its own working directory
(or its own `reports` root by `cd`-ing into a per-run workspace) so concurrent
runs cannot contend, and should read the artifact paths back out of the stdout
JSON rather than recomputing them.

Artifact writes are all-or-nothing: if either the JSON or CSV write fails, both
files and the directory are removed (`cleanupArtifacts`,
`internal/report/output.go:103-118`, `243-256`) and the report is rewritten via
`WithReportError`, which forces `outcome: "failure"`, clears the three path
fields, and sets `reportError` (`internal/report/output.go:128-135`).

### 2.5 Auth configuration files

- **Auth config** is a flat JSON map of placeholder name → literal value; a
  scenario header value `<NAME>` resolves to key `NAME`, is verified present
  before any request is sent, and is substituted verbatim
  (`README.md:173-187`). Values may alternatively come from environment
  variables of the same name (`README.md:187`).
- **Token-provider config** requires `tokenProviderAuth`, and accepts
  `tokenProviderUrl`, optional `defaultAuthTargetId` and `timeoutMs`
  (`README.md:96-119`; decoded at `cmd/lambda/main.go` `RunRequest.TokenProvider`;
  see also `docs/token-provider.md`). With `"type": "OAuth2.0"` the runner reads
  `AEX_CLIENT_ID` / `AEX_CLIENT_SECRET` from the environment and requests scope
  `<AEX_CLIENT_ID>/.default` (`README.md:121-123`).
- Headers the runner injects automatically (`Authorization`,
  `x-cat-entitlements`, `X-Cat-Development`, `x-cat-session-id`, and
  `x-cat-api-key` from env var `X_CAT_API_KEY`) are tabulated at
  `README.md:82-94`.

**[proposed]** loomwork writes these config files into the per-run workspace with
restrictive permissions and deletes them after the run. It must never echo them:
the report echoes request headers in full and does **not** redact them (see
§3.4).

---

## 3. Invoking api-test-runner as a Lambda / service

### 3.1 Contract

`Handle(ctx context.Context, req RunRequest) (RunReport, error)`
(`README.md:195-199`; `cmd/lambda/main.go`). The handler decodes the event into
the same `engine.RunInput` and returns the report as the function result;
artifact creation does not happen (`README.md:189-193`).

Request fields (`README.md:201-230`, mirrored by the `RunRequest` struct in
`cmd/lambda/main.go`):

| Field | Required | Notes |
| --- | --- | --- |
| `scenariosInline` | one of `scenariosInline` / `scenarios` | Array of `{path, content}`; avoids filesystem access in Lambda (`InlineFile` in `cmd/lambda/main.go`, mapped to `engine.FileInput` — `internal/engine/engine.go:19-25`). |
| `scenarios` | one of `scenariosInline` / `scenarios` | Path/URI form when files are mounted or available. |
| `baseUrl` | yes | Authoritative target. |
| `authConfig` | one auth source | Inline JSON object using the auth-config schema (`map[string]string`). |
| `tokenProvider` | one auth source | Object with `tokenProviderUrl`, required `tokenProviderAuth` (`type`, optional `authUrl`), optional `defaultAuthTargetId`, optional `timeoutMs`. |
| `maxParallelism` | no | Default 8. |
| `timeoutSeconds` | no | Default 30 (`cmd/lambda/main.go` sets `in.Timeout` only when `> 0`; the engine then defaults it — `internal/engine/engine.go:57-59`). |

Example event: `README.md:203-220`.

### 3.2 Error semantics

The invocation succeeds for both `success` and `failure` outcomes; callers
inspect `outcome`. A returned Go `error` is reserved for unexpected internal
faults (`README.md:232-234`, matching the contract comment on `engine.Run` at
`internal/engine/engine.go:66-69`).

**[proposed]** loomwork maps a returned Lambda function error to the same
UI/state as CLI exit code `2` with an infrastructure label, and maps
`outcome == "failure"` to a normal red run.

### 3.3 Differences loomwork's UI must account for

- No `reportDirectory` / `summaryCsvPath` / `detailedJsonPath` in Lambda mode —
  those are populated only by the CLI's `emitAt` after `WriteArtifacts`
  (`cmd/runner/main.go:129-137`). loomwork must persist the returned report
  itself if it wants durable evidence.
- `--dry-run`, `--use-entitlements`, `--use-test-header`, `--use-session-id` and
  `--domain` have no counterpart in `RunRequest` as currently defined
  (`cmd/lambda/main.go`), even though `engine.RunInput` has the corresponding
  fields (`internal/engine/engine.go:27-46`). Dry-run/entitlement-style runs are
  therefore CLI-only today.

### 3.4 Deployment note

Deploy `bin/bootstrap` on a `provided.al2` / `al2023` custom runtime; both
binaries build with `CGO_ENABLED=0` (`README.md:236`, `README.md:42`).

---

## 4. The JSON run report loomwork's testing workbench must parse

Source of truth: `internal/report/report.go` (the JSON tags mirror
`contracts/report.schema.json`, per the package comment at
`internal/report/report.go:1-3`); summarized in `README.md:161-163`.

### 4.1 Top level — `RunReport` (`internal/report/report.go:35-46`)

| JSON field | Go type | Omitted when | Meaning |
| --- | --- | --- | --- |
| `outcome` | `string` | never | `"success"` or `"failure"` (`internal/report/report.go:7-10`). |
| `dryRun` | `bool` | `false` | `true` for successful dry runs (`README.md:127-128`). |
| `baseUrl` | `string` | empty | Echo of the resolved base URL (set at `internal/engine/engine.go:72`). |
| `summary` | `RunSummary` | never | Aggregate counts. |
| `results` | `[]ScenarioResult` | never (emitted as `[]` when nil — `internal/report/report.go:112-114`) | Per-scenario outcomes. |
| `globalErrors` | `[]GlobalError` | empty | Run-aborting errors. |
| `reportDirectory` | `string` | empty | `reports/<run-id>` (CLI, non-dry, no global errors). |
| `summaryCsvPath` | `string` | empty | `reports/<run-id>/<run-id>_summary.csv`. |
| `detailedJsonPath` | `string` | empty | `reports/<run-id>/<run-id>_run.json`. |
| `reportError` | `ReportWriteError` | nil | Artifact-persistence failure. |

`outcome` is derived, not independent: it is `"failure"` if there is any global
error **or** `summary.failed > 0`, else `"success"`
(`ComputeOutcome`, `internal/report/report.go:103-108`).

### 4.2 `summary` — `RunSummary` (`internal/report/report.go:49-54`)

`total`, `passed`, `failed`, `skipped`, all `int`, all always present. They are
recomputed from `results` by `Finalize` (`internal/report/report.go:111-127`), so
`total == len(results)` and loomwork should treat them as authoritative rather
than counting `results` itself.

### 4.3 `results[]` — `ScenarioResult` (`internal/report/report.go:57-69`)

| JSON field | Type | Notes |
| --- | --- | --- |
| `file` | `string` | Scenario file path. |
| `scenario` | `int` | Scenario number within the file. |
| `title` | `string` | Optional. |
| `status` | `string` | `"passed"`, `"failed"`, or `"skipped"` (`internal/report/report.go:13-17`). |
| `skipReason` | `string` | Present for skipped scenarios. |
| `request` | `RequestEcho` | `method`, `url`, `headers` (`map[string]string`), `body` (arbitrary JSON) — `internal/report/report.go:72-77`. |
| `expected` | `ResponseEcho` | `statusCode`, `headers`, `body` — `internal/report/report.go:80-84`. |
| `actual` | `ResponseEcho` | Same shape as `expected`. |
| `diffs` | `[]AssertionDiff` | Assertion mismatches. |
| `transportError` | `string` | HTTP/transport-level failure text. |
| `tokenError` | `string` | Token-acquisition failure text. |

`AssertionDiff` (`internal/report/report.go:87-92`): `kind` (one of `"status"`,
`"header"`, `"body"` — `internal/report/report.go:28-32`), optional `path`,
`expected`, `actual` — the last two are **strings**, not structured values.

**[proposed]** the workbench renders one row per `results[]` entry, expands to a
request/expected/actual/diffs detail pane, and groups diffs by `kind`.

Two cautions for the UI:

- `request.headers` echoes header values **in full and unredacted** in v1
  (comment at `internal/report/report.go:71`). loomwork must redact
  `Authorization`, `x-cat-entitlements`, `x-cat-session-id` and `x-cat-api-key`
  before display, storage, or log shipping.
- Dry-run results carry only `file`, `scenario`, `title` and
  `status: "passed"`; no request/response detail exists
  (`internal/engine/engine.go:135-148`). The workbench must not present a dry run
  as evidence of API behavior.

### 4.4 `globalErrors[]` — `GlobalError` (`internal/report/report.go:95-99`)

`kind` (one of `"input"`, `"parse"`, `"precondition"`, `"cycle"` —
`internal/report/report.go:20-25`), optional `file`, and `detail`. When present,
`results` is typically empty and no artifacts were written
(`internal/engine/engine.go:74-114`; `cmd/runner/main.go:117-120`).

**[proposed]** these are authoring/config problems, so loomwork should route them
to a "fix your scenarios / config" panel keyed by `kind`, not to the failure
triage panel.

### 4.5 `reportError` — `ReportWriteError` (`internal/report/output.go:44-55`)

`operation` (`"create_directory"`, `"write_csv"`, `"write_json"` —
`internal/report/output.go:20-22`), `path`, `detail`. Its presence implies
`outcome: "failure"`, empty artifact paths, and CLI exit code `2`
(`internal/report/output.go:128-135`; `cmd/runner/main.go:129-134`).

### 4.6 Character normalization

Everything written to stdout, to the detailed JSON, and to the CSV is passed
through `PrintableASCIIReport` / `printableASCII`
(`internal/report/output.go:189-213`, `258-280`; `cmd/runner/main.go:118,122,132,137`):
tabs/newlines become spaces, several Unicode punctuation characters are folded to
ASCII, and any other non-`0x20..0x7e` rune becomes `?`. loomwork must not expect
to recover original Unicode payloads from the report, and should treat the report
as the lossy evidence view of the run.

### 4.7 CSV summary columns

`CSVSummaryHeader` (`internal/report/output.go:25-35`), one row per scenario via
`CSVSummaryRecord` (`internal/report/output.go:166-187`):

```text
file,scenario,title,status,expectedStatusCode,actualStatusCode,diffCount,transportError,skipReason
```

`expectedStatusCode` / `actualStatusCode` are blank when the echo is absent or
its status code is `0`; `diffCount` is `len(diffs)`.

**[proposed]** the workbench should parse the stdout/`detailedJsonPath` JSON as
its primary source and offer the CSV purely as a download, since the CSV is a
lossy projection.

---

## 5. Driving the generate → run → analyze → refine loop

The spec-driven QA toolchain lives under `.specify/extensions/sdd-qa/`. Its
commands are declared in `.specify/extensions/sdd-qa/extension.yml` (lines 16–50)
and the end-to-end orchestrator is
`.specify/extensions/sdd-qa/commands/run.md`. That orchestrator is an **agent
prompt**, not an executable: it is a command definition consumed by the speckit
extension mechanism (`extension.yml:17-20`, mapping `speckit.sdd-qa.run` to
`commands/run.md`).

### 5.1 Inputs loomwork passes

`run.md` takes its input as natural language or `key=value` style
(`run.md:41-88`):

| Key | Purpose (`run.md` line) |
| --- | --- |
| `TEST_TARGET=<api\|cli>` | Selects the API or CLI flow; defaults to `api` (43-47). |
| `START_COMMAND` / `STOP_COMMAND` | Start/stop the service or test environment (49-53). |
| `HEALTHCHECK_COMMAND` | Optional readiness check (55-56). |
| `SERVICE_BASE_URL` | Base URL override for the generated runner (58-59). |
| `AUTH_CONFIG_PATH` | Auth/entitlements input; defaults to `.specify/extensions/sdd-qa/templates/corp-entitlements.json` (61-63). |
| `OPENAPI_SPEC_PATH` | Contract/spec used for generation (65-66). |
| `REFINE_TESTS=<true\|false>` | Enables the refinement pass; defaults to `false` (68-73). |
| `TEST_TEMPLATE` | Scenario markdown template override (75-76). |
| `ENTITLEMENTS_USER_1` / `_USER_2` / `_ADMIN` / `_INVALID` | Entitlement overrides (78-88). |

CLI mode adds `CLI_BIN`, `CLI_CONTRACT`, `JOURNEYS_PATH`, and its own
`TEST_TEMPLATE` default `.specify/extensions/sdd-qa/templates/cli-scenario-template.md`
(`run.md:159-170`).

### 5.2 Stages, and the handoff keys loomwork must parse

The API-mode order is fixed (`run.md:122-131`, expanded in the numbered workflow
at `run.md:316-544`). Each stage's contract is a block of repo-relative
`key=value` lines in the subagent's completion response.

| Stage | `run.md` | Required handoff keys |
| --- | --- | --- |
| 1. Preflight (resolve lifecycle + assets) | 318-340 | — (stop and report on any missing file/tool) |
| 2. Start service | 342-353 | — (capture command + output as evidence) |
| 3. Generate scenarios (`generate-api-tests`) | 355-376 | `SCENARIO_ROOT`, `SCENARIO_TESTS_DIR` |
| 4a. Analyze spec (`analyze-spec`, parallel, informational) | 384-396 | — (on failure: `AGENT_ERROR=...`) |
| 4b. Generate runner (`run-api-tests`, parallel, generate-only) | 398-419 | `SCRIPT_PATH` |
| 5. Syntax check `bash -n <SCRIPT_PATH>` | 421-435 | — |
| 6. Execute runner | 437-464 | `REPORT_DIR`, `SUMMARY_REPORT_PATH` |
| 7. Analyze results (`analyze-test-results`) | 466-484 | `ANALYSIS_SUMMARY`, `TOTAL_SCENARIOS`, `PASSED`, `FAILED` |
| 7b. Refine (only when `REFINE_TESTS=true`) | 486-513 | `REFINEMENT_REPORT_PATH`, `FINAL_PASSED`, `FINAL_FAILED`, `FINAL_SKIPPED`, `HARNESS_DEFECTS_FIXED`, `GENUINE_CONTRACT_DRIFT_COUNT` (when present) |
| 8. Teardown | 515-525 | — (always attempted once startup was attempted) |
| 9. Final report | 527-547 | Aggregation of the above + any `AGENT_ERROR=` lines |

The runner stage's own full completion block is specified in
`.specify/extensions/sdd-qa/commands/run-api-tests.md:528-533`:

```text
RUN_DIR={RUN_DIR}
SCRIPT_PATH={RUN_DIR}/<script-name>.sh
REPORT_DIR={RUN_DIR}/reports/api/
SUMMARY_REPORT_PATH={RUN_DIR}/reports/api/summary-report.md
SCENARIO_REPORT_PATHS={RUN_DIR}/reports/api/<scenario-name>-report.md
SCRIPT_EXECUTED=<yes|no>
```

and the analyzer's at
`.specify/extensions/sdd-qa/commands/analyze-test-results.md:283-292`:

```text
ANALYSIS_DIR={REPORT_DIR}/analysis/
ANALYSIS_SUMMARY={REPORT_DIR}/analysis/analysis-summary.md
FAILURE_CATEGORIES={REPORT_DIR}/analysis/failure-categories.md
ENDPOINT_HEALTH={REPORT_DIR}/analysis/endpoint-health.md
CSV_REPORT={REPORT_DIR}/summary-report.csv
TOTAL_SCENARIOS=<n>
PASSED=<n>
FAILED=<n>
```

The generation stage's keys additionally include `RUN_DIR`, `SPEC_INVENTORY`,
`VALIDATION_SUMMARY`, `README`, and `OAS_YAML`
(`.specify/extensions/sdd-qa/commands/run-api-tests.md:34-40`).

CLI mode swaps in `CLI_SCENARIO_TESTS_DIR` and `CLI_JOURNEYS_DIR` alongside
`SCENARIO_ROOT` at the generation step, and adds `SKIPPED` to the analyzer's
required keys (`run.md:190-212`).

**[proposed]** loomwork parses each completion block with a strict
`^([A-Z_]+)=(.*)$` line matcher, keeps the parsed map per stage, and surfaces to
the user, live:

- **Stage strip**: preflight → start → generate → analyze-spec ‖ generate-runner
  → syntax-check → execute → analyze → refine? → teardown.
- **Headline counters** from stage 7: `TOTAL_SCENARIOS`, `PASSED`, `FAILED`
  (plus `SKIPPED` in CLI mode).
- **Artifact links**: `SCENARIO_TESTS_DIR`, `SCRIPT_PATH`, `REPORT_DIR`,
  `SUMMARY_REPORT_PATH`, `ANALYSIS_SUMMARY`, and — when refinement ran —
  `REFINEMENT_REPORT_PATH` with the before/after deltas and
  `GENUINE_CONTRACT_DRIFT_COUNT`.
- **Non-blocking failures**: every `AGENT_ERROR=<agent>: <reason>` line as a
  warning badge rather than a run failure (`run.md:394-396`, `481-484`,
  `511-513`).

### 5.3 Rules loomwork must not violate

These are stated as non-negotiable in `run.md:106-118` and must be encoded in
loomwork's orchestration, not left to the operator:

- **Non-destructive**: never point the workflow at a production base URL or
  production credentials (`run.md:110`).
- **Evidence-based**: every pass/fail must reference a concrete artifact
  (`run.md:112`).
- **Reliable teardown**: once startup has been attempted, always attempt
  `STOP_COMMAND` before the final response (`run.md:114`, `515-518`).
- **Do not repair the application** under test (`run.md:116`); only generated
  runner defects may be fixed (`run.md:118`, `447-453`).
- **Missing required handoff key ⇒ teardown then stop** (`run.md:372-376`,
  `415-419`, `462-464`).
- **Non-zero runner exit is not a workflow error** — continue to analysis
  (`run.md:454-456`).
- **Never print tokens or entitlement JSON**, including in the final report
  (`run.md:443-445`, `546-547`).

### 5.4 Two distinct integration levels

It is worth loomwork modelling these separately:

- **Level 1 — direct engine run.** loomwork owns the scenarios and just executes
  them: §2 (CLI) or §3 (Lambda). Contract is the `RunReport` JSON. Fully
  mechanical.
- **Level 2 — spec-driven loop.** loomwork drives the agent workflow in
  `run.md`, which itself generates scenarios and generates/executes a shell
  runner. Contract is the `key=value` handoff blocks. Requires an agent runtime
  capable of executing the speckit commands (`extension.yml:16-50`).

---

## 6. Multi-repo product plan **[proposed]**

Only `api-test-runner` was available, so this section is a proposal, not a
description.

| Repo | Present here? | Role |
| --- | --- | --- |
| `ilyaus/api-test-runner` | yes | Testing engine + spec-driven QA toolchain. Consumed, never embedded. |
| `ilyaus/loomwork` | no | Orchestrator app; owns the testing workbench UI, workspaces, run history, secret handling. |
| `ilyaus/im-gen` | no | Unknown role — not verifiable (see §8). |
| `ilyaus/cue-note` | no | Unknown role — not verifiable (see §8). |

Proposed boundary for the Testing workflow:

1. loomwork prepares a per-run workspace: scenario files, auth/token-provider
   config, resolved base URL.
2. loomwork executes either the CLI (§2) or the Lambda (§3).
3. loomwork ingests the `RunReport` (§4), redacts headers, persists it with the
   run record, and renders the workbench.
4. Optionally, loomwork drives the spec-driven loop (§5) instead, treating
   api-test-runner's report as the innermost artifact of that loop.

Invariants worth holding to:

- `api-test-runner` stays a pure engine — no loomwork-specific code, no callbacks,
  no push notifications. Both existing entry points are already thin adapters
  over `engine.Run` (`cmd/runner/main.go`, `cmd/lambda/main.go`).
- The `RunReport` JSON schema (`internal/report/report.go`, mirroring
  `contracts/report.schema.json`) is the versioned integration contract; loomwork
  should tolerate unknown fields and absent `omitempty` fields.

---

## 7. Changes to api-test-runner this design would *not* require, and ones it might

Not required (works today): CLI invocation, Lambda invocation, JSON report
parsing, CSV download, spec-driven loop.

Candidate follow-ups, each a real gap observed in the code rather than a
speculation:

1. **Header redaction.** `RequestEcho` deliberately does not redact in v1
   (`internal/report/report.go:71`). Today redaction is loomwork's
   responsibility; an opt-in redaction mode in the engine would make the report
   safe to store as-is.
2. **Configurable report root.** `report.ReportRoot` is the constant `"reports"`
   (`internal/report/output.go:17`) and `cmd/runner/main.go:129` passes it
   directly, so the only way to relocate artifacts is the process working
   directory.
3. **Lambda parity for CLI-only options.** `RunRequest` (`cmd/lambda/main.go`)
   exposes no `dryRun`, `useEntitlements`, `useTestHeader`, `useSessionId`, or
   `domain`, though `engine.RunInput` supports all of them
   (`internal/engine/engine.go:27-46`).
4. **No machine-readable run id in the report.** `RunReport` carries
   `reportDirectory` but not the run id itself; loomwork must derive it from the
   directory name (`internal/report/output.go:61-69`).
5. **TLS verification is unconditionally disabled** —
   `insecureSkipVerifyTransport` sets `InsecureSkipVerify: true` for every
   non-dry run (`internal/engine/engine.go:156-166`). loomwork should surface
   this to users, since it materially affects what a green run proves.

---

## 8. Open questions and assumptions

Could not be verified because the repos were not present in this environment:

**`ilyaus/loomwork` (absent)**
- Its implementation language/runtime, and therefore whether it invokes the CLI
  as a subprocess, invokes Lambda over the AWS SDK, or both. Everything in §2.4,
  §5.2 and §6 marked **[proposed]** is a recommendation, not a described
  behavior.
- Whether loomwork already has a report/run data model that the `RunReport`
  fields must map onto, and whether it has an existing convention for workspace
  layout, secret storage, and artifact retention.
- Whether the "testing workbench" is expected to render dry runs, and how it
  distinguishes them (`dryRun: true`, results without request/response detail).
- Whether loomwork has an agent runtime able to execute the speckit `sdd-qa`
  commands at all; §5 assumes it does for Level 2.
- Whether loomwork needs streaming/progress updates. The engine emits its report
  only at the end (`cmd/runner/main.go:106`, `112-144`) — there is no incremental
  progress channel, so mid-run progress would need a new mechanism.

**`ilyaus/im-gen` (absent)**
- Role in the product entirely unknown; no reference to it exists anywhere in
  this repository. Its relationship to the Testing workflow is unverified.

**`ilyaus/cue-note` (absent)**
- Likewise unreferenced here. The repo does use notes-domain entitlements such as
  `notes:read` / `notes:write` (`README.md:89`, `README.md:182-184`) and ships a
  `cmd/mock-notes-service`, which *suggest* a notes product is the intended
  system under test — but nothing confirms that `cue-note` is that service.
- Also note that `README.md:13-14` and its first example (`README.md:132-135`)
  point at `docs/samples/`, which does not exist in this checkout; only
  `docs/templates/api-scenario-template.md` is present. Any loomwork
  documentation or smoke test copied from those README examples will not resolve
  as written.

**Within this repo**
- §4 was written from the Go types in `internal/report`, which are the compiled
  truth. `specs/001-api-test-runner/contracts/report.schema.json` — the schema
  the package comment says the JSON tags mirror
  (`internal/report/report.go:1-3`) — declares the same field set and the same
  enums, and marks `outcome`, `summary`, `results` as required with
  `additionalProperties: false`. No drift was found, but the schema is not
  enforced at runtime by any code in this repo, so it cannot be relied on as a
  guarantee.
- Command-name discrepancy: `extension.yml:16-50` declares commands as
  `speckit.sdd-qa.*`, while `run.md`'s frontmatter (`run.md:10-20`) and body
  reference `speckit.helios-sdd-qa.*`. Which prefix an integrator must actually
  invoke is unresolved.
- `.specify/extensions/sdd-qa/templates/corp-entitlements.json` is the documented
  default `AUTH_CONFIG_PATH` (`run.md:61-63`, `302-303`) but is not present in
  this checkout, so any loomwork-driven API-mode run must supply
  `AUTH_CONFIG_PATH` or the four `ENTITLEMENTS_*` values (`run.md:305-314`).
