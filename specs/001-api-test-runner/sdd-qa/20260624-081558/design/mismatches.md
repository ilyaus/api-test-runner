---
title: CLI Spec Mismatch Report
run_dir: specs/001-api-test-runner/sdd-qa/20260624-081558
spec: specs/001-api-test-runner/spec.md
cli_contract: specs/001-api-test-runner/contracts/cli.md
---

# CLI Spec Mismatch Report

## Summary

* Total mismatches: 10
* Severity breakdown: 10 Major
* Categories: CliTestability, OutputContract, Semantics, FunctionalCoverage

## MM-013-001

* severity: Major
* fr: FR-013b
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md
* spec_location: specs/001-api-test-runner/spec.md
* category: Semantics
* spec_statement: Assertion placeholders must work both as whole-field expectations and when embedded in larger expected string patterns.
* contract_statement: The CLI contract names the command and output files but does not define embedded placeholder matching semantics for expected strings.
* impact: Reviewers can design a CLI test that passes or fails, but the explicit contract does not tell them what output evidence proves embedded-pattern evaluation is correct.
* recommended_resolution: Add embedded-placeholder semantics to the CLI contract or to a contract artifact referenced from it.
* suggested_test_adjustment: Keep a CLI scenario for embedded placeholders, but treat it as partial coverage until the contract states the rule.

## MM-013-002

* severity: Major
* fr: FR-013c
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/report.schema.json
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: Substitution placeholders, including runtime-generated value tokens, must be resolved before sending a request.
* contract_statement: The run report echoes request method, URL, and headers, but it does not expose request payload content or placeholder-resolution traces.
* impact: Payload-side substitution behavior cannot be fully proven through exit code, stdout, stderr, or output files alone.
* recommended_resolution: Add request payload echo or structured placeholder-resolution diagnostics to the report contract.
* suggested_test_adjustment: Split coverage into CLI-visible URL/header substitutions and non-CLI validation for payload substitutions.

## MM-013-003

* severity: Major
* fr: FR-013d
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/report.schema.json
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: Runtime precondition variables must be substituted consistently in endpoint paths, query strings, headers, and payloads before request execution.
* contract_statement: The report schema can prove resolved URLs and headers, but it has no field for resolved request payloads.
* impact: End-to-end CLI coverage is only partial for payload substitutions driven by runtime values.
* recommended_resolution: Extend the report contract with resolved request body observability or document an alternate CLI-visible artifact.
* suggested_test_adjustment: Keep CLI scenarios for path, query, and header substitutions and add non-CLI coverage for payload substitution.

## MM-013-004

* severity: Major
* fr: FR-013f
* command: api-test-runner
* contract_location: docs/placeholder-catalog.md
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: The runner must parse SchemaName exactly and resolve it by exact, case-sensitive match against OpenAPI component schema names from the scenario Source field.
* contract_statement: The placeholder catalog states parsing rules, but the CLI contract provides no CLI-visible artifact that proves which Source contract and schema name were resolved for a run.
* impact: Schema-resolution correctness is not fully assertable from CLI outputs.
* recommended_resolution: Add structured placeholder-resolution details or schema-resolution diagnostics to the report contract.
* suggested_test_adjustment: Treat successful runs as partial CLI coverage and require non-CLI evidence for exact schema-resolution behavior.

## MM-013-005

* severity: Major
* fr: FR-013g
* command: api-test-runner
* contract_location: docs/placeholder-catalog.md
* spec_location: specs/001-api-test-runner/spec.md
* category: OutputContract
* spec_statement: Invalid N, missing or unknown SchemaName, and materialization failures must report the original token, parsed N, parsed SchemaName, and source file or section.
* contract_statement: The CLI contract exposes only a free-form error detail string for global failures and does not define fields for parsed N, parsed SchemaName, or scenario location.
* impact: Automation cannot assert the required diagnostic detail deterministically.
* recommended_resolution: Define structured placeholder-error fields in the report or compact stdout contract.
* suggested_test_adjustment: Keep one negative CLI scenario, but mark diagnostic completeness as a contract gap.

## MM-014-001

