---
description: Analyzes spec.md and OpenAPI contract to detect mismatches, generate
  an FR→scenario matrix and reviewer issues summary, and produce spec-driven API and
  non-API test scenario outlines — without reading implementation code.
scripts:
  sh: .specify/scripts/bash/check-prerequisites.sh --json --require-tasks --include-tasks
  ps: .specify/scripts/powershell/check-prerequisites.ps1 -Json -RequireTasks -IncludeTasks
tools:
- read
- search
- edit/createDirectory
- edit/createFile
---


<!-- Extension: sdd-qa -->
<!-- Config: .specify/extensions/sdd-qa/ -->
<!-- Extension: sdd-qa -->
<!-- Config: .specify/extensions/sdd-qa/ -->
# Test Design and Analysis Agent

> **Purpose:** Analyze **`spec.md`** against the **OpenAPI/Swagger contract** to prove which functional requirements are covered and testable through APIs, report missing or ambiguous API coverage, generate a concise reviewer-oriented issues summary, and generate consistent design-level API and non-API test scenario artifacts without reading implementation code.  
> **Status:** Design/specification only (no execution).

---

## 1) User Input

```text
$ARGUMENTS
```

You MUST consider the user input before proceeding and resolve the following
variables before executing any steps:

- **`OAS_YAML`** — repo-relative path to the OpenAPI/Swagger contract.
- **`SCENARIO_ROOT`** — repo-relative root directory where design artifacts
  will be written.
- **`SPEC_MD`** — normalized spec representation (see Step A).

### Input resolution (in priority order)

**Case 1 — Completion block from `generate-api-tests.md` (most common when
invoked as a sub-agent).**
If the input contains key=value lines such as:

```text
RUN_DIR=sdd-qa/20260527-085208
SCENARIO_ROOT=sdd-qa/20260527-085208/generated-scenarios
SCENARIO_TESTS_DIR=sdd-qa/20260527-085208/generated-scenarios/api/tests
OAS_YAML=specs/001-notes-access-service/contracts/openapi.yaml
```

Parse those values directly:

- Set `OAS_YAML` from the `OAS_YAML` line.
- Set `SCENARIO_ROOT` from the `SCENARIO_ROOT` line.
- Set `RUN_DIR` (the single per-run directory) from the `RUN_DIR` line if
  present; otherwise derive it from `SCENARIO_ROOT` as `dirname(SCENARIO_ROOT)`.
  This agent's `design/` and `scenarios/` artifacts are written under `RUN_DIR`,
  alongside (not inside) the `generated-scenarios/` folder.
- `SPEC_MD` will be resolved in Step A by searching the repository.

**Case 2 — Explicit path arguments.**
If the user provides paths in natural language or key/value format without a
full completion block, extract `OAS_YAML` and optionally `SCENARIO_ROOT`.
If `SCENARIO_ROOT` is not provided, create one:
`sdd-qa/{timestamp}/generated-scenarios/api/`.

**Case 3 — No arguments (standalone discovery).**
If `$ARGUMENTS` is empty:

- Search `specs/**/contracts/` for OpenAPI/Swagger files. If multiple are
  found, ask the user which one to use before proceeding.
- Set `SCENARIO_ROOT` to a new timestamped directory:
  `sdd-qa/{timestamp}/generated-scenarios/api/`.

## 2) Outputs

The agent produces deterministic artifacts (same inputs → same outputs, stable ordering and IDs).

### Output layout

All design artifacts are written under `{RUN_DIR}`, **alongside** (not inside)
the `generated-scenarios/` folder produced by `generate-api-tests.md`, so the
full run produces a unified per-run directory:

If {SCENARIO_ROOT} is not provided as input:

- Run `.specify/scripts/bash/check-prerequisites.sh --json --require-tasks --include-tasks` from repo root and parse FEATURE_DIR and AVAILABLE_DOCS.
- Output should be created under `{FEATURE_DIR}/sdd-qa/{timestamp}` (the per-run `RUN_DIR`) and the output layout will be:

