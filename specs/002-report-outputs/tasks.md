# Tasks: Report Outputs

**Input**: Design documents from `/specs/002-report-outputs/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/, quickstart.md

**Tests**: INCLUDED. The project constitution mandates a Test-Driven Foundation, and the plan requires unit and integration coverage for path generation, CSV output, JSON escaping, structured CLI output, dry-run/global-error behavior, and report write failures.

**Organization**: Tasks are grouped by user story (US1-US3) to enable independent implementation and testing.

## Format: `[ID] [P?] [Story?] Description`

* **[P]**: Can run in parallel (different files, no dependencies on incomplete tasks)
* **[Story]**: User story the task belongs to (US1-US3); omitted for Setup/Foundational/Polish

## Path Conventions

Single Go project (per plan.md): `cmd/` entry points, `internal/` layered packages, and `tests/` integration tests. Report-output helpers live under `internal/report/`; CLI adapter changes live in `cmd/runner/main.go`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Prepare report artifact paths and test locations before behavior changes.

* [X] T001 Add `reports/` to `.gitignore` so generated local report artifacts are not committed.
* [X] T002 Create report output implementation skeleton in `internal/report/output.go` with package-level placeholders for artifact path and writer helpers.
* [X] T003 [P] Create report output test skeleton in `internal/report/output_test.go` for unit coverage of paths, CSV, JSON, and stdout-report helpers.
* [X] T004 [P] Create CLI report integration test skeleton in `tests/integration/report_outputs_test.go` for end-to-end artifact and stdout checks.
* [X] T005 [P] Create CLI adapter unit test skeleton in `cmd/runner/main_test.go` for exit-code and report-write-error cases.

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Shared report-output models and helpers that all user stories depend on.

**CRITICAL**: No user story implementation should begin until this phase is complete.

* [X] T006 [P] Define `ReportArtifacts` and `ReportWriteError` types plus any `RunReport` path/error extensions needed in `internal/report/output.go` per `specs/002-report-outputs/data-model.md`.
* [X] T007 [P] Add unit tests for timestamp-based artifact path construction in `internal/report/output_test.go`.
* [X] T008 Implement artifact path planning and collision-safe report directory creation in `internal/report/output.go`.
* [X] T009 [P] Add unit tests for structured CLI/stdout report decoration for success, global error, dry run, and report-write error cases in `internal/report/output_test.go`.
* [X] T010 Implement stdout report decoration helpers in `internal/report/output.go` matching the structured report contract.
* [X] T011 [P] Add unit tests proving JSON encoding preserves `<string>` and does not emit `\u003c` or `\u003e` in `internal/report/output_test.go`.
* [X] T012 Implement shared JSON encoding helper with `SetEscapeHTML(false)` in `internal/report/output.go`.

**Checkpoint**: Report-output data types, path planning, and shared encoding helpers are ready for user stories.

---

## Phase 3: User Story 1 - Persist Run Reports (Priority: P1) MVP

**Goal**: For non-global-error CLI runs, create one timestamped report directory with detailed JSON and CSV summary artifacts.

**Independent Test**: Run the CLI against a scenario set without global errors and confirm the reported directory contains `<date-time>_run.json` and `<date-time>_summary.csv` with expected content.

### Tests for User Story 1

* [X] T013 [P] [US1] Add detailed JSON writer unit test in `internal/report/output_test.go` verifying a `report.RunReport` is written to `<date-time>_run.json` with readable `<string>` values.
* [X] T014 [P] [US1] Add CSV summary writer unit test in `internal/report/output_test.go` verifying the exact header and one row per `ScenarioResult` per `specs/002-report-outputs/contracts/summary-csv.md`.
* [X] T015 [P] [US1] Add CSV special-character unit test in `internal/report/output_test.go` for commas, quotes, and line breaks in scenario title, file, transport error, and skip reason values.
* [X] T016 [P] [US1] Add CLI integration tests in `tests/integration/report_outputs_test.go` proving scenario-failed and skipped-scenario non-global-error runs create both report files and preserve exit behavior.

### Implementation for User Story 1

* [X] T017 [US1] Implement detailed JSON report writer in `internal/report/output.go` using the shared non-HTML-escaping JSON helper.
* [X] T018 [US1] Implement CSV summary row mapping and writer in `internal/report/output.go` using `encoding/csv`.
* [X] T019 [US1] Implement artifact writer orchestration in `internal/report/output.go` to create the report directory and write both files for non-global-error reports.
* [X] T020 [US1] Update `cmd/runner/main.go` to call report artifact writing after `engine.Run` when `RunReport.GlobalErrors` is empty.
* [X] T021 [US1] Ensure artifact paths returned by `cmd/runner/main.go` are relative `reports/<run-id>/...` paths matching `specs/002-report-outputs/contracts/detailed-json.md` and `specs/002-report-outputs/contracts/summary-csv.md`.

**Checkpoint**: US1 can persist detailed JSON and CSV summary report files for completed scenario-result runs.

---

## Phase 4: User Story 2 - Provide Structured CLI Output (Priority: P2)

**Goal**: Keep stdout as the structured JSON run report while adding report locations for report-producing runs.

**Independent Test**: Run the CLI, parse stdout as JSON, and confirm it remains the structured run report while successful non-dry runs also expose artifact paths.

### Tests for User Story 2

* [X] T022 [P] [US2] Add stdout schema and report consistency integration test in `tests/integration/report_outputs_test.go` validating CLI output against the structured report schema and comparing stdout summary/outcome with the saved detailed JSON report.
* [X] T023 [P] [US2] Add CLI stdout integration test in `tests/integration/report_outputs_test.go` proving stdout retains `results` while successful report-producing runs also include report paths.
* [X] T024 [P] [US2] Add CLI stdout readable-value test in `cmd/runner/main_test.go` proving structured JSON output does not HTML-escape angle brackets when global error details contain `<string>`.

### Implementation for User Story 2

* [X] T025 [US2] Update `cmd/runner/main.go` `emit` flow so stdout remains `report.RunReport`, augmented with report paths only when report artifacts are successfully created.
* [X] T026 [US2] Preserve existing CLI exit-code semantics in `cmd/runner/main.go`: code 0 for success, 1 for scenario failure, 2 for global/report persistence failures.
* [X] T027 [US2] Ensure `cmd/runner/main.go` uses non-HTML-escaping JSON encoding for structured stdout.
* [X] T028 [US2] Keep stdout and the saved JSON artifact aligned as the same structured report shape for successful non-dry runs.

**Checkpoint**: US2 provides structured parseable CLI JSON while successful non-dry runs also surface artifact paths.

---

## Phase 5: User Story 3 - Handle Report Write Failures Clearly (Priority: P3)

**Goal**: Global-error and dry-run runs create no reports, and report persistence failures return structured path-specific error output.

**Independent Test**: Run the CLI with invalid input, with `--dry-run`, and with an unwritable `./reports` target; confirm no report files for global errors or dry runs and clear structured JSON for write failures.

### Tests for User Story 3

* [X] T029 [P] [US3] Add global-error and dry-run unit coverage in `internal/report/output_test.go` proving stdout reports omit report artifact paths when files are not created.
* [X] T030 [P] [US3] Add global-error and dry-run CLI integration test in `tests/integration/report_outputs_test.go` proving invalid input exits 2, dry run exits 0, and neither creates files under `reports/`.
* [X] T031 [P] [US3] Add report directory creation failure test in `cmd/runner/main_test.go` using a temp working directory with a blocking `reports` file.
* [X] T032 [P] [US3] Add partial report write failure unit test in `internal/report/output_test.go` proving `ReportWriteError` includes operation and path for `write_csv` or `write_json`.

### Implementation for User Story 3

* [X] T033 [US3] Update `cmd/runner/main.go` to skip artifact creation whenever `RunReport.GlobalErrors` is non-empty or `RunReport.DryRun` is true and emit structured stdout output.
* [X] T034 [US3] Implement report write error wrapping in `internal/report/output.go` with operations `create_directory`, `write_csv`, and `write_json`.
* [X] T035 [US3] Update `cmd/runner/main.go` to emit structured `reportError` output and exit 2 when report persistence fails.
* [X] T036 [US3] Ensure `cmd/runner/main.go` omits all report paths on global-error, dry-run, and report-write-error output.

**Checkpoint**: US3 clearly handles global errors and filesystem failures without losing diagnostic clarity.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Documentation, validation, and consistency across the report-output feature.

* [X] T037 [P] Update CLI usage and output documentation in `README.md` to describe structured stdout JSON and generated report files.
* [X] T038 [P] Update existing CLI contract documentation in `specs/001-api-test-runner/contracts/cli.md` to note that the report-output feature keeps stdout as the structured run report while adding artifact paths for successful non-dry runs.
* [X] T039 [P] Add `reports/` cleanup guidance to `specs/002-report-outputs/quickstart.md` if implementation uses additional generated temporary files.
* [X] T040 Validate `specs/002-report-outputs/quickstart.md` V1-V6 manually or via automated integration coverage and record any implementation gaps in `specs/002-report-outputs/tasks.md`.
* [X] T041 Run `go test ./...`, `go vet ./...`, `gofmt -l .`, and `CGO_ENABLED=0 go build ./...` from repository root; fix only report-output related failures.
* [X] T042 Validate the structured stdout report schema and confirm generated CLI stdout conforms in `tests/integration/report_outputs_test.go`.

---

## Dependencies & Execution Order

### Phase Dependencies

* **Setup (Phase 1)**: No dependencies; start immediately.
* **Foundational (Phase 2)**: Depends on Setup; blocks all user story work.
* **US1 Persist Reports (Phase 3)**: Depends on Foundational; MVP for durable artifacts.
* **US2 Structured CLI Output (Phase 4)**: Depends on US1 artifact paths/writers and Foundational stdout-report types.
* **US3 Error Handling (Phase 5)**: Depends on Foundational and touches the same CLI emit path as US2, so serialize `cmd/runner/main.go` edits with US2.
* **Polish (Phase 6)**: Depends on desired stories being complete.

### User Story Dependencies

* **US1 (P1)**: Needs Foundational only. Independently testable by verifying report files for non-global-error runs.
* **US2 (P2)**: Needs US1 artifact path output so stdout can report created file locations. Independently testable by parsing structured stdout and saved JSON.
* **US3 (P3)**: Needs Foundational output/error types and shares CLI emission code with US2. Independently testable with invalid input and write-failure setups.

### Key Within-Story Dependencies

* T017 depends on T011 and T013.
* T018 depends on T014 and T015.
* T019 depends on T008, T017, and T018.
* T020 depends on T019.
* T025 depends on T010 and T020.
* T033 depends on T029 and T030.
* T035 depends on T031, T032, and T034.

---

## Parallel Opportunities

* **Setup**: T003, T004, and T005 can run in parallel after T002.
* **Foundational**: T006, T007, T009, and T011 are in different concerns/files and can run in parallel; T008, T010, and T012 then implement those tests.
* **US1**: T013, T014, T015, and T016 can be written in parallel; T017 and T018 can be implemented in parallel after their tests; T019/T020 serialize artifact orchestration and CLI integration.
* **US2**: T022, T023, and T024 can be written in parallel; T025-T028 touch `cmd/runner/main.go` and should be serialized.
* **US3**: T029-T032 can be written in parallel; T033 and T035 both touch `cmd/runner/main.go` and should be serialized.
* **Polish**: T037, T038, and T042 can run in parallel with documentation/schema validation capacity.

### Parallel Example: User Story 1

```bash
Task: "Add detailed JSON writer unit test in internal/report/output_test.go"
Task: "Add CSV summary writer unit test in internal/report/output_test.go"
Task: "Add CSV special-character unit test in internal/report/output_test.go"
Task: "Add CLI integration test in tests/integration/report_outputs_test.go"
```

### Parallel Example: User Story 2

```bash
Task: "Add stdout schema and report consistency integration test in tests/integration/report_outputs_test.go"
Task: "Add CLI stdout structured-report integration test in tests/integration/report_outputs_test.go"
Task: "Add CLI stdout readable-value test in cmd/runner/main_test.go"
```

### Parallel Example: User Story 3

```bash
Task: "Add global-error unit test in internal/report/output_test.go"
Task: "Add global-error CLI integration test in tests/integration/report_outputs_test.go"
Task: "Add report directory creation failure test in cmd/runner/main_test.go"
Task: "Add partial report write failure unit test in internal/report/output_test.go"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1 Setup.
2. Complete Phase 2 Foundational output types, path planning, and encoding helpers.
3. Complete Phase 3 US1 report artifact persistence.
4. Stop and validate: CLI run without global errors creates detailed JSON and CSV files in `reports/<run-id>/`.

### Incremental Delivery

1. Setup + Foundational: shared output model, path planning, JSON encoding helpers.
2. US1: durable detailed JSON and CSV report files for completed runs.
3. US2: structured CLI stdout with report locations for successful non-dry runs.
4. US3: no reports for global errors/dry runs and explicit report-write failure output.
5. Polish: docs, quickstart validation, full build/test/vet pass.

### Suggested MVP Scope

US1 only: persist detailed JSON and CSV summary report files for non-global-error CLI runs while preserving current detailed report structure in the JSON artifact.

---

## Notes

* `[P]` tasks use different files or can be implemented without depending on incomplete tasks.
* Tests precede implementation within each story per the constitution.
* Keep `internal/parser` and `internal/httpexec` untouched unless a report-output test exposes an existing bug.
* Keep `engine.Run` as the detailed `report.RunReport` producer; report file persistence belongs in `internal/report` helpers and `cmd/runner`.
* Do not create report files for global-error runs.
* Use `encoding/json.Encoder.SetEscapeHTML(false)` wherever report values or structured CLI output must preserve `<string>`-style text.
* Quickstart V1-V6 validation is covered by unit/integration tests and required validation commands; no implementation gaps remain recorded for this feature.
