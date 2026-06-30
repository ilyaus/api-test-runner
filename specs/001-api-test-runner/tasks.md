---
description: "Task list for API Test Runner implementation"
---

# Tasks: API Test Runner

**Input**: Design documents from `/specs/001-api-test-runner/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/

**Tests**: INCLUDED. The project constitution mandates a Test-Driven Foundation — "every parsing rule, token interpolator, and assertion validator must be accompanied by robust native Go unit tests." Test tasks are therefore first-class and precede their implementation within each story.

**Organization**: Tasks are grouped by user story (US1–US4) to enable independent implementation and testing.

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
- **[Story]**: User story the task belongs to (US1–US4); omitted for Setup/Foundational/Polish

## Path Conventions

Single Go project (per plan.md): `cmd/` entry points, `internal/` layered packages, `tests/` for integration + fixtures. Unit tests are co-located as `*_test.go` beside each package's source (constitution). Module: `github.com/ilyaus/api-test-runner`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and toolchain

- [X] T001 Initialize Go module and create directory skeleton: run `go mod init github.com/ilyaus/api-test-runner`; create `cmd/runner/`, `cmd/lambda/`, `internal/{model,parser,auth,interpolate,planner,state,httpexec,assert,report,engine}/`, `tests/integration/`, `tests/testdata/`
- [X] T002 Add pure-Go dependencies in go.mod: `go get github.com/yuin/goldmark` and `go get github.com/aws/aws-lambda-go/lambda`
- [X] T003 [P] Create `Makefile` at repo root with targets: `build` (CGO_ENABLED=0 go build ./cmd/runner and ./cmd/lambda), `test` (go test ./...), `vet` (go vet ./...), `fmt` (gofmt -l -w .)
- [X] T004 [P] Update `.gitignore` to exclude `bin/` and build artifacts

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core structures and the baseline parser that ALL user stories build on

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

- [X] T005 [P] Define core domain structs in `internal/model/model.go` (ScenarioFile, Scenario, ExpectedResult, Precondition, PreconditionSource, ProducedValue, RunnerBehavior enum) per data-model.md — no `net/http` imports
- [X] T006 [P] Define report model in `internal/report/report.go` (RunReport, RunSummary, ScenarioResult, RequestEcho, ResponseEcho, AssertionDiff, GlobalError) with JSON tags matching `contracts/report.schema.json`, plus an `Outcome()` helper computing success/failure
- [X] T007 [P] Implement thread-safe runtime store in `internal/state/state.go` (RuntimeState with `sync.RWMutex`, `Set`/`Get`, RuntimeValue) with co-located `internal/state/state_test.go` (concurrent access)
- [X] T008 Define `RunInput` and the engine entry point skeleton in `internal/engine/engine.go` (`Run(ctx context.Context, in RunInput) (report.RunReport, error)` returning an empty report) — the shared seam consumed by both entry points
- [X] T009 Implement baseline Markdown extractor in `internal/parser/parser.go` using goldmark AST → `model` structs for well-formed files (H1 title, `## Scenario N` blocks recognized independently, Endpoint/Payload/Headers/Expected Result, and the optional `## Runtime Preconditions` table), with co-located `internal/parser/parser_test.go` and a valid fixture in `tests/testdata/valid/` (FR-006, FR-007)

**Checkpoint**: Core model, report, state, engine seam, and happy-path parser exist — user stories can begin

---

## Phase 3: User Story 1 - Execute API test scenarios from Markdown (Priority: P1) 🎯 MVP

**Goal**: Given a scenarios path and a base URL, execute well-formed (stateless, concrete-header) scenarios and emit a structured JSON report with per-scenario results and an overall outcome.

**Independent Test**: Point the engine at a valid stateless file/folder targeting an `httptest` server; confirm each scenario executes and the JSON report records pass/fail per scenario plus an overall outcome and exit signal.

### Tests for User Story 1 ⚠️ (write first, ensure they FAIL)

- [X] T010 [P] [US1] Unit tests for recursive discovery in `internal/engine/discovery_test.go` (single `.md` file, recursive folder, non-`.md` filtered out, empty directory)
- [X] T011 [P] [US1] Unit tests for the network layer in `internal/httpexec/httpexec_test.go` (build request from a Scenario struct, send to `httptest` server, capture status/headers/body, context timeout)
- [X] T012 [P] [US1] Unit tests for assertions in `internal/assert/assert_test.go` (exact status, header presence/value, semantic body match with `<present_string>`/`<uuid>` tokens, extra actual fields ignored, structured diff on mismatch)
- [X] T013 [P] [US1] Integration test in `tests/integration/execute_test.go` (engine.Run over a valid stateless, placeholder-free folder — auth resolution is US2 — against an `httptest` mock → report with per-scenario results, summary counts, and outcome)

