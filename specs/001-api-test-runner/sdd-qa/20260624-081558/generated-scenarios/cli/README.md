# CLI QA Scenarios

These CLI QA scenarios were generated from specification artifacts only for the API Test Runner feature.

## Inputs Used

* CLI contract: `specs/001-api-test-runner/contracts/cli.md`
* Journey source: `specs/001-api-test-runner/quickstart.md`
* Scenario template: `.specify/extensions/sdd-qa/templates/cli-scenario-template.md`
* Supporting schemas: `specs/001-api-test-runner/contracts/auth-config.schema.json`, `specs/001-api-test-runner/contracts/report.schema.json`, `specs/002-report-outputs/contracts/cli-output.schema.json`

## Generated Files

* `tests/api-test-runner.md`
* `journeys/journey-single-file-environment-validation.md`
* `journeys/journey-recursive-discovery-and-precondition-diagnostics.md`
* `cli-inventory.md`
* `validation-summary.md`

## Scope

The per-command scenarios cover the single documented CLI command, including success, non-global run failure, input-validation failures, and unresolved-precondition handling. The journey scenarios cover quickstart workflows for single-file validation, recursive discovery, and precondition diagnostics.

## Execution Notes

* The CLI requires a reachable REST server backing the scenario endpoints during execution.
* Each scenario assumes the runner executes in an isolated temp working directory and creates only the documented fixture files there.
* Standard output is expected to remain a compact JSON document. Any optional diagnostic logging belongs on stderr.
* No implementation code or live CLI execution was used to derive these expectations.

## Running The Generated Scenarios

Point the CLI scenario runner at this directory's `tests/` and `journeys/` folders, providing `CLI_BIN=bin/api-test-runner` and a REST test environment that satisfies the authored fixtures.
