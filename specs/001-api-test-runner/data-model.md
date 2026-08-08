# Phase 1 Data Model: API Test Runner

**Feature**: API Test Runner | **Date**: 2026-06-21 | **Plan**: [plan.md](./plan.md)

Entities are derived from the spec's **Key Entities** section and the precondition contract in `docs/templates/api-scenario-template.md`. These are domain structures in `internal/model` (plus `internal/auth` for auth types and `internal/report` for output types). They contain no `net/http` types, preserving the compile-vs-network decoupling.

---

## Entity Overview

```text
RunInput ─┬─ ScenarioSet ──*── ScenarioFile ──*── Scenario ──1── ExpectedResult
          │                          └─*── Precondition
          ├─ AuthConfig ──*── NamedAuthValue (name → literal value)
          └─ (baseURL, maxParallelism)

ExecutionPlan ──*── ExecutionLevel ──*── Scenario(ref)
RuntimeState  ──k/v── RuntimeValue
RunReport ──*── ScenarioResult ──?── AssertionDiff
```

---

## Core Domain Entities

### RunInput
The complete, validated input to `engine.Run`.

| Field | Type | Notes |
|---|---|---|
| `ScenariosPath` | string | File or directory path (FR-001). |
| `BaseURL` | string | Authoritative target base URL (FR-003); overrides file `Base URL`. |
| `Auth` | AuthConfig | Parsed authentication configuration (FR-004). |
| `DryRun` | bool | When true, stop after parsing + execution-readiness validation and do not send HTTP requests (FR-005a). |
| `MaxParallelism` | int | Bound for concurrent independent scenarios (FR-018a); default > 0. |

**Validation**: `ScenariosPath` must exist and be readable; `BaseURL` must be a valid absolute URL; `Auth` must be non-empty and parseable; `MaxParallelism >= 1`. Failure → fail before execution (FR-005).

### ScenarioSet
The full collection discovered from `ScenariosPath`; the unit over which preconditions are resolved and the overall outcome is computed.

| Field | Type | Notes |
|---|---|---|
| `Files` | []ScenarioFile | All recursively discovered files (FR-002). |

**Validation**: Non-empty (empty discovery → clear non-success). Across the set, every consumed precondition `Variable` has exactly one producer (else unresolved/ambiguous error, FR-019).

### ScenarioFile
A single Markdown document conforming to the template.

| Field | Type | Notes |
|---|---|---|
| `Path` | string | Source path (for error/report locality). |
| `Title` | string | From `# [METHOD] [PATH] - Test Scenarios`. |
| `Source` | string | Documentary OpenAPI reference. |
| `DocumentaryBaseURL` | string | The file's `Base URL` (informational only; runtime `BaseURL` wins). |
| `Preconditions` | []Precondition | Parsed from optional `## Runtime Preconditions` table (empty = stateless). |
| `Scenarios` | []Scenario | One or more, ordered as authored. |

**Validation**: H1 title present and well-formed; scenarios numbered `1..N` incrementing; all template format rules (R2). Violation → `ParseError` with path + section (FR-008).

### Scenario
An individual test case.

| Field | Type | Notes |
|---|---|---|
| `Number` | int | `## Scenario N:` index. |
| `Title` | string | Short title. |
| `Purpose` | string | Why the scenario exists. |
| `Method` | string | HTTP method from `**Endpoint:**`. |
| `PathAndQuery` | string | Request path + query (may contain `{VARIABLE}` tokens). |
| `Payload` | *json.RawMessage | Request body, or nil when `**Payload:** N/A`. |
| `Headers` | map[string]string | From the headers JSON block (values may contain `<PLACEHOLDER>` tokens). |
| `Expected` | ExpectedResult | Expected assertions. |
| `Produces` | []ProducedValue | Runtime values this scenario emits (derived from preconditions whose `Source` is this scenario). |
| `Consumes` | []string | Precondition variable names referenced by this scenario's endpoint, payload, or expected response body (deduped, first-seen order). Used by the planner to infer producer→consumer edges even when a scenario is omitted from `RequiredBy`. |

**Validation**: Required bold labels present (`**Purpose:**`, `**Endpoint:**`, `**Payload:**`, `**Headers:**`, `**Expected Result:**`); headers is a JSON object; payload is either `N/A` or a fenced `json` block.