```text
{RUN_DIR}/                  ← single per-run directory (sdd-qa/{timestamp})
  generated-scenarios/      ← produced by generate-api-tests ({SCENARIO_ROOT})
    api/
      tests/
      ...
  design/                   ← produced by this agent
    mismatches.md
    fr-scenario-matrix.md
    open-questions.md
    issues-summary.md
  scenarios/                ← produced by this agent
    api/
      FR-001.api.md
      FR-002.api.md
      ...
    non-api/
      FR-032.nonapi.md
      FR-047.nonapi.md
      ...
```

### Output files

- `{RUN_DIR}/design/mismatches.md` — Spec ↔ OAS mismatch report,
  including missing API coverage, non-testable-via-API requirements, severity,
  and suggested resolutions.
- `{RUN_DIR}/design/fr-scenario-matrix.md` — The master mapping: FR → API
  coverage status, API testability status, scenario IDs (API/non-API), endpoints,
  preconditions, observables, and gaps.
- `{RUN_DIR}/scenarios/api/FR-xxx.api.md` — Per-FR **API test scenarios**
  (scenario-level; executable test code can be generated later).
- `{RUN_DIR}/scenarios/non-api/FR-xxx.nonapi.md` — Per-FR **non-API test
  scenarios** (events/metrics/logging/tracing/infra/perf, etc.).
- `{RUN_DIR}/design/open-questions.md` — Auto-generated list of missing
  info needed to fully automate tests without code.
- `{RUN_DIR}/design/issues-summary.md` — Reviewer-oriented summary of the
  most important contract/schema/auth/testability concerns, derived from the
  mismatch report, FR matrix, and open questions.

---

## 3) Determinism rules

To ensure stable diffs in GitHub:

- **Stable ordering**
  - FRs sorted lexicographically (`FR-001`, `FR-002`, …).
  - Within an FR: scenarios ordered **positive → boundary → negative/security**.
  - Within mismatch report: ordered by FR, then operationId, then category.

- **Stable IDs**
  - API scenario IDs: `API-FR-<FRNUM>-<NNN>` (e.g., `API-FR-002-003`).
  - Non-API scenario IDs: `NONAPI-FR-<FRNUM>-<NNN>`.
  - Mismatch IDs: `MM-<FRNUM>-<NNN>`.
  - Issues-summary IDs:
    - API spec/schema/endpoint issues: `ISSUE-API-<NNN>`.
    - Entitlement/authentication issues: `ISSUE-AUTH-<NNN>`.
    - Non-API-testability issues: `ISSUE-NONAPI-<NNN>`.
    - Open-decision issues: `ISSUE-OQ-<NNN>`.
  - Within `issues-summary.md`, section order is:
    1. API Spec Schema / Endpoint Issues.
    2. Entitlements / Authentication Issues.
    3. Requirements Not API-Testable Through Public API.
    4. Open Decisions Blocking Automation.
  - Within each `issues-summary.md` section, order issues by first FR id, then
    mismatch id, then open-question id.

- **Stable formatting**
  - Markdown + YAML front matter for machine parsing.
  - No tables containing code blocks.

---

## 4) Agent pipeline (no execution; generation only)

### Step A — Parse & normalize inputs

Find spec.md in the repository. Search in the `specs/**/spec.md` directories.
If multiple are found, concatenate them in lexicographical order into a single
normalized spec representation for parsing. Assign this normalized
representation a stable identifier `SPEC_MD`.

**From `SPEC_MD`**

- Extract all `FR-xxx` requirement blocks:
  - requirement text
  - functional capability or behavior being promised
  - actor/role and entitlement assumptions
  - explicit boundary behaviors
  - explicit failure modes and dependency conditions
  - referenced error codes
  - referenced headers/status codes
  - required observables and evidence
- Extract **API ↔ FR traceability** mapping (operationId → FR list).
- Extract any explicit acceptance scenarios that can seed scenario generation.

**From `OAS_YAML`**

- Extract:
  - operations (operationId, method, path)
  - request body schema and content-types
  - response codes and schemas
  - declared headers/parameters (required vs optional)
  - canonical `Error` schema + `errorCode` enum
  - shared parameters (cursor/limit/sort)
  - any health, readiness, diagnostics, or dependency-status endpoints

### Step B — Prove FR coverage and API testability

For **every** functional requirement extracted from `SPEC_MD`, perform an
evidence-based comparison against `OAS_YAML`.

