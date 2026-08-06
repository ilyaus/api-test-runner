# Feature Specification: Report Outputs

**Feature Branch**: `002-report-outputs`

**Created**: 2026-06-23

**Status**: Draft

**Input**: User description: "Let's add requirements dedicated to producing reports. We need two types of report: 1. CSV report that provides a basic summary of results. 2. JSON report with all details; it should also remain the CLI's direct JSON output. Reports should be stored in ./reports/&lt;date-time&gt;/&lt;date-time&gt;_summary.csv and ./reports/&lt;date-time&gt;/&lt;date-time&gt;_run.json. Successful non-dry runs include those report paths in the JSON output. Dry runs and error runs should not create report files."

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Persist Run Reports (Priority: P1)

A test runner user executes a scenario set from the CLI and receives durable report files for that run: a detailed JSON report for investigation and a CSV summary for quick review or spreadsheet import.

**Why this priority**: Persisted reports are the core value of this feature. Without durable report files, callers cannot archive, share, or inspect run evidence after command output has disappeared.

**Independent Test**: Run the CLI against a small scenario set and confirm it creates exactly one timestamped report directory containing both the detailed JSON run report and the CSV summary report at the required paths.

**Acceptance Scenarios**:

1. **Given** a completed run with scenario results, **When** report generation finishes, **Then** the runner stores a detailed JSON report at `./reports/&lt;date-time&gt;/&lt;date-time&gt;_run.json`.
2. **Given** the same completed run, **When** report generation finishes, **Then** the runner stores a CSV summary report at `./reports/&lt;date-time&gt;/&lt;date-time&gt;_summary.csv`.
3. **Given** a run with failed or skipped scenarios, **When** report generation finishes, **Then** both report files are still created and reflect the failed or skipped outcomes.
4. **Given** a run has a global error before reports are produced, **When** the CLI exits, **Then** no report files are created and the CLI JSON output identifies the global error for the user.

---

### User Story 2 - Provide Direct CLI JSON Output (Priority: P2)

An automation user invokes the CLI and receives the structured JSON run report on standard output. When report files are produced, that same JSON output includes their paths.

**Why this priority**: CI jobs and scripts need stable, parseable command output. Keeping stdout as the structured run report preserves the existing diagnostic shape while still surfacing persisted artifact locations.

**Independent Test**: Run the CLI and parse standard output as JSON; confirm it remains the structured run report, and that successful non-dry runs also include report paths for the saved JSON and CSV files.

**Acceptance Scenarios**:

1. **Given** a completed run without global errors and without `--dry-run`, **When** the CLI exits, **Then** standard output is the structured JSON run report and includes the report directory, CSV summary report path, and detailed JSON report path.
2. **Given** a run with detailed request, response, or assertion diagnostics, **When** the CLI writes standard output, **Then** those diagnostics remain present in the structured JSON report and are also preserved in the saved JSON report file.
3. **Given** a caller wants to locate reports programmatically, **When** it reads the CLI output for a report-producing run, **Then** it can identify the report directory, CSV summary report path, and detailed JSON report path without scanning logs.
4. **Given** a dry run or a run with a global error, **When** the CLI writes standard output, **Then** it emits the structured JSON report, includes the relevant `dryRun` or error detail, and does not report CSV or JSON report file locations as created artifacts.

---

### User Story 3 - Handle Report Write Failures Clearly (Priority: P3)

A user runs tests in an environment where the reports directory cannot be created or written. The runner reports the write failure clearly so the user can fix permissions or storage issues.

**Why this priority**: Report files become the primary output artifact. If they cannot be written, the user must receive a precise failure instead of silently losing the run evidence.

**Independent Test**: Run the CLI from a location where `./reports` cannot be created or written and confirm the command fails with a structured JSON error that names the report write problem.

**Acceptance Scenarios**:

1. **Given** the runner cannot create `./reports/&lt;date-time&gt;/`, **When** the CLI attempts to save reports, **Then** it exits unsuccessfully and reports the directory creation failure.
2. **Given** the runner can create the report directory but cannot write one of the files, **When** report writing fails, **Then** it exits unsuccessfully and reports which report file could not be written.
3. **Given** report writing fails after scenario execution, **When** the CLI exits, **Then** the command outcome indicates failure caused by report persistence rather than hiding the write error behind scenario results.

---

### Edge Cases

* **Timestamp collision**: Two runs start within the same timestamp value and would target the same report directory; the runner must avoid overwriting existing report files.
* **CSV special characters**: Scenario titles, file paths, errors, or skip reasons contain commas, quotes, line breaks, or non-ASCII punctuation; the CSV report must remain valid and readable using printable ASCII field values.
* **Global errors**: Input, parse, auth, precondition, or other global validation fails; no reports are produced and the CLI JSON report carries the error.
* **Partial report write**: One report file is written successfully and the other fails; the CLI reports the failure and identifies the affected file.
* **Large detailed report**: The detailed JSON report is large due to many scenarios or verbose diagnostics; CLI standard output remains a single parseable JSON document.
* **Sensitive runtime values**: Detailed headers and bodies remain in the structured JSON report according to existing behavior; this feature does not introduce redaction.
* **Reserved characters in report values**: Placeholder text, angle brackets, quotes, and other meaningful characters appear in report values; the runner preserves the readable value text except where CSV or JSON syntax requires standard escaping, and CSV summary string fields are normalized to printable ASCII.

## Requirements *(mandatory)*

### Functional Requirements

