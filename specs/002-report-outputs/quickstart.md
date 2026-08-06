# Quickstart & Validation Guide: Report Outputs

**Feature**: Report Outputs | **Date**: 2026-06-23 | **Plan**: [plan.md](./plan.md)

This guide validates the report-output behavior end to end. It references the [data model](./data-model.md) and [contracts](./contracts/) rather than restating implementation details.

## Prerequisites

* Go 1.26.4 or compatible Go 1.21+ toolchain.
* Writable current working directory.
* Valid scenario fixture and auth config.
* CLI binary built with `CGO_ENABLED=0`.

## Build

```bash
CGO_ENABLED=0 go build -o bin/api-test-runner ./cmd/runner
```

## V1 - Successful Or Scenario-Failed Run Creates Reports

Run a scenario set that executes without global errors.

```bash
rm -rf reports
bin/api-test-runner \
  --scenarios docs/samples \
  --base-url http://localhost:8080 \
  --auth-config .local/auth.config.json > cli-output.json
```

**Expected**:

* `cli-output.json` is the structured JSON run report matching [`../001-api-test-runner/contracts/report.schema.json`](../001-api-test-runner/contracts/report.schema.json).
* `cli-output.json` includes `reportDirectory`, `summaryCsvPath`, and `detailedJsonPath`.
* Both report files exist at the reported paths.
* The detailed JSON report contains the same structured report content as stdout.
* The CLI exit code remains `0` when all executed scenarios pass, or `1` when one or more scenarios fail.
* No additional generated temporary files are expected beyond `cli-output.json` and the `reports/` directory used by these validation steps.

## V2 - CSV Summary Shape

Inspect the generated CSV summary report.

```bash
csv_path=$(jq -r '.summaryCsvPath' cli-output.json)
head -n 2 "$csv_path"
```

**Expected**:

* The header is exactly the column set documented in [summary-csv.md](./contracts/summary-csv.md).
* There is one data row per scenario result.
* Commas, quotes, and line breaks in fields are valid CSV.

## V3 - Detailed JSON Preserves Readable Values

Inspect the detailed JSON report for placeholder-like values.

```bash
json_path=$(jq -r '.detailedJsonPath' cli-output.json)
rg '\\u003c|\\u003e' "$json_path"
```

**Expected**:

* The search finds no escaped angle brackets such as `\u003cstring\u003e`.
* Values that are logically `<string>`, `<uuid>`, or similar remain readable in the JSON as `<string>`, `<uuid>`, and so on.
* Actual URL values may still contain normal URL escaping.

## V4 - CLI Stdout Is The Structured Report

Check that standard output remains the structured report and includes detailed scenario diagnostics when a run executed scenarios.

```bash
jq 'keys' cli-output.json
jq '.results[0] | keys' cli-output.json
```

**Expected**:

* The keys include `summary`, `results`, and the report-path fields.
* The second command includes scenario-level fields such as `status` and, when available, request/response detail keys.

## V5 - Global Error Produces No Reports

Run with a known invalid input, such as an empty base URL or missing scenarios path.

```bash
rm -rf reports
set +e
bin/api-test-runner \
  --scenarios docs/samples \
  --base-url '' \
  --auth-config .local/auth.config.json > cli-global-error.json
exit_code=$?
set -e
find reports -type f 2>/dev/null
printf 'exit=%s\n' "$exit_code"
```

**Expected**:

* Exit code is `2`.
* No CSV or detailed JSON report files are produced.
* `cli-global-error.json` is the structured JSON report with `outcome: "failure"` and `globalErrors[]` detail.
* Report paths are absent from the stdout report.

## V6 - Report Write Failure Is Explicit

Run from a temporary working directory where `./reports` cannot be created or written.

```bash
# Example setup varies by OS and filesystem permissions.
# The validation target is the CLI output shape, not a specific chmod recipe.
```

**Expected**:

* Exit code is `2`.
* CLI stdout is the structured JSON report with `reportError.operation`, `reportError.path`, and `reportError.detail`.
* The affected path identifies the directory or report file that failed.

## Automated Validation Commands

```bash
go test ./...
go vet ./...
CGO_ENABLED=0 go build ./...
```

## Done-When Checklist

* [ ] Non-global-error CLI runs create exactly one report directory with both files.
* [ ] Global-error and dry-run CLI runs create no report files and return structured JSON output.
* [ ] CSV rows match the summary contract and are valid CSV.
* [ ] Detailed JSON validates against the existing detailed report schema.
* [ ] JSON output preserves values like `<string>` rather than `\u003cstring\u003e`.
* [ ] CLI stdout remains the structured run report and preserves existing exit-code behavior.