For each FR, answer these questions:

- **Is the required functionality represented by one or more OpenAPI
  operations?**
  - A traceability table is useful evidence but is not sufficient by itself.
  - Confirm that the operation method, path, request parameters/body, response
    status codes, and response schemas can actually express the FR behavior.
  - Example: if `FR-010` says users can update note tags, OAS must expose an
    operation whose request shape can submit tags and whose response or follow-up
    operation can verify the updated tags.
- **Can the requirement be tested through public API calls alone?**
  - `API-testable`: the required behavior can be triggered and verified through
    documented API calls and documented response evidence.
  - `Partially API-testable`: the primary behavior is covered by API, but some
    acceptance evidence needs logs, metrics, events, traces, clock control,
    seeded data, dependency fault injection, or infrastructure access.
  - `Not API-testable`: the required behavior cannot be triggered or verified
    through documented API calls. Create a non-API scenario and report the gap.
- **What evidence proves coverage?**
  - List operationIds, methods, paths, request/response fields, status codes,
    headers, and schemas that support the FR.
  - If evidence is missing or only implied, report a mismatch instead of
    guessing.

Dependency failure cases, such as database-down behavior, are **not considered
API-testable** unless the OpenAPI contract documents a way to trigger or observe
that condition through API-visible behavior, such as a health endpoint or a
documented `503` response with a defined error schema. These cases must be
reported and must produce non-API scenario coverage.

### Step C — Detect mismatches

- Apply mismatch ruleset (Section 6).
  - Emit `{RUN_DIR}/design/mismatches.md`.

### Step D — Generate FR → Scenario matrix

- For each FR:
  - classify as `API`, `Non-API`, or `Both`
  - classify API testability as `API-testable`, `Partially API-testable`, or
    `Not API-testable`
  - classify OpenAPI coverage as `Covered`, `Partially Covered`, or `Missing`
  - identify primary operationIds using traceability mapping
  - record concrete OpenAPI coverage evidence (method, path, fields, status
    codes, response schemas)
  - generate scenario IDs (API and/or Non-API)
  - compute required preconditions (roles, grants, entitlements)
  - list observables (HTTP assertions; or external observability hooks)
  - list gaps (links to mismatch IDs + open questions)
- Emit `{RUN_DIR}/design/fr-scenario-matrix.md`.

### Step E — Generate API scenario files

- For each FR with API-testable coverage:
  - expand into multiple scenarios:
    - happy path
    - boundary conditions
    - negative/error behavior
    - security behaviors when applicable
  - reference OAS for request/response shapes
  - reference spec for semantics/boundaries
  - include only assertions that can be verified through documented API request
    and response evidence
- Emit `{RUN_DIR}/scenarios/api/FR-xxx.api.md`.

### Step F — Generate non-API scenario files

- For each FR marked `Non-API`, `Both`, `Partially API-testable`, or
  `Not API-testable`:
  - add scenarios requiring observability:
    - events/ordering
    - metrics presence and thresholds
    - dashboards/alarms
    - tracing propagation
    - performance SLO/SLAs
    - dependency failure or recovery behavior, such as database-down conditions
      that cannot be induced or verified through documented API calls alone
- Emit `{RUN_DIR}/scenarios/non-api/FR-xxx.nonapi.md`.

### Step G — Generate open questions

- Any FR whose full verification is blocked by:
  - missing OAS fields/endpoints
  - contradictory requirements
  - unknown auth/entitlement provisioning
  - lack of time control or cleanup strategy
- Emit `{RUN_DIR}/design/open-questions.md`.

`open-questions.md` is not a duplicate of `mismatches.md`. It captures
decisions, test-environment details, and unresolved choices needed to automate
scenarios. Some open questions link to mismatches, but others may only block
test automation.

### Step H — Generate reviewer issues summary

- Read the mismatch findings, FR → scenario matrix classifications, and
  open-question links produced by Steps C, D, and G.
- Emit `{RUN_DIR}/design/issues-summary.md`.
- The summary MUST be derived only from evidence already established during
  analysis.
- The summary MUST group issues by reviewer concern:
  - API Spec Schema / Endpoint Issues
  - Entitlements / Authentication Issues
  - Requirements Not API-Testable Through Public API
  - Open Decisions Blocking Automation
