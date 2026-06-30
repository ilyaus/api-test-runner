# Contract: Detailed JSON Report

**Feature**: Report Outputs | **Artifact**: `./reports/<date-time>/<date-time>_run.json`

The detailed JSON report is the full `RunReport` payload persisted as a file for runs that complete without global errors and are not dry runs.

## File Rules

* Path format: `./reports/<date-time>/<date-time>_run.json`.
* The `<date-time>` portion must match the report directory basename and CSV summary report filename prefix.
* The file is not produced when `globalErrors` is non-empty or `dryRun` is `true`.
* The JSON object must conform to the existing detailed report schema at `../001-api-test-runner/contracts/report.schema.json` until that schema is versioned or moved.
* The JSON encoder must preserve readable characters such as `<` and `>` in string values. For example, assertion values must appear as `<string>`, not `\u003cstring\u003e`.
* String values must be normalized to printable ASCII characters only. Common smart punctuation such as em dashes must be converted to an ASCII equivalent, for example `—` becomes `-`.
* Actual URL values may contain normal URL escaping where appropriate.

## Required Content

The persisted file includes the existing detailed report fields:

* `outcome`
* `baseUrl` when available
* `summary`
* `results`
* `reportDirectory`, `summaryCsvPath`, and `detailedJsonPath` when the file was successfully produced
* scenario request, expected response, actual response, assertion diffs, skip reasons, and transport errors represented by `RunReport`

Global-error and dry-run runs are represented by stdout JSON only and do not create this file.

## Encoding Example

```json
{
  "kind": "body",
  "path": "createdBy",
  "expected": "<string>",
  "actual": "123"
}
```