### Implementation for User Story 1

- [X] T014 [P] [US1] Implement recursive discovery in `internal/engine/discovery.go`: `io/fs.WalkDir` recursive `.md` discovery plus single-file path handling (FR-001, FR-002)
- [X] T015 [P] [US1] Implement `internal/httpexec/httpexec.go`: build `*http.Request` from a Scenario + base URL, send via an injected `*http.Client` with context timeout, return a structured `Response` (FR-014) — consumes structs only (decoupling)
- [X] T016 [US1] Implement `internal/assert/assert.go`: semantic/structural matcher for status, expected headers, and body (token type/presence, ignore extra fields), returning `[]report.AssertionDiff` (FR-015, FR-015a)
- [X] T017 [US1] Implement the sequential execution path in `internal/engine/engine.go`: discovery → parser → httpexec → assert → report; send each request to the runtime base URL, authoritative over the file's documentary `Base URL`; populate ScenarioResult/diffs and compute Outcome (FR-003, FR-022, FR-023) — depends on T014, T015, T016
- [X] T018 [P] [US1] Implement minimal CLI in `cmd/runner/main.go`: `--scenarios` and `--base-url` flags, build RunInput, write JSON report (full header values, no redaction per FR-013) to stdout, set exit code per `contracts/cli.md` (FR-024, FR-013)
- [X] T019 [US1] Add global-error handling in `internal/engine/engine.go` for a missing/malformed base URL and an invalid/unreadable scenarios path or empty discovery (`GlobalError` kind `input`, exit 2) (FR-005 base-URL/path inputs, FR-018 input edge cases)

**Checkpoint**: A valid stateless file/folder executes end-to-end and emits a schema-valid JSON report — MVP

---

## Phase 4: User Story 2 - Authenticate requests via a runtime auth configuration (Priority: P2)

**Goal**: Accept an authentication config that is a flat map of placeholder name → literal value; resolve `<NAME>` header placeholders by looking up `NAME`, verifying presence, and substituting verbatim; expose CLI + Lambda entry points with behavioral parity.

**Independent Test**: Provide an auth config with a valid and an invalid/read-only named value; confirm placeholder substitution, the resolved value appears in the report, 401/403 negative-auth scenarios behave, and the run fails fast on an undefined `<NAME>` placeholder.

### Tests for User Story 2 ⚠️ (write first, ensure they FAIL)

- [X] T020 [P] [US2] Unit tests for auth config in `internal/auth/auth_test.go` (parse the flat name→value JSON per `contracts/auth-config.schema.json`, resolve a named value, error on a missing name)
- [X] T021 [P] [US2] Unit tests for auth-placeholder interpolation in `internal/interpolate/auth_test.go` (`<ENTITLEMENTS_USER_1>`/`<valid_oauth2_token>` resolution, undefined placeholder → detailed error)
- [X] T022 [P] [US2] Integration test in `tests/integration/auth_test.go` (scenarios using configured/invalid/no-auth named values → substituted headers, expected 401/403, undefined `<NAME>` aborts before request)

### Implementation for User Story 2

- [X] T023 [P] [US2] Implement `internal/auth/auth.go`: AuthConfig as a flat name→literal-value map plus a JSON loader aligned to `contracts/auth-config.schema.json` (FR-004, FR-011)
- [X] T024 [US2] Implement auth-placeholder resolution in `internal/interpolate/interpolate.go`: replace `<NAME>` header placeholders with `AuthConfig` value for `NAME`; undefined → detailed error (FR-009, FR-010) — depends on T023
- [X] T025 [US2] Integrate auth resolution into `internal/engine/engine.go` before httpexec; include resolved header values in the report; support omitted-auth/`INVALID` named values (FR-012)
- [X] T026 [US2] Add auth-config required-input validation in `internal/engine/engine.go` (missing/malformed auth config → `GlobalError` kind `input`, exit 2) (FR-005 auth-config input)
- [X] T027 [US2] Extend `cmd/runner/main.go` with `--auth-config`, `--max-parallelism`, `--timeout` flags; load and parse the auth config per `contracts/cli.md` (FR-004)
- [X] T028 [P] [US2] Implement `cmd/lambda/main.go`: decode `RunRequest` → RunInput, call engine.Run, return RunReport per `contracts/lambda-event.md`; build with `CGO_ENABLED=0` (FR-025, SC-008)

