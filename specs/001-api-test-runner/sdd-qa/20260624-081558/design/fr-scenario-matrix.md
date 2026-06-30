---
title: FR Scenario Matrix
run_dir: specs/001-api-test-runner/sdd-qa/20260624-081558
---

# FR Scenario Matrix

| FR | CLI Coverage | CLI Testability | Primary Command | Coverage Evidence | CLI Scenario IDs | Non-CLI Scenario IDs | Journeys | Gaps |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| FR-001 | Covered | CLI-testable | `api-test-runner --scenarios <path> --base-url <url> --auth-config <path>` | `--scenarios` flag accepts a file or directory in cli.md | `CLI-FR-001-001`, `CLI-FR-001-002` | None | us1, journey-single-file-environment-validation | None |
| FR-002 | Covered | CLI-testable | same | Recursive folder discovery is explicit in cli.md and journey docs | `CLI-FR-002-001`, `CLI-FR-002-002` | None | us1, journey-recursive-discovery-and-precondition-diagnostics | None |
| FR-003 | Covered | CLI-testable | same | `--base-url` is required; cli.md says runtime base URL is authoritative | `CLI-FR-003-001`, `CLI-FR-003-002` | None | us1, journey-single-file-environment-validation | None |
| FR-004 | Covered | CLI-testable | same | `--auth-config` required; auth-config.schema.json defines flat string map | `CLI-FR-004-001`, `CLI-FR-004-002` | None | us2, journey-single-file-environment-validation | None |
| FR-005 | Covered | CLI-testable | same | cli.md defines global input errors before execution; exit code `2` | `CLI-FR-005-001`, `CLI-FR-005-002`, `CLI-FR-005-003` | None | us1, us2 | None |
| FR-006 | Covered | CLI-testable | same | Template contract defines required sections; parse failures are global errors | `CLI-FR-006-001`, `CLI-FR-006-002` | None | us4 | None |
| FR-007 | Covered | CLI-testable | same | Template contract supports `Scenario N` blocks; parser errors fail run | `CLI-FR-007-001`, `CLI-FR-007-002` | None | us4 | None |
| FR-008 | Covered | CLI-testable | same | cli.md and report.schema.json define parse global errors with file and detail | `CLI-FR-008-001`, `CLI-FR-008-002` | None | us4 | Journey gap: no generated parse-validation journey |
| FR-009 | Covered | CLI-testable | same | auth-config.schema.json plus report request headers support placeholder substitution evidence | `CLI-FR-009-001`, `CLI-FR-009-002` | None | us2 | None |
| FR-010 | Covered | CLI-testable | same | Missing auth placeholder can be observed as global error before request | `CLI-FR-010-001`, `CLI-FR-010-002` | None | us2 | None |
| FR-011 | Covered | CLI-testable | same | auth-config.schema.json restricts values to strings and describes literal-only v1 behavior | `CLI-FR-011-001`, `CLI-FR-011-002` | None | us2 | None |
| FR-012 | Covered | CLI-testable | same | Negative-auth scenarios remain normal scenario executions with pass/fail report output | `CLI-FR-012-001`, `CLI-FR-012-002` | None | us2 | None |
| FR-013 | Covered | CLI-testable | same | Template keeps placeholders in scenario files; report schema allows full resolved headers in output | `CLI-FR-013-001`, `CLI-FR-013-002` | None | us2 | None |
| FR-013a | Covered | CLI-testable | same | placeholder-catalog.md defines assertion tokens; report pass/fail and diffs are CLI-visible | `CLI-FR-013a-001`, `CLI-FR-013a-002` | None | us1 | None |
| FR-013b | Partially Covered | Partially CLI-testable | same | Spec requires embedded string placeholders; contract lacks explicit matching semantics | `CLI-FR-013b-001` | `NONCLI-FR-013b-001` | us1 | MM-013-001 |
| FR-013c | Partially Covered | Partially CLI-testable | same | URL and header substitutions are visible; payload substitutions are not | `CLI-FR-013c-001`, `CLI-FR-013c-002` | `NONCLI-FR-013c-001` | us1, us2 | MM-013-002 |
| FR-013d | Partially Covered | Partially CLI-testable | same | Runtime value substitutions in URL and headers are visible; payload substitutions are not | `CLI-FR-013d-001`, `CLI-FR-013d-002` | `NONCLI-FR-013d-001` | us3, journey-recursive-discovery-and-precondition-diagnostics | MM-013-003 |
| FR-013e | Covered | CLI-testable | same | Global error detail can carry unsupported or malformed token diagnostics | `CLI-FR-013e-001`, `CLI-FR-013e-002` | None | us1, us2 | Diagnostic shape is free-form |
| FR-013f | Partially Covered | Partially CLI-testable | same | Placeholder catalog defines exact schema-name matching; outputs do not expose resolved source/schema | `CLI-FR-013f-001` | `NONCLI-FR-013f-001` | us1 | MM-013-004 |
| FR-013g | Partially Covered | Partially CLI-testable | same | Negative path can fail, but contract does not structure parsed `N`, `SchemaName`, and location | `CLI-FR-013g-001` | `NONCLI-FR-013g-001` | us1 | MM-013-005 |
| FR-014 | Partially Covered | Partially CLI-testable | same | Method, URL, headers are visible; payload is not | `CLI-FR-014-001`, `CLI-FR-014-002` | `NONCLI-FR-014-001` | us1 | MM-014-001 |
| FR-015 | Covered | CLI-testable | same | report.schema.json contains expected, actual, diffs, and per-scenario status | `CLI-FR-015-001`, `CLI-FR-015-002`, `CLI-FR-015-003` | None | us1 | None |
| FR-015a | Partially Covered | Partially CLI-testable | same | Pass/fail can be observed, but semantic match rules are not encoded in the CLI contract | `CLI-FR-015a-001` | `NONCLI-FR-015a-001` | us1 | MM-015-001 |
| FR-016 | Covered | CLI-testable | same | Template runtime-preconditions section and unresolved-precondition errors are explicit | `CLI-FR-016-001`, `CLI-FR-016-002` | None | us3 | None |
| FR-017 | Covered | CLI-testable | same | Detailed report and journey docs can show producer-derived values used by consumers | `CLI-FR-017-001`, `CLI-FR-017-002` | None | us3, journey-recursive-discovery-and-precondition-diagnostics | None |
| FR-018 | Covered | CLI-testable | same | Successful dependent execution and unresolved-precondition failure are CLI-visible | `CLI-FR-018-001`, `CLI-FR-018-002` | None | us3 | None |
| FR-018a | Partially Covered | Partially CLI-testable | same | Flag is visible and can be validated; achieved concurrency is not visible | `CLI-FR-018a-001`, `CLI-FR-018a-002` | `NONCLI-FR-018a-001` | us3 | MM-018-001 |
| FR-019 | Covered | CLI-testable | same | Global precondition errors are explicit in stdout and exit code `2` | `CLI-FR-019-001`, `CLI-FR-019-002` | None | us3, journey-recursive-discovery-and-precondition-diagnostics | None |
| FR-020 | Covered | CLI-testable | same | report.schema.json defines global error kind `cycle` | `CLI-FR-020-001`, `CLI-FR-020-002` | None | us3 | None |
| FR-021 | Partially Covered | Partially CLI-testable | same | Skipped status exists in report schema, but producer-runtime-failure outcome rules are not explicit | `CLI-FR-021-001` | `NONCLI-FR-021-001` | us3 | MM-021-001 |
| FR-022 | Covered | CLI-testable | same | Detailed JSON report is written for non-global-error runs; global errors remain in stdout | `CLI-FR-022-001`, `CLI-FR-022-002` | None | us1 | Quickstart stdout mismatch: MM-022-001 |
| FR-023 | Covered | CLI-testable | same | cli.md defines success, failure, and global-error exit codes and outcome semantics | `CLI-FR-023-001`, `CLI-FR-023-002`, `CLI-FR-023-003` | None | us1 | None |
| FR-024 | Covered | CLI-testable | same | cli.md is the command-line contract itself | `CLI-FR-024-001` | None | us1 | None |
| FR-025 | Missing | Not CLI-testable | None | No CLI invocation can prove Lambda parity | None | `NONCLI-FR-025-001` | None | MM-025-001 |
