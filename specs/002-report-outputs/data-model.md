# Phase 1 Data Model: Report Outputs

**Feature**: Report Outputs | **Date**: 2026-06-23 | **Plan**: [plan.md](./plan.md)

Entities extend the existing `report.RunReport` model without changing scenario execution semantics.

## Entity Overview

```text
RunReport ──serialized──▶ DetailedJsonReport
RunReport ──summarized──▶ CsvSummaryReport ──*── CsvSummaryRow
RunReport ──stdout──▶ CliJsonOutput
ReportArtifacts ──paths──▶ ReportDirectory + CSV path + JSON path
ReportWriteError ──reported──▶ CliJsonOutput
```

## Entities

### ReportArtifacts

The set of filesystem paths created for one non-global-error CLI run.

| Field | Type | Notes |
| --- | --- | --- |
| `RunID` | string | Filesystem-safe UTC date-time stamp generated once for the run. |
| `Directory` | string | `./reports/<run-id>` relative to the process working directory. |
| `SummaryCSVPath` | string | `./reports/<run-id>/<run-id>_summary.csv`. |
| `DetailedJSONPath` | string | `./reports/<run-id>/<run-id>_run.json`. |

**Validation rules**:

* `RunID` is generated once per CLI run and reused for the directory and both filenames.
* Existing report files must not be overwritten.
* `Directory` must be created before writing either report file.

### DetailedJsonReport

The persisted detailed JSON artifact for a non-global-error run.

| Field | Type | Notes |
| --- | --- | --- |
| `Content` | `report.RunReport` | Existing detailed report model. |
| `Path` | string | `ReportArtifacts.DetailedJSONPath`. |

**Validation rules**:

* Must include the same scenario-level details currently represented by `report.RunReport`.
* Must not be written when `RunReport.GlobalErrors` is non-empty.
* JSON encoding must preserve readable values such as `<string>` by disabling HTML escaping.

### CsvSummaryReport

The persisted CSV summary artifact for a non-global-error run.

| Field | Type | Notes |
| --- | --- | --- |
| `Header` | []string | Fixed ordered column names. |
| `Rows` | []CsvSummaryRow | One row per scenario result. |
| `Path` | string | `ReportArtifacts.SummaryCSVPath`. |

**Validation rules**:

* Must include a header row.
* Must include exactly one data row per scenario result.
* Must not be written when `RunReport.GlobalErrors` is non-empty.
* CSV encoding must preserve values while correctly quoting commas, quotes, and line breaks.

### CsvSummaryRow

One basic summary row derived from a `report.ScenarioResult`.

| Field | Type | Notes |
| --- | --- | --- |
| `File` | string | Source scenario file path. |
| `Scenario` | int | Scenario number. |
| `Title` | string | Scenario title. |
| `Status` | string | `passed`, `failed`, or `skipped`. |
| `ExpectedStatusCode` | int | Expected status code when present. |
| `ActualStatusCode` | int | Actual status code when present. |
| `DiffCount` | int | Number of assertion differences. |
| `TransportError` | string | Transport/runtime error summary when present. |
| `SkipReason` | string | Skip reason when present. |

**Validation rules**:

* Missing actual or expected status code is represented as an empty CSV field.
* Values must remain readable and must not be URL, HTML, or Unicode escaped beyond CSV syntax requirements.

### CliJsonOutput

The structured JSON run report written to CLI stdout.

| Field | Type | Notes |
| --- | --- | --- |
| `Outcome` | string | `success` or `failure`. |
| `Summary` | object | Total, passed, failed, skipped counts. |
| `ReportDirectory` | string | Present for non-global-error runs with report artifacts. |
| `SummaryCSVPath` | string | Present for non-global-error runs with report artifacts. |
| `DetailedJSONPath` | string | Present for non-global-error runs with report artifacts. |
| `GlobalErrors` | []report.GlobalError | Present for global-error runs. |
| `ReportError` | ReportWriteError | Present when report persistence fails. |
| `DryRun` | bool | Present and true for validation-only dry runs. |

**Validation rules**:

* Must be valid JSON for all CLI exits.
* Must preserve the structured `RunReport` content produced by the engine.
* For global-error runs, dry runs, and report-write failures, report artifact paths are absent or empty and no report files are created.

### ReportWriteError

A failure while creating the report directory or writing a report file.

| Field | Type | Notes |
| --- | --- | --- |
| `Operation` | string | `create_directory`, `write_csv`, or `write_json`. |
| `Path` | string | Directory or file path that failed. |
| `Detail` | string | Wrapped filesystem error message. |

**Validation rules**:

* Must identify the affected path.
* Must cause CLI exit code 2 because artifact persistence failed.

## State Transitions

```text
Engine Run Complete
├── GlobalErrors present ──▶ Emit CliJsonOutput with GlobalErrors ──▶ Exit 2
├── DryRun ──▶ Emit CliJsonOutput with DryRun=true ──▶ Exit 0
└── No GlobalErrors and not DryRun
    ├── Create ReportArtifacts directory
    ├── Write DetailedJsonReport
    ├── Write CsvSummaryReport
    ├── Emit CliJsonOutput with artifact paths
    └── Exit 0 or 1 based on run outcome
```

Report write failure can occur during directory creation, JSON write, or CSV write. Any such failure emits the structured CLI JSON report with `ReportError` and exits unsuccessfully.