* **FR-001**: The runner MUST create a timestamped report directory for each CLI run under `./reports/&lt;date-time&gt;/` relative to the process working directory.
* **FR-002**: The runner MUST use the same `&lt;date-time&gt;` value for the report directory and both report filenames within a single run.
* **FR-003**: The runner MUST write the detailed run report to `./reports/&lt;date-time&gt;/&lt;date-time&gt;_run.json`.
* **FR-004**: When produced, the detailed JSON report MUST contain the same full run details that the CLI currently emits as its detailed report, including summary, scenario results, request and response echoes, assertion differences, and transport errors.
* **FR-005**: The runner MUST write a CSV summary report to `./reports/&lt;date-time&gt;/&lt;date-time&gt;_summary.csv`.
* **FR-006**: The CSV summary report MUST include a header row and one basic summary row per scenario result.
* **FR-007**: Each scenario row in the CSV summary report MUST include, at minimum, source file, scenario number, scenario title, scenario status, expected status code, actual status code when available, assertion difference count, transport error summary, and skip reason.
* **FR-008**: When a run has a global error, no CSV or detailed JSON report files MUST be produced; the error MUST be reported back to the user through the structured CLI JSON report.
* **FR-009**: CSV fields MUST be encoded so commas, quotes, and line breaks in values do not corrupt the CSV structure.
* **FR-009a**: CSV summary string fields MUST contain printable ASCII characters only; common non-ASCII punctuation such as `—` MUST be converted to readable ASCII equivalents.
* **FR-010**: The runner MUST avoid overwriting existing report files if the computed timestamped report path already exists.
* **FR-011**: The CLI MUST write only a single structured JSON run report to standard output after a run.
* **FR-012**: For non-dry runs without global errors, the structured CLI JSON report MUST include report directory path, CSV summary report path, and detailed JSON report path.
* **FR-013**: The structured CLI JSON report MUST preserve the run-report fields already produced by the runner, including per-scenario details when they exist.
* **FR-014**: The CLI MUST preserve the existing success and failure exit behavior for scenario outcomes and validation failures while changing only where detailed report data is emitted.
* **FR-015**: If the runner cannot create the report directory or write either report file, the CLI MUST exit unsuccessfully and return the structured JSON report with a report-persistence error that identifies the failed operation and affected path.
* **FR-016**: Report persistence MUST occur for successful runs, assertion-failed runs, and skipped-scenario runs when no global errors are present.
* **FR-016a**: Report persistence MUST NOT occur for dry runs, even when validation succeeds.
* **FR-017**: For global-error runs, the structured CLI JSON report MUST include overall failure outcome and enough error detail for the user to identify and fix the problem without opening a report file.
* **FR-018**: JSON and CSV report values MUST preserve human-readable text and MUST NOT URL-encode, HTML-escape, or Unicode-escape meaningful characters such as angle brackets unless required by the data format itself; for example, an expected value of `<string>` MUST be written as `<string>`, not `\u003cstring\u003e`. Report string values MUST be normalized to printable ASCII, so values such as `—` are written as `-`. Actual URL values may use normal URL escaping where appropriate.

### Key Entities *(include if feature involves data)*

* **Report Directory**: The timestamped folder under `./reports/` that groups all artifacts from one CLI run.
* **Run ID**: The filesystem-safe date-time stamp generated once for a run and used as the report directory name and filename prefix.
* **Detailed JSON Report**: The full machine-readable run report containing all scenario-level diagnostic details currently emitted by the runner when no global error prevents report creation.
* **CSV Summary Report**: A compact comma-separated report with basic per-scenario results and run-level errors.
* **CLI JSON Output**: The structured JSON run report written to standard output, optionally augmented with report paths when report files are created.
* **Report Write Error**: A failure to create the report directory or write either report file, surfaced as a command failure with path-specific detail.

## Success Criteria *(mandatory)*

### Measurable Outcomes

* **SC-001**: For 100% of CLI runs without global errors where the process can write to `./reports`, exactly one report directory is created for the run and it contains both required report files.
* **SC-002**: For 100% of completed runs with reports, the saved detailed JSON report contains the same scenario result count and outcome as the CLI JSON output.
* **SC-003**: For 100% of runs with scenario results, the CSV summary report contains exactly one data row per scenario result, plus the header row.
* **SC-004**: For 100% of runs with global errors or dry-run validation, no CSV or detailed JSON report file is created and the CLI JSON output includes the relevant error or dry-run detail.
* **SC-005**: Standard output for the CLI remains parseable as a single JSON object for 100% of success, failure, and dry-run runs.
* **SC-006**: Existing automation can still determine command success or failure from the process exit indication without reading either report file.
* **SC-007**: Report write failures identify the affected directory or file path in 100% of tested permission or storage-error cases.
* **SC-008**: For 100% of report values containing placeholders or similar text, saved JSON and CSV reports preserve readable values such as `<string>` without URL-style or HTML-style escaping, except for required format-level escaping.

## Assumptions

* `&lt;date-time&gt;` is the run ID: a filesystem-safe UTC timestamp generated once at run start, using a sortable format such as `YYYYMMDD-HHMMSS`.
* If the timestamped report directory already exists, the runner may add a deterministic suffix or otherwise choose a unique non-overwriting path while still reporting the actual paths used.
* The CSV summary report is intended for quick triage and spreadsheet import, not as a replacement for the detailed JSON diagnostics.
* The detailed JSON report keeps the current v1 behavior for resolved runtime values and headers; redaction is not introduced by this feature.
* The report root is fixed to `./reports` for this feature unless a later requirement adds configurability.
