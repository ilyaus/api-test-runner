# Validation Summary

This scenario set was generated from specification artifacts only:

* `specs/001-api-test-runner/contracts/cli.md`
* `specs/001-api-test-runner/contracts/auth-config.schema.json`
* `specs/001-api-test-runner/contracts/report.schema.json`
* `specs/002-report-outputs/contracts/cli-output.schema.json`
* `specs/001-api-test-runner/spec.md`
* `specs/001-api-test-runner/quickstart.md`
* `docs/placeholder-catalog.md`
* `.specify/extensions/sdd-qa/templates/cli-scenario-template.md`

## Coverage

| Generated file | Coverage |
| --- | --- |
| `tests/api-test-runner.md` | Happy-path success, recursive discovery, run-completes-with-failures exit `1`, authoritative runtime base URL, missing required flag, malformed auth config, invalid timeout, invalid `--max-parallelism`, unresolved precondition |
| `journeys/journey-single-file-environment-validation.md` | Quickstart V1 and V5 workflow: single-file success and re-running the same authored scenario against a different runtime base URL |
| `journeys/journey-recursive-discovery-and-precondition-diagnostics.md` | Quickstart V6 and V7 workflow: recursive stateful execution and unresolved-precondition diagnostics |

## Runtime Dependency Map

| Producer | Produced Value | Consuming Scenario / Step | Cleanup Owner |
| --- | --- | --- | --- |
| Fixture setup | `./auth.json` valid auth config | Per-command Scenarios 1, 2, 3, 6, 7, 8; Journey 1 Steps 1-2; Journey 2 Steps 1-2 | Scenario runner temp working directory cleanup |
| Fixture setup | `./fixtures/passing-single.md` valid single-file scenario | Per-command Scenarios 1, 3, 4, 5, 6, 7; Journey 1 Steps 1-2 | Scenario runner temp working directory cleanup |
| Fixture setup | `./fixtures/mixed/` recursive pass/fail scenario directory | Per-command Scenario 2 | Scenario runner temp working directory cleanup |
| Fixture setup | `./fixtures/stateful/` producer-plus-consumer directory | Journey 2 Step 1 | Scenario runner temp working directory cleanup |
| Fixture setup | `./fixtures/consumer-only/` unresolved-precondition directory | Per-command Scenario 8; Journey 2 Step 2 | Scenario runner temp working directory cleanup |
| `api-test-runner` | `reports/<datetime>/<datetime>_run.json` detailed report artifact | Assertions in Per-command Scenarios 1-3 and Journey 1 Steps 1-2, Journey 2 Step 1 | Scenario runner temp working directory cleanup |
| `api-test-runner` | `reports/<datetime>/<datetime>_summary.csv` CSV summary artifact | Assertions in Per-command Scenarios 1-3 and Journey 1 Steps 1-2, Journey 2 Step 1 | Scenario runner temp working directory cleanup |

## Journey Coverage

| Journey source | Generated scenario | Notes |
| --- | --- | --- |
| `specs/001-api-test-runner/quickstart.md` V1, V5 | `journeys/journey-single-file-environment-validation.md` | Covers successful single-file execution plus authoritative runtime base URL behavior |
| `specs/001-api-test-runner/quickstart.md` V6, V7 | `journeys/journey-recursive-discovery-and-precondition-diagnostics.md` | Covers recursive stateful execution plus unresolved-precondition failure |

## Limitations

* The environment available to this agent did not include a shell-execution tool, so `.specify/scripts/bash/check-prerequisites.sh --json --require-tasks --include-tasks` could not be run. The explicit user inputs and the provided specification paths were used instead.
* The CLI contract documents a single top-level command with no subcommands or report-consuming follow-up commands. Generated journeys therefore model realistic QA workflows as repeated `api-test-runner` invocations with shared setup fixtures, rather than command-to-command artifact handoff.
* Existing sample scenario documents under `docs/samples/` were not read because generation was restricted to specification artifacts. Fixture contents in the generated scenarios are described contract-first so the runner can create them safely at runtime.