### ExpectedResult
Expected response assertions for a scenario.

| Field | Type | Notes |
|---|---|---|
| `StatusCode` | int | Required (e.g., 201). |
| `ReasonPhrase` | string | Informational. |
| `Headers` | map[string]string | Optional expected response headers (values may be token placeholders). |
| `Body` | *json.RawMessage | Optional expected body (semantic match), or nil for `Empty (no content schema defined)`. May contain `{VARIABLE}` runtime precondition tokens, which the engine resolves to the captured value before assertion and reporting (not just literal comparison). |
| `BodyIsEmpty` | bool | True when the expected body is explicitly empty. |

### Precondition
A declared cross-scenario dependency parsed from the runtime-preconditions table.

| Field | Type | Notes |
|---|---|---|
| `Variable` | string | Runner-facing name (e.g., `CREATED_NOTE_ID_1`, `Current ETag`). |
| `Source` | PreconditionSource | Producing operation + response field/header, or setup instruction. |
| `RequiredBy` | []ScenarioRef | Scenarios that consume it, parsed from ";"-separated `Required By` cell segments. This is a supplement to, not a substitute for, the runner's inference of consumption from actual `{VARIABLE}` references in a scenario's endpoint, payload, or expected body (see `Scenario.Consumes`); a scenario need not appear here to be correctly ordered after its producer. |
| `Behavior` | RunnerBehavior | What to do when the value is unavailable. |
| `CleanupOwners` | []ScenarioRef | The subset of `RequiredBy` segments marked `(cleanup owner)` (the marker is scoped to the specific ";"-separated segment it appears in, not the whole cell). These scenarios are ordered to run only after every other consumer of the variable has completed, preventing destructive cleanup (e.g., `DELETE`) from racing peer consumers (e.g., `PUT`). Each cleanup-owner scenario must exist and must itself consume the variable, or the runner fails with a precondition error. |

#### ScenarioRef
Identifies a scenario named in a `Required By` cell segment.

| Field | Type | Notes |
|---|---|---|
| `Op` | string | Optional `"METHOD /path"` qualifier (e.g. `DELETE /notes/{id}`) used to resolve a reference to a scenario in a different file than the one declaring the precondition. Empty for a bare `Scenario N` / `Scenarios N, M` reference, which resolves within the declaring file. Path templates are compared with `{...}` segments normalized, so a documented path like `/notes/{id}` matches a scenario's actual runtime template such as `/notes/{CREATED_NOTE_ID_1}`. |
| `Number` | int | The referenced scenario's `## Scenario N:` number. |

#### PreconditionSource
| Field | Type | Notes |
|---|---|---|
| `ProducerOp` | string | e.g., `POST /notes` Scenario 1. |
| `ResponseField` | string | JSON path (e.g., `.noteId`) or header name (e.g., `ETag`). |
| `IsHeader` | bool | True when sourced from a response header. |
| `SetupOnly` | bool | True for runner-setup resources (create-then-mutate). |

#### RunnerBehavior (enum)
| Value | Meaning |
|---|---|
| `SkipIfUnavailable` | Skip dependent scenarios if the value is unavailable. |
| `UseSetupResource` | Create-then-mutate setup resource. |
| `FetchLive` | Fetch the value live before the request. |
| `UseNullUUID` | Use null UUID for intentional not-found scenarios. |

---

## Authentication Entities (`internal/auth`)

### AuthConfig
Runtime-provided authentication configuration (v1: literal values only). A flat map of placeholder name → literal value.

| Field | Type | Notes |
|---|---|---|
| `Values` | map[string]string | Keyed by placeholder name (e.g., `ENTITLEMENTS_USER_1`, `ENTITLEMENTS_INVALID`, `valid_oauth2_token`) → literal value. Aligned to `contracts/auth-config.schema.json`. |

**Resolution**: A scenario header `<NAME>` resolves to `Values[NAME]`, substituted verbatim and included in the report.

**Validation**: Non-empty; every `<NAME>` placeholder referenced by a scenario must exist in `Values` (else FR-010 error). Values MAY be sourced from environment variables of the same `NAME`.

## Execution & State Entities