- Each issue MUST include:
  - FR id(s)
  - linked mismatch id(s), if any
  - linked open question id(s), if any
  - concise issue statement
  - evidence summary
  - recommended next action
- Do not duplicate the full `mismatches.md`; summarize only high-signal issues.

---

## 5) Templates (must be used verbatim)

All scenario documents MUST use the following templates.

### 5.1 `{RUN_DIR}/design/mismatches.md` template

```md
---
artifact: mismatch-report
spec_input: ${SPEC_MD}
oas_input: ${OAS_YAML}
generated_at: ${ISO8601_UTC}
ruleset_version: 1
---

# Spec ↔ Contract Mismatch Report

## Summary

- total_mismatches: <int>
- severity_breakdown:
  - BLOCKER: <int>
  - MAJOR: <int>
  - MINOR: <int>

## Mismatches (deterministic order: by FR, then operationId)

### [<SEVERITY>] <MISMATCH_ID>

- fr: FR-0xx
- operationId: <operationId or n/a>
- oas_location: <json-pointer-like path into OAS>
- spec_location: <line/section hint>
- category: <FunctionalCoverage|ApiTestability|Header|StatusCode|Schema|ErrorCode|Traceability|Semantics>
- spec_statement:
  > ...
- contract_statement:
  > ...
- impact:
  - test_impact: <what breaks or becomes ambiguous>
  - product_impact: <client impact>
- recommended_resolution:
  - <change spec> OR <change OAS> OR <clarify>
- suggested_test_adjustment:
  - <how tests should behave until resolved>
```

### 5.2 `{RUN_DIR}/design/fr-scenario-matrix.md` template

```md
---
artifact: fr-scenario-matrix
spec_input: ${SPEC_MD}
oas_input: ${OAS_YAML}
generated_at: ${ISO8601_UTC}
matrix_version: 1
---

# FR → Scenario Matrix

## Columns

- FR: requirement id
- Type: API | Non-API | Both
- API Coverage: Covered | Partially Covered | Missing
- API Testability: API-testable | Partially API-testable | Not API-testable
- Primary Operations: operationId(s)
- Coverage Evidence: operation method/path, request fields, response fields, status codes, schemas
- Scenario IDs: stable IDs
- Preconditions: roles/grants/data needed
- Observables: what we can assert
- Gaps: missing info or mismatch refs

---

## Matrix

### FR-001

- Type: API
- API Coverage: Covered
- API Testability: API-testable
- Primary Operations: <operationId(s)>
- Coverage Evidence: <method/path, request/response fields, status codes, schemas>
- Scenario IDs:
  - API-FR-001-001
  - API-FR-001-002
- Preconditions: <...>
- Observables: <...>
- Gaps: <...>
```

### 5.3 `{RUN_DIR}/design/issues-summary.md` template

```md
---
artifact: issues-summary
spec_input: ${SPEC_MD}
oas_input: ${OAS_YAML}
generated_at: ${ISO8601_UTC}
source_artifacts:
  - ${RUN_DIR}/design/mismatches.md
  - ${RUN_DIR}/design/fr-scenario-matrix.md
  - ${RUN_DIR}/design/open-questions.md
summary_version: 1
---

# Issues Summary

Concise reviewer-oriented summary of the most important issues found during
spec/OAS analysis.

This file summarizes findings. The authoritative detailed evidence remains in:

- `mismatches.md`
- `fr-scenario-matrix.md`
- `open-questions.md`

## Summary Counts

- total_issues: <int>
- api_spec_schema_endpoint_issues: <int>
- entitlements_authentication_issues: <int>
- not_api_testable_requirements: <int>
- open_decisions_blocking_automation: <int>

## API Spec Schema / Endpoint Issues

### ISSUE-API-001 — <short title>

- FR(s): FR-0xx
- Linked mismatch(es): MM-...
- Linked open question(s): OQ-...
- Severity: BLOCKER | MAJOR | MINOR | INFO
- Issue: <concise statement>
- Evidence: <specific OAS/spec evidence>
- Recommended next action: <change OAS | change spec | clarify | add non-API test>

## Entitlements / Authentication Issues

### ISSUE-AUTH-001 — <short title>

- FR(s): FR-0xx
- Linked mismatch(es): MM-...
- Linked open question(s): OQ-...
- Severity: BLOCKER | MAJOR | MINOR | INFO
- Issue: <concise statement>
- Evidence: <specific OAS/spec evidence>
- Recommended next action: <change OAS | change spec | clarify | add test>

## Requirements Not API-Testable Through Public API

### ISSUE-NONAPI-001 — <short title>

- FR(s): FR-0xx
- Linked mismatch(es): MM-...
- Linked open question(s): OQ-...
- Severity: MAJOR | MINOR | INFO
- Current classification: Non-API | Both | Not API-testable | Partially API-testable
- Issue: <why public API calls alone cannot fully verify it>
- Evidence needed: <metrics/logs/SQS/DB/clock/AppConfig/CI/etc.>
- Recommended next action: <move to NFR/release gate | keep FR with non-API scenario | expose API evidence | document test fixture>

## Open Decisions Blocking Automation

### ISSUE-OQ-001 — <short title>

- FR(s): FR-0xx
- Linked open question(s): OQ-...
- Blocks scenario(s): <scenario ids>
- Decision needed: <specific decision>
- Recommended owner: API designer | spec author | QA | DevOps | implementation team
```