**Checkpoint**: Authenticated runs against a target base URL with named auth values; CLI and Lambda produce identical reports

---

## Phase 5: User Story 3 - Resolve cross-scenario preconditions (Priority: P3)

**Goal**: Build a precondition DAG, validate resolvability and acyclicity before execution, order dependents after producers, capture/inject runtime values, and run independent scenarios concurrently (bounded).

**Independent Test**: A `create` scenario producing `CREATED_NOTE_ID_1` and a dependent `get` consuming it run in order with the captured ID injected; removing the producer fails fast; a producer failure skips/fails dependents per RunnerBehavior.

### Tests for User Story 3 ⚠️ (write first, ensure they FAIL)

- [X] T029 [P] [US3] Unit tests for the planner in `internal/planner/planner_test.go` (DAG build, single-producer validation, unresolved-precondition error, cycle detection, topological levels)
- [X] T030 [P] [US3] Unit tests for runtime-variable interpolation in `internal/interpolate/vars_test.go` (`{VARIABLE}` substitution in path/payload from the state store)
- [X] T031 [P] [US3] Integration test in `tests/integration/preconditions_test.go` (producer→consumer ordering + injection; missing producer fail-fast; producer failure → dependent skipped)

### Implementation for User Story 3

- [X] T032 [P] [US3] Implement `internal/planner/planner.go`: build producer→consumer DAG from parsed preconditions; validate single producer (else `GlobalError` kind `precondition`); detect cycles (Kahn's algorithm → `GlobalError` kind `cycle`); emit `ExecutionPlan` levels (FR-016, FR-019, FR-020)
- [X] T033 [US3] Implement runtime-variable interpolation in `internal/interpolate/interpolate.go`: resolve `{VARIABLE}` tokens in path/payload from RuntimeState (FR-017) — depends on T007
- [X] T034 [US3] Extend `internal/engine/engine.go` to capture produced values (response field/header) into RuntimeState after a producer passes, inject into dependents, and honor RunnerBehavior on producer failure (FR-017, FR-021)
- [X] T035 [US3] Implement the bounded-concurrency scheduler in `internal/engine/engine.go`: execute `ExecutionPlan` level-by-level via a worker pool ≤ `MaxParallelism`, with all shared writes through the RWMutex-guarded state (FR-018, FR-018a)

**Checkpoint**: Stateful create→read→delete chains execute in correct order with bounded concurrency

---

## Phase 6: User Story 4 - Enforce strict template structure with detailed parse errors (Priority: P4)

**Goal**: Validate every file against the strict template and abort the run with a detailed, locatable error on any violation.

**Independent Test**: A conformant file parses; a file missing its H1 (or with malformed scenarios) aborts the run with an error naming the file and the specific rule.

### Tests for User Story 4 ⚠️ (write first, ensure they FAIL)

- [X] T036 [P] [US4] Strict-validation unit tests in `internal/parser/validation_test.go` (missing H1, non-incrementing scenario numbers, missing bold labels, non-JSON header/payload fences → typed `ParseError` with file + section), using malformed fixtures in `tests/testdata/invalid/`
- [X] T037 [P] [US4] Integration test in `tests/integration/parse_errors_test.go` (a malformed file within a folder aborts the run with `GlobalError` kind `parse`, file path, and rule)

### Implementation for User Story 4

- [X] T038 [US4] Add strict template validation to `internal/parser/parser.go`: enforce all format rules and return a typed `ParseError{File, Section, Rule, Message}`; no `panic` (FR-006, FR-008)
- [X] T039 [US4] Aggregate parse failures in `internal/engine/engine.go`: any `ParseError` becomes a `GlobalError` kind `parse` and aborts before execution (exit 2) (FR-008, SC-006)

**Checkpoint**: All template violations fail fast with author-actionable diagnostics

---

## Phase 7: Polish & Cross-Cutting Concerns

**Purpose**: Validation, docs, and hardening across all stories

- [X] T040 [P] Add schema-conformance golden tests in `tests/integration/schema_test.go` validating emitted reports against `contracts/report.schema.json` and sample auth inputs against `contracts/auth-config.schema.json`
- [X] T041 Run `quickstart.md` validations V1–V10 and reconcile any gaps
- [X] T042 [P] Write `README.md` at repo root documenting CLI usage (`contracts/cli.md`) and Lambda usage (`contracts/lambda-event.md`)
- [X] T043 Repair the corrupted fixture `docs/samples/POST-notes.md` (currently contains duplicated/interleaved content) so it parses as a single valid file
- [X] T044 [P] Add a micro-benchmark in `internal/engine/engine_bench_test.go` asserting sub-millisecond per-scenario engine overhead (constitution performance goal)
- [X] T045 Run `go vet ./...`, `gofmt -l .`, and `CGO_ENABLED=0 go build ./...` for both entry points; fix any findings
- [X] T046 [P] Add substitution parser unit coverage in `internal/interpolate/substitution_test.go` for `<string_of_N_characters>` and `<array_of_N_SchemaName_objects>` token parsing (valid + malformed cases)
- [X] T047 Add request-substitution validation in `internal/engine` so malformed/unsupported endpoint or payload placeholders fail fast with `GlobalError` diagnostics before execution; add `internal/engine/resolve_test.go` coverage for both validation helpers and `Run`-level error reporting

---

## Phase 8: Remaining Verification After Placeholder Hardening

**Purpose**: Keep the completed implementation aligned with the updated placeholder catalog and sample scenarios.

- [X] T048 [P] Run full repository validation from repo root (`.`): `go test ./...`, `go vet ./...`, `gofmt -l .`, and `CGO_ENABLED=0 go build ./...`; record any failures before fixing.
- [X] T049 [P] Add assertion coverage for `<string>` and `<datetime>` in `internal/assert/assert_test.go`, because the catalog now treats them as first-class assertion placeholders.
- [X] T050 [P] Add a sample-driven integration test in `tests/integration/placeholders_test.go` that loads `docs/samples/POST-notes.md` and `docs/samples/GET-notes-noteId.md` against `httptest`, proving auth substitution, runtime `{CREATED_NOTE_ID_1}` injection, and typed assertions work together.
- [X] T051 Confirm placeholder behavior remains in sync across `docs/placeholder-catalog.md`, `specs/001-api-test-runner/spec.md`, `internal/interpolate/substitution.go`, and `internal/engine/resolve.go` whenever new placeholder forms are introduced.

---

## Phase 9: Small Change - Add `<number>` Assertion Placeholder

**Purpose**: Add the `<number>` assertion placeholder as a small, body-only enhancement without reopening the broader placeholder design.

- [ ] T052 [P] Add unit coverage in `internal/assert/assert_test.go` proving `<number>` matches JSON numeric response fields and fails for non-numeric values.
- [ ] T053 [P] Add or extend `tests/integration/placeholders_test.go` so an end-to-end run exercises `<number>` in an expected response body.
- [ ] T054 Implement `<number>` support in `internal/assert/assert.go` as a body-only semantic assertion token for JSON numeric values; do not extend header matching or embedded string-pattern behavior.
- [ ] T055 Update `docs/placeholder-catalog.md` and keep `specs/001-api-test-runner/spec.md` aligned with the `<number>` placeholder semantics.
- [ ] T056 Run targeted validation for the small change with the narrowest useful Go test commands covering `internal/assert` and placeholder integration behavior.

---

## Phase 10: Small Change - Add CLI `--dry-run`

**Purpose**: Validate parsing and execution readiness without sending HTTP requests.

- [X] T057 [P] Add dry-run coverage in integration and report-output tests so dependency validation and CLI output are exercised without any network execution.
- [X] T058 Implement `RunInput.DryRun` plus the `--dry-run` CLI flag so the engine stops after parsing, placeholder validation, and precondition planning, returning validation-only results in plan order.
- [X] T059 [P] Extend the structured stdout report schema and related report-output contracts with a `dryRun` indicator so validation-only runs are explicit to automation.
- [X] T060 [P] Update the 001 feature spec, data model, quickstart, CLI contract, and README to document dry-run behavior and expected output.

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies — start immediately
- **Foundational (Phase 2)**: Depends on Setup — BLOCKS all user stories
- **User Stories (Phases 3–6)**: All depend on Foundational. US1 is the MVP. US2 builds on the engine seam (auth/inputs). US3 adds the planner + concurrency. US4 hardens the parser. They share `internal/engine/engine.go`, so engine-touching tasks across stories are sequential, not parallel.
- **Polish (Phase 7)**: Depends on the targeted stories being complete
- **Remaining Verification (Phase 8)**: Depends on placeholder hardening and the completed implementation phases
- **Small Change - `<number>` (Phase 9)**: Depends on Phase 8 and existing placeholder hardening; scoped to assertion behavior, docs/spec alignment, and targeted validation
- **Small Change - `--dry-run` (Phase 10)**: Depends on the completed execution/planning/report-output flows and is scoped to validation-only orchestration, CLI wiring, schemas, and docs

### User Story Dependencies

- **US1 (P1)**: Needs only Foundational. Independently testable (stateless, concrete-header scenarios).
- **US2 (P2)**: Needs Foundational; integrates auth into the US1 execution path. Independently testable via auth fixtures.
- **US3 (P3)**: Needs Foundational; consumes the preconditions parsed in T009 and the state store (T007). Independently testable via producer/consumer fixtures.
- **US4 (P4)**: Needs Foundational; extends the parser. Independently testable via malformed fixtures.

### Key Within-Story Dependencies

- T017 (engine execution) depends on T014, T015, T016
- T024 (auth interpolation) depends on T023; T025/T026 depend on T024/T023
- T033 (var interpolation) depends on T007; T034/T035 depend on T032 and T033
- T039 depends on T038
- T054 depends on T052; T056 depends on T053 and T054; T055 can proceed in parallel with T054 once semantics are fixed
- T058 depends on T057 for coverage and T059/T060 can land alongside it once dry-run output semantics are fixed

---

## Parallel Opportunities

- **Setup**: T003, T004 in parallel.
- **Foundational**: T005, T006, T007 in parallel (different packages); T008 then T009.
- **Within a story**: all `[P]` test tasks first (different files), then `[P]` implementation tasks in separate packages.
- **Cross-story (with capacity)**: after Foundational, US1/US2/US3/US4 can progress in parallel **except** for the shared `internal/engine/engine.go` tasks (T017, T019, T025, T026, T034, T035, T039), which must be serialized.
- **Small `<number>` change**: T052 and T053 can be written in parallel; T054 follows; T055 can land alongside or immediately after T054; T056 finishes the slice.
- **Small `--dry-run` change**: T057 can proceed before T058; T059 and T060 are parallel once the output shape is fixed.

### Parallel Example: User Story 1

```bash
# Tests for US1 together (different files):
Task: "Unit tests for discovery in internal/engine/discovery_test.go"
Task: "Unit tests for httpexec in internal/httpexec/httpexec_test.go"
Task: "Unit tests for assert in internal/assert/assert_test.go"
Task: "Integration test in tests/integration/execute_test.go"

# Then parallel implementation in separate files/packages:
Task: "Implement internal/engine/discovery.go"
Task: "Implement internal/httpexec/httpexec.go"
Task: "Implement cmd/runner/main.go (minimal flags)"
```

---

## Implementation Strategy

### MVP First (User Story 1 only)

1. Phase 1 Setup → 2. Phase 2 Foundational (CRITICAL) → 3. Phase 3 US1 → 4. **STOP & VALIDATE** US1 independently → 5. Demo: run a stateless scenario file and inspect the JSON report.

### Incremental Delivery

1. Setup + Foundational → seam ready
2. US1 → stateless execution + JSON report (MVP)
3. US2 → authenticated, multi-user-type runs + Lambda parity
4. US3 → stateful precondition chains + bounded concurrency
5. US4 → strict template diagnostics
6. Polish → schema/golden tests, docs, benchmarks, fixture repair

### Suggested MVP Scope

**US1 only** — execute well-formed stateless scenarios against a base URL and emit a structured JSON report with an overall outcome.

---

## Notes

- `[P]` = different files, no dependency on incomplete tasks.
- Tests precede implementation within each story (constitution TDD); verify they fail first.
- Keep the compile layer (`internal/parser`, `internal/model`) free of `net/http` imports; the network layer consumes structs only.
- Build both entry points with `CGO_ENABLED=0`; no `panic`-based control flow in parse/execute paths.
- Commit after each task or logical group.