### ExecutionPlan
Output of the planner (`internal/planner`).

| Field | Type | Notes |
|---|---|---|
| `Levels` | []ExecutionLevel | Topologically ordered; scenarios within a level are independent. |

**Validation**: Built only after resolvability + acyclicity checks pass (FR-019, FR-020).

### ExecutionLevel
| Field | Type | Notes |
|---|---|---|
| `Scenarios` | []*Scenario | Run concurrently, bounded by `MaxParallelism` (FR-018a). |

### RuntimeState (`internal/state`)
Thread-safe store of captured runtime values for one run.

| Field | Type | Notes |
|---|---|---|
| `mu` | sync.RWMutex | Guards all access (constitution: thread safety). |
| `values` | map[string]RuntimeValue | Variable name → captured value. |

Operations: `Set(name, value)`, `Get(name) (RuntimeValue, bool)`. No value is read before its producer completes (enforced by the plan).

### RuntimeValue
| Field | Type | Notes |
|---|---|---|
| `Name` | string | Variable name. |
| `Value` | string | Captured scalar (e.g., a UUID). |
| `ProducedBy` | string | Producer scenario identity (file + number). |

---

## Reporting Entities (`internal/report`)

### RunReport
Top-level structured JSON output (see `contracts/report.schema.json`).

| Field | Type | Notes |
|---|---|---|
| `Outcome` | string | `success` only if every executed scenario passed (FR-023). |
| `DryRun` | bool | `true` when the run validated only and sent no HTTP requests. |
| `BaseURL` | string | Target used. |
| `Summary` | RunSummary | Counts. |
| `Results` | []ScenarioResult | Per-scenario detail. |
| `GlobalErrors` | []GlobalError | Input/parse/precondition errors that aborted the run (FR-005/008/019/020). |
| `ReportDirectory` / `SummaryCSVPath` / `DetailedJSONPath` | string | Present only when CLI report artifacts were successfully created. |
| `ReportError` | ReportWriteError | Present only when report persistence failed after scenario execution. |

### RunSummary
| Field | Type | Notes |
|---|---|---|
| `Total` / `Passed` / `Failed` / `Skipped` | int | Counts across all scenarios. |

### ScenarioResult
| Field | Type | Notes |
|---|---|---|
| `File` | string | Source file path. |
| `Scenario` | int | Scenario number. |
| `Title` | string | Scenario title. |
| `Status` | string | `passed` / `failed` / `skipped`. |
| `SkipReason` | string | Present when skipped (e.g., unavailable precondition). |
| `Request` | RequestEcho | Method, resolved URL, sent headers (full values; v1 does not redact), and sent body summary (after `{VARIABLE}` interpolation; omitted when the scenario has no payload). Omitted for dry-run validation results because no request is sent. |
| `Expected` / `Actual` | ResponseEcho | Status/headers/body summaries. `Actual` is omitted for dry-run validation results. |
| `Diffs` | []AssertionDiff | One per mismatch (FR-022, SC-002). |
| `TransportError` | string | Captured network/timeout error, if any. |

### AssertionDiff
| Field | Type | Notes |
|---|---|---|
| `Kind` | string | `status` / `header` / `body`. |
| `Path` | string | JSON path or header name. |
| `Expected` | string | Expected token/value. |
| `Actual` | string | Observed value. |

### GlobalError
| Field | Type | Notes |
|---|---|---|
| `Kind` | string | `input` / `parse` / `precondition` / `cycle`. |
| `File` | string | Offending file (when applicable). |
| `Detail` | string | Rich diagnostic message (FR-005/008/019/020). |

---

## State Transitions (Scenario lifecycle)

```text
PENDING ──(all producers passed; preconditions resolved)──▶ READY
READY ──(dispatched in its level, ≤ MaxParallelism)──▶ RUNNING
RUNNING ──(assertions pass)──▶ PASSED  (captures Produces → RuntimeState)
RUNNING ──(assertion/transport failure)──▶ FAILED
PENDING/READY ──(required producer FAILED & Behavior=SkipIfUnavailable)──▶ SKIPPED
```

Producer failure propagates to dependents per their `RunnerBehavior` (FR-021). A run's `Outcome` is `success` iff no scenario is `FAILED` and no `GlobalError` occurred.