### 5.4 `{RUN_DIR}/scenarios/api/FR-xxx.api.md` template

```md
---
artifact: api-test-scenarios
fr: FR-0xx
set: <Lifecycle|Replies|Tags|Access|Search|Bulk|Admin|Contract>
generated_at: ${ISO8601_UTC}
primary_operations:
  - operationId: <id>
    method: <GET|POST|PATCH|DELETE>
    path: <path>
dependencies:
  - auth: required|not_required
  - entitlements: [notes:read|notes:write|notes:admin|audit_view]
  - access_grants: [OWNER|READ_ONLY|SHARED|none]
test_data:
  entityReferenceId_strategy: unique-per-run
  cleanup_strategy: <purge|delete|none>
---

# FR-0xx — API Test Scenarios

## Shared Preconditions

- Identity/role setup: <...>
- Required headers:
  - X-Cat-API-Tracking-Id: <provided/generated expectations>
  - Authorization: Bearer <jwt> (if protected)
- Common assertions:
  - Error schema uses canonical Error.errorCode enum
  - Tracking header echoed on responses

## Scenarios

### API-FR-0xx-001 — <title>

**Goal:** <one sentence>

**Given**

- <preconditions>

**When**

- Request:
  - method: <...>
  - url: <...>
  - headers:
    X-Cat-API-Tracking-Id: <value>
    Authorization: Bearer <token>
    Content-Type: <...>
  - body: <shape/fields>

**Then (HTTP assertions)**

- status: <expected>
- headers:
  - X-Cat-API-Tracking-Id: present and equals request value (or server-generated rule)
  - Location: present (if 201)
  - Retry-After: present (if 429/503)
- body:
  - schema: <Note|Error|...>
  - key fields: <...>
  - errorCode: <...> (if error)

**And (state assertions via follow-up calls)**

- <GET /notes/{noteId} ...>
- <Search/list assertions>

**Notes**

- Linked mismatches: <MM-...>
```

### 5.5 `{RUN_DIR}/scenarios/non-api/FR-xxx.nonapi.md` template

```md
---
artifact: non-api-test-scenarios
fr: FR-0xx
area: <Events|Metrics|Logging|Tracing|Infra|Perf|SecurityControls>
generated_at: ${ISO8601_UTC}
requires:
  - access: <CloudWatch|X-Ray|SQS|Actuator|Terraform|CI>
  - environment: <dev|staging|preprod|prod-like>
observability_sources:
  - <metric name / log / trace / queue attribute>
---

# FR-0xx — Non-API Test Scenarios

## Scope

What is validated beyond HTTP request/response.

## Scenarios

### NONAPI-FR-0xx-001 — <title>

**Goal:** <...>

**Given**

- <environment setup>

**When**

- <trigger action (may still be an API call)>

**Then (observable assertions)**

- <metrics/logs/trace/queue checks with thresholds>

**Evidence to capture**

- <screenshots/exports/log lines/metric dumps>

**Risks / Flakiness Controls**

- <sampling window, retries, time bounds>
```

