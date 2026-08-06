# Contract: CSV Summary Report

**Feature**: Report Outputs | **Artifact**: `./reports/<date-time>/<date-time>_summary.csv`

The CSV summary report is a compact, spreadsheet-friendly view of scenario outcomes for runs that complete without global errors. It is not produced when `globalErrors` is non-empty.

## File Rules

* Path format: `./reports/<date-time>/<date-time>_summary.csv`.
* The `<date-time>` portion must match the report directory basename and the detailed JSON report filename prefix.
* The first row is always the header row.
* There is exactly one data row per `RunReport.results[]` entry.
* CSV must be written with standard CSV quoting so commas, quotes, and line breaks in values remain valid.
* Values such as `<string>` must remain readable and must not be URL or HTML escaped beyond CSV quoting requirements.
* String fields must be normalized to printable ASCII characters only. Common smart punctuation such as em dashes must be converted to an ASCII equivalent, for example `—` becomes `-`.

## Columns

| Column | Source | Required | Empty When |
| --- | --- | --- | --- |
| `file` | `ScenarioResult.file` | yes | never |
| `scenario` | `ScenarioResult.scenario` | yes | never |
| `title` | `ScenarioResult.title` | yes | title is absent |
| `status` | `ScenarioResult.status` | yes | never |
| `expectedStatusCode` | `ScenarioResult.expected.statusCode` | yes | expected response is absent or code is zero |
| `actualStatusCode` | `ScenarioResult.actual.statusCode` | yes | actual response is absent or code is zero |
| `diffCount` | `len(ScenarioResult.diffs)` | yes | never; use `0` |
| `transportError` | `ScenarioResult.transportError` | yes | no transport error |
| `skipReason` | `ScenarioResult.skipReason` | yes | scenario was not skipped |

## Header Row

```csv
file,scenario,title,status,expectedStatusCode,actualStatusCode,diffCount,transportError,skipReason
```

## Example

```csv
file,scenario,title,status,expectedStatusCode,actualStatusCode,diffCount,transportError,skipReason
docs/samples/POST-notes.md,1,Happy path - create a top-level note,passed,201,201,0,,
docs/samples/GET-notes-noteId.md,1,Happy path - retrieve an existing note,failed,200,404,1,,
```