* severity: Major
* fr: FR-014
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/report.schema.json
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: For each scenario, the runner must send the specified HTTP request method, path, query string, headers, and payload to the runtime base URL.
* contract_statement: The report schema exposes method, resolved URL, and headers, but not the actual sent request payload.
* impact: Full request-shape coverage is not provable through CLI artifacts alone.
* recommended_resolution: Add request body echo or payload hash fields to the report contract.
* suggested_test_adjustment: Use CLI scenarios for method, URL, and header evidence; use non-CLI inspection for payload fidelity.

## MM-015-001

* severity: Major
* fr: FR-015a
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md
* spec_location: specs/001-api-test-runner/spec.md
* category: Semantics
* spec_statement: Response body comparison must be semantic and structural, honor placeholder tokens, and ignore extra actual fields.
* contract_statement: The CLI contract states that expected and actual responses are compared, but it does not encode the semantic body-matching rules that define pass versus fail.
* impact: Reviewers cannot derive the intended assertion semantics from the explicit CLI contract alone.
* recommended_resolution: Reference the placeholder catalog and semantic body-match rules directly from the CLI contract or a linked assertion contract.
* suggested_test_adjustment: Maintain a CLI scenario for the behavior and log it as partial contract coverage.

## MM-018-001

* severity: Major
* fr: FR-018a
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: Independent scenarios must run concurrently up to a configurable maximum-parallelism limit, and shared runtime state must be thread-safe.
* contract_statement: The contract exposes a max-parallelism flag but no CLI-visible evidence of achieved concurrency, scheduling, or thread-safety.
* impact: The bounded-concurrency guarantee is not directly testable through documented CLI outputs.
* recommended_resolution: Add optional execution-timeline data or explicit concurrency counters to a report artifact.
* suggested_test_adjustment: Keep CLI flag-validation coverage and move concurrency-proof expectations to non-CLI scenarios.

## MM-021-001

* severity: Major
* fr: FR-021
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md
* spec_location: specs/001-api-test-runner/spec.md
* category: FunctionalCoverage
* spec_statement: When a producing scenario fails at runtime, dependent scenarios must be handled according to the declared missing-value behavior, with a clear reason instead of an invalid request.
* contract_statement: The contract covers unresolved preconditions before execution and skipped results in the report schema, but it does not define the producer-failure path that chooses skip versus fail for dependent scenarios.
* impact: A key stateful-execution branch remains ambiguous for CLI test design.
* recommended_resolution: Add explicit contract language for dependent-scenario outcomes after producer runtime failure.
* suggested_test_adjustment: Keep producer-failure coverage as non-CLI until the contract states the expected per-scenario outcome.

## MM-022-001

* severity: Major
* fr: FR-022
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md, specs/002-report-outputs/contracts/cli-output.schema.json
* spec_location: specs/001-api-test-runner/quickstart.md, specs/001-api-test-runner/spec.md
* category: OutputContract
* spec_statement: The validation guide still expects stdout to validate against report.schema.json for normal runs.
* contract_statement: The CLI contract defines stdout as the compact cli-output.schema.json object and writes the detailed report to files.
* impact: Spec-driven test authors can target the wrong stdout shape unless they reconcile the quickstart with the CLI contract.
* recommended_resolution: Update the quickstart and any acceptance wording so stdout and artifact locations match the explicit CLI contract.
* suggested_test_adjustment: Treat cli-output.schema.json as authoritative for stdout assertions.

## MM-025-001

* severity: Major
* fr: FR-025
* command: api-test-runner
* contract_location: specs/001-api-test-runner/contracts/cli.md
* spec_location: specs/001-api-test-runner/spec.md
* category: CliTestability
* spec_statement: The runner must be deployable and executable as an AWS Lambda function with the same scenario-execution behavior as the CLI.
* contract_statement: The CLI contract documents only local command invocation and its artifacts.
* impact: Lambda parity cannot be triggered or verified through CLI invocation alone.
* recommended_resolution: Keep Lambda parity in a separate contract and cross-link it from the CLI analysis package.
* suggested_test_adjustment: Generate non-CLI parity scenarios instead of forcing CLI-only evidence.