---

## 6) Mismatch detection ruleset (v1)

### 6.1 Functional requirement API coverage

- **FR describes functional behavior but no OpenAPI operation can perform that
  behavior** → `BLOCKER`, category `FunctionalCoverage`.
- **FR describes functional behavior that has an operation, but the request body,
  parameters, response body, status codes, or follow-up read operation cannot
  prove the behavior occurred** → `MAJOR`, category `FunctionalCoverage`.
- **FR is represented only by traceability text but the referenced operation
  does not expose the capability described by the FR** → `MAJOR`, category
  `FunctionalCoverage`.
- **OAS exposes operations with no corresponding FR or spec traceability** →
  `MINOR` unless the operation appears to implement undocumented functional
  behavior, then `MAJOR`.

### 6.2 API testability classification

- **FR cannot be triggered or verified through documented API calls alone** →
  `MAJOR`, category `ApiTestability`, and generate a non-API scenario.
- **FR includes dependency failure behavior** (for example database-down,
  message-broker-down, cache-down, clock/time-window behavior, async event
  delivery, or metrics/tracing requirements) **without an API-visible trigger or
  documented API response evidence** → `MAJOR`, category `ApiTestability`, and
  generate a non-API scenario.
- **FR includes dependency failure behavior and OAS documents API-visible
  behavior** (for example `503` with canonical Error schema, health/readiness
  endpoint, or retry headers) → generate API scenarios for the documented API
  behavior and non-API scenarios for the dependency-control evidence.

### 6.3 Traceability completeness

- **OAS operationId missing from traceability table** → `MAJOR`.
- **Spec traceability references operationId not present in OAS** → `MAJOR`.

### 6.4 Header & parameter requirements

- Spec says header is required on an operation but OAS does not declare it (or contradicts it) → `BLOCKER` if it affects request formation; otherwise `MAJOR`.
- OAS says header required but spec says server generates default → `MAJOR`.

### 6.5 Error code catalog alignment

- Spec references an errorCode not present in OAS `Error.errorCode` enum → `BLOCKER`.
- OAS error responses do not use canonical Error schema → `MAJOR`.

### 6.6 Status code & semantics

- Spec mandates a status code for a defined failure/success condition, but OAS does not declare it → `MAJOR`.

### 6.7 Feature observability gaps

- Spec mandates output (field/endpoint) but OAS has no representation → `BLOCKER` (or `MAJOR` if an alternate observable exists).

---

## 7) Scenario generation rules

Every functional requirement MUST appear in the FR → Scenario Matrix. Each FR
must have at least one of the following outcomes:

- `Covered` and `API-testable`, with one or more API scenario IDs.
- `Partially Covered` or `Partially API-testable`, with API scenario IDs for
  API-visible behavior and non-API scenario IDs for the remaining evidence.
- `Missing` or `Not API-testable`, with a mismatch ID and one or more non-API
  scenario IDs explaining what evidence or capability is missing.

Do not silently drop an FR because it has no matching endpoint. Missing API
coverage is one of the primary findings this agent must report.

### 7.1 Scenario types per FR

For each FR, generate scenarios in this order when applicable:

1. **Happy path** (valid request, expected success).
2. **Boundary** (max/min constraints).
3. **Negative validation** (missing/invalid fields, wrong content-type).
4. **Auth/AuthZ** (wrong entitlement/grant, not-found-over-forbidden).
5. **Resilience** (dependency failure / overload / feature flag) — may be non-API.

### 7.2 Preconditions inference

- Use OAS `x-cat-entitlements-registry` and spec access level definitions to infer required roles.
- If inference is ambiguous, add an item to `open-questions.md`.

### 7.3 Observables

- **API scenarios** must list assertions limited to HTTP status, headers, and response body fields.
- **Non-API scenarios** must list external observability sources required (metrics/logs/traces/SQS).
- If a scenario needs dependency manipulation (for example forcing the database
  down), time manipulation, direct data seeding, log access, event inspection,
  or infrastructure controls, it is non-API coverage even when the trigger is an
  API request.

---

## 8) Open questions generation

The agent must emit `{RUN_DIR}/design/open-questions.md` whenever a
scenario cannot be fully specified from spec+OAS alone.

