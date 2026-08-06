---
title: CLI Open Questions
run_dir: specs/001-api-test-runner/sdd-qa/20260624-081558
---

# CLI Open Questions

## OQ-001

* FRs: FR-013c, FR-013d, FR-014
* Blocking issue: The report contract does not expose resolved request payloads.
* Why it blocks automation: Payload-side substitutions and request-fidelity assertions cannot be automated from CLI artifacts alone.
* Needed decision: Add a request-body field, a payload hash, or a dedicated placeholder-resolution artifact to the CLI contract.

## OQ-002

* FRs: FR-013b, FR-015a
* Blocking issue: Semantic assertion behavior is described in the feature spec but not encoded in the CLI contract.
* Why it blocks automation: Designers can author examples, but they cannot point to an authoritative CLI contract statement for embedded placeholders and extra-field tolerance.
* Needed decision: Create an assertion contract or link the placeholder and semantic-match rules directly from the CLI contract.

## OQ-003

* FRs: FR-021
* Blocking issue: The producer-runtime-failure branch does not say when dependents are skipped versus failed.
* Why it blocks automation: Scenario expectations for stateful workflows remain ambiguous.
* Needed decision: Document the deterministic rule that maps runner behavior values and producer failure modes to per-scenario outcomes.

## OQ-004

* FRs: FR-018a
* Blocking issue: The contract has a max-parallelism flag but no observability for achieved concurrency or shared-state safety.
* Why it blocks automation: A CLI-only test cannot prove bounded concurrency or thread-safety.
* Needed decision: Add execution timeline, worker-count, or scheduler summary data to a contract artifact, or accept non-CLI verification only.

## OQ-005

* FRs: FR-022
* Blocking issue: The quickstart still validates stdout against report.schema.json while the CLI contract defines compact stdout.
* Why it blocks automation: Different spec artifacts drive different assertions for the same command.
* Needed decision: Normalize the quickstart so stdout and report-file expectations match the current contract.

## OQ-006

* FRs: FR-025
* Blocking issue: Lambda parity is a feature requirement but not part of the CLI contract surface.
* Why it blocks automation: The CLI analysis cannot show how equivalent behavior is compared across entry points.
* Needed decision: Point this QA package at a Lambda contract or explicitly exclude Lambda parity from CLI-only automation.

## OQ-007

* FRs: User Story 4
* Blocking issue: The generated journey scenarios do not include an end-to-end parse-validation workflow.
* Why it blocks automation: Journey coverage is incomplete for strict template validation.
* Needed decision: Add a journey scenario that exercises a malformed Markdown file and the expected global parse error.
