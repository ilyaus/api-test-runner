---
title: CLI Issues Summary
run_dir: specs/001-api-test-runner/sdd-qa/20260624-081558
---

# CLI Issues Summary

## 1. CLI Contract, Command, Flag, Exit-Code, and Output Issues

### ISSUE-CLI-001

* FRs: FR-013c, FR-013d, FR-014
* Linked ids: MM-013-002, MM-013-003, MM-014-001, OQ-001
* Statement: CLI artifacts do not expose resolved request payloads, so payload substitutions and full request fidelity are only partially testable.
* Evidence: report.schema.json includes request method, URL, and headers, but no request body field.
* Recommended next action: Extend the report contract with request payload observability.

### ISSUE-CLI-002

* FRs: FR-013b, FR-015a
* Linked ids: MM-013-001, MM-015-001, OQ-002
* Statement: Assertion semantics for embedded placeholders and extra-field tolerance are specified in spec text but not in the explicit CLI contract.
* Evidence: cli.md describes comparison outcomes, while semantic matching rules live only in spec prose.
* Recommended next action: Publish an assertion contract and reference it from cli.md.

### ISSUE-CLI-003

* FRs: FR-013f, FR-013g
* Linked ids: MM-013-004, MM-013-005
* Statement: Array placeholder schema-resolution behavior lacks structured CLI-visible diagnostics.
* Evidence: Placeholder rules exist, but the output contract exposes only free-form error detail.
* Recommended next action: Add structured placeholder error fields to stdout or the detailed report.

### ISSUE-CLI-004

* FRs: FR-018a
* Linked ids: MM-018-001, OQ-004
* Statement: The max-parallelism flag is documented, but the contract does not provide evidence that the runner achieved bounded concurrency or thread-safe execution.
* Evidence: No timeline, scheduler, or concurrency fields are present in the stdout or report schemas.
* Recommended next action: Decide whether concurrency remains non-CLI or becomes observable through a report artifact.

### ISSUE-CLI-005

* FRs: FR-021
* Linked ids: MM-021-001, OQ-003
* Statement: The contract does not define dependent-scenario outcomes after a producer fails at runtime.
* Evidence: Pre-execution unresolved-precondition behavior is specified; producer-failure follow-on behavior is not.
* Recommended next action: Document the skip-versus-fail rule for dependent scenarios.

### ISSUE-CLI-006

* FRs: FR-022
* Linked ids: MM-022-001, OQ-005
* Statement: The quickstart and the current CLI contract disagree about the normal-run stdout schema.
* Evidence: quickstart.md expects report.schema.json on stdout; cli.md points stdout to cli-output.schema.json and report files.
* Recommended next action: Update the quickstart to match the contract.

## 2. Requirements Not CLI-Testable

### ISSUE-NONCLI-001

* FRs: FR-025
* Linked ids: MM-025-001, OQ-006
* Statement: Lambda parity is outside the CLI invocation surface.
* Evidence: cli.md documents only the local command entry point.
* Recommended next action: Analyze the Lambda contract in a separate parity package and compare artifacts there.

## 3. Open Decisions Blocking Automation

### ISSUE-OQ-001

* FRs: FR-013c, FR-013d, FR-014
* Linked ids: OQ-001
* Statement: The team needs a contract-level decision for payload observability.
* Evidence: Current CLI artifacts cannot prove payload substitutions.
* Recommended next action: Choose a stable report shape for resolved request bodies or payload hashes.

### ISSUE-OQ-002

* FRs: FR-013b, FR-015a
* Linked ids: OQ-002
* Statement: Assertion semantics need an explicit contract source.
* Evidence: Current rules are split across spec prose and placeholder examples.
* Recommended next action: Publish or reference an assertion contract.

### ISSUE-OQ-003

* FRs: FR-021
* Linked ids: OQ-003
* Statement: Stateful workflow expectations remain ambiguous after producer failure.
* Evidence: No contract text defines the dependent outcome rule.
* Recommended next action: Add the rule before automating producer-failure workflows.

### ISSUE-OQ-004

* FRs: User Story 4
* Linked ids: OQ-007
* Statement: Journey coverage is incomplete for strict template validation.
* Evidence: The generated journey set covers single-file environment validation and recursive discovery with precondition diagnostics, but not malformed-template diagnostics.
* Recommended next action: Add a parse-validation journey scenario under generated-scenarios/cli/journeys/.