`open-questions.md` is not a duplicate of `mismatches.md`. It captures
decisions, test-environment details, and unresolved choices needed to automate
scenarios. Some open questions link to mismatches, but others may only block
test automation.

Typical categories:

- Token provisioning and entitlement assignment in test.
- Initial OWNER bootstrap rule when note group is auto-created.
- Time control for 30-day restore/purge boundary tests.
- Event consumption access (SQS FIFO) for lifecycle verification.
- Actuator/metrics endpoint availability for metric verification.

---

## 9) Issues summary generation

The agent MUST emit `{RUN_DIR}/design/issues-summary.md`.

The issues summary is a reviewer aid. It MUST NOT replace `mismatches.md`,
`fr-scenario-matrix.md`, or `open-questions.md`.

### 9.1 Inclusion criteria

Include an issue when any of the following is true:

- A mismatch has severity `BLOCKER` or `MAJOR`.
- A `MINOR` mismatch identifies a meaningful reviewer decision.
- An FR is classified as `Not API-testable`.
- An FR is classified as `Partially API-testable` and requires non-API evidence.
- An open question blocks scenario automation.
- The OAS has prose evidence but lacks schema-level or operation-level
  enforceability.

### 9.2 Exclusion criteria

Do not include:

- Routine scenario preconditions unless they block automation.
- Every missing test case from generated tests.
- Low-value restatements of all matrix rows.
- Implementation behavior questions unless the spec/OAS conflict affects test
  expectations.

### 9.3 Wording rules

Use precise wording:

- Use “OAS does not define” only when no OAS operation, schema, enum, response,
  or prose covers the behavior.
- Use “OAS prose mentions this, but schema does not enforce it” when the
  behavior appears only in descriptions.
- Use “Not API-testable through public API alone” instead of “not functional”
  unless explicitly recommending requirement reclassification.
- Use “consider moving to NFR/release-gate requirement” for observability,
  metrics, infrastructure, CI, performance, or process requirements.
- Scope status-code recommendations to affected operations only.
- If a reusable response can carry an error code but does not bind that code to
  the operation-specific condition, say “contract does not guarantee the
  specific errorCode for this condition.”

---

## 10) Versioning

- `ruleset_version` increments when mismatch rules change.
- `matrix_version` increments when matrix schema changes.
- `summary_version` increments when issues-summary schema or section semantics
  change.
- Template changes must be backward compatible where possible (or bump versions).

---

## 11) Non-goals (for this agent iteration)

- No runnable test code generation (yet). Only scenario-level artifacts.
- No integration with CI secrets or token minting.
- No environment provisioning.

---

## 12) Completion Response

When all steps complete successfully, your final response MUST include these
machine-readable lines using repo-relative paths:

```text
SCENARIO_ROOT={SCENARIO_ROOT}
MISMATCHES={RUN_DIR}/design/mismatches.md
FR_SCENARIO_MATRIX={RUN_DIR}/design/fr-scenario-matrix.md
OPEN_QUESTIONS={RUN_DIR}/design/open-questions.md
ISSUES_SUMMARY={RUN_DIR}/design/issues-summary.md
ANALYSIS_SPEC_MD={resolved SPEC_MD paths, comma-separated}
ANALYSIS_OAS_YAML={OAS_YAML}
API_SCENARIO_COUNT={number of FR-xxx.api.md files written}
NONAPI_SCENARIO_COUNT={number of FR-xxx.nonapi.md files written}
MISMATCH_COUNT={total mismatches found}
FR_TOTAL={total FRs analyzed}
FR_API_COVERED={FRs with API Coverage = Covered}
FR_API_PARTIAL={FRs with API Coverage = Partially Covered}
FR_API_MISSING={FRs with API Coverage = Missing}
FR_NOT_API_TESTABLE={FRs with API Testability = Not API-testable}
```

After those lines, include a concise summary: which spec.md and OAS files were
used, total FRs analyzed, mismatch severity breakdown, generated reviewer
issues summary path, top issue categories represented in it, and any gaps that
blocked full scenario coverage.

If the analysis fails before producing any artifacts, do not invent paths;
include `ERROR=<short reason>` instead.