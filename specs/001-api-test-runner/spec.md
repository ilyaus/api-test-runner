# Feature Specification: API Test Runner

**Feature Branch**: `001-api-test-runner`

**Created**: 2026-06-21

**Status**: Draft

**Input**: User description: "Lightweight Go application/service that executes test scenarios against REST API endpoints. Runs as a CLI and deploys to AWS Lambda. Scenarios are provided in Markdown following a predefined template; a file may include multiple scenarios. The runner accepts a path to a folder of Markdown files or a single Markdown file. Scenarios support a 'preconditions' concept where scenarios create resources referenced by other scenarios (e.g., get/delete declare a precondition that a resource ID is available, produced by a create scenario). All preconditions must be resolvable from the provided scenarios; an unresolved precondition fails execution with a detailed error. All Markdown files MUST follow the predefined template; parsing failures fail execution with a detailed error. Required input: (1) path to test scenarios, (2) base URL of the REST API service to test, and (3) authentication config — a list of supported user types with their authentication/entitlement data (entitlement header values, OAuth2 token values, or a method to obtain auth info)."

## Clarifications

### Session 2026-06-21

- Q: How should the runner match expected response bodies? → A: Semantic/structural match — fields listed in expected must match; concrete values compared by equality; tokens like `<present_string>`/`<uuid>`/`<number>` assert type or presence; extra fields in the actual response are ignored.
- Q: How is a user type's auth info supplied (literal vs. dynamic retrieval)? → A: Static values only for v1 — config supplies literal entitlement values and OAuth2 tokens directly; dynamic retrieval (token endpoint, external command) is out of scope for v1.
- Q: Do independent scenarios execute concurrently or sequentially? → A: Concurrent — independent scenarios may run in parallel bounded by a configurable limit, while the precondition DAG strictly orders dependent scenarios.
- Q: What format is the diagnostic report? → A: Structured JSON only — the runner emits a single machine-readable JSON report; callers render it as needed (a process exit code still signals overall success/failure).
- Q: When given a folder, is Markdown discovery recursive? → A: Recursive — discover all Markdown files in the folder and all its subfolders.
- Q: How should the report redact auth tokens / entitlement values? → A: No redaction in v1 — scenario files never contain secrets; tokens and entitlement values are supplied at run time (config file or environment) and MAY appear in full in the report (FR-013).
- Q: How does the runner resolve auth/entitlement placeholders? → A: Flat named-value lookup — the auth config is a map of name → literal value; a scenario header `<NAME>` (e.g., `"x-cat-entitlements": "<ENTITLEMENTS_USER_1>"`) resolves to the value of key `NAME`, is verified present (else fail), substituted verbatim, and included in the report. No structured user-type model in v1 (FR-004, FR-009, FR-010).

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Execute API test scenarios from Markdown (Priority: P1)

A QA engineer points the runner at a single Markdown file or a folder of Markdown files describing REST API test scenarios and provides the base URL of the target REST API. The runner executes every scenario against that base URL and reports, per scenario, whether the actual HTTP response matched the expected status code, headers, and body.

**Why this priority**: This is the core value of the product. Without the ability to read scenarios, execute them against an API at a given base URL, and report results, nothing else matters. It alone constitutes a usable MVP.

**Independent Test**: Provide a single file (or folder) of well-formed scenario files plus a base URL targeting a reachable API and confirm the runner executes each scenario against that base URL and produces a pass/fail result per scenario plus an overall run outcome.

**Acceptance Scenarios**:

1. **Given** a single valid Markdown scenario file with one scenario and a base URL, **When** the runner is given the path to that file, **Then** it executes the scenario's HTTP request against the base URL and reports pass if the actual status, headers, and body satisfy the expected result.
2. **Given** a folder containing multiple valid scenario files, **When** the runner is given the folder path, **Then** it discovers and executes every scenario across all files and reports a result for each.
3. **Given** a scenario whose actual response status code differs from the expected status code, **When** the scenario executes, **Then** the runner reports that scenario as failed with the expected vs. actual values.
4. **Given** a completed run, **When** all scenarios are evaluated, **Then** the runner reports an overall run outcome (success only if every executed scenario passed) and an exit signal that distinguishes success from failure.
5. **Given** a base URL provided at run time, **When** any scenario executes, **Then** the request is sent to that base URL regardless of the documentary `Base URL` written in the scenario file.
6. **Given** a request to validate scenarios without sending traffic, **When** the runner is invoked in dry-run mode, **Then** it parses scenarios, verifies dependencies and placeholder resolution, reports validation success or failure, and sends no HTTP requests.

---

### User Story 2 - Authenticate requests via a runtime auth configuration (Priority: P2)

A QA engineer supplies an authentication configuration: a set of named values (for example `ENTITLEMENTS_USER_1`, `ENTITLEMENTS_INVALID`, `valid_oauth2_token`) mapping each name to a literal value. Scenario headers reference these by `<NAME>` placeholders (for example `"x-cat-entitlements": "<ENTITLEMENTS_USER_1>"` or `"Authorization": "Bearer <valid_oauth2_token>"`). The runner substitutes each `<NAME>` placeholder with the literal value provided for `NAME` in the configuration, so the same scenario files can run against different caller identities and environments without edits. These values are supplied at run time (config file or environment variables) and never embedded in scenario files.

**Why this priority**: Running scenarios against a real, secured API requires valid credentials/entitlements for the relevant caller identities. Substituting named values from a runtime config also enables positive and negative authorization scenarios (valid caller, read-only caller, no auth) from the same files. This builds directly on the execution engine from User Story 1 and is required before most real runs are meaningful.

**Independent Test**: Provide an auth config defining one valid and one read-only/invalid named value; confirm the runner substitutes the configured values into scenario headers that reference the matching `<NAME>` placeholders, includes the resolved values in the report, and fails clearly when a scenario references a name not present in the config.

**Acceptance Scenarios**:

1. **Given** an auth config defining `ENTITLEMENTS_USER_1`, **When** a scenario header is `"x-cat-entitlements": "<ENTITLEMENTS_USER_1>"`, **Then** the runner substitutes the configured value for `ENTITLEMENTS_USER_1` before sending the request and includes it in the report.
2. **Given** an auth config defining `valid_oauth2_token`, **When** a scenario header references `<valid_oauth2_token>`, **Then** the runner substitutes the configured token into the request.
3. **Given** a scenario that references a `<NAME>` placeholder not defined in the provided auth config, **When** the runner prepares that request, **Then** execution fails with a detailed error naming the missing entry, before that request is sent.
4. **Given** an auth config that defines a read-only or `INVALID` named value, or scenarios that omit authentication, **When** those scenarios run, **Then** the runner sends the corresponding header value (or no auth) so negative-authorization expectations (e.g., 401/403) can be verified.

---

### User Story 3 - Resolve cross-scenario preconditions (Priority: P3)

A scenario author writes a `create` scenario that produces a resource identifier and one or more dependent scenarios (e.g., `get`, `update`, `delete`) that declare a precondition requiring that identifier. The runner determines the correct execution order, captures produced values from earlier scenarios, injects them into dependent scenarios, and refuses to run if any declared precondition cannot be satisfied by the provided scenarios.

**Why this priority**: Stateful, dependency-aware execution is the primary differentiator over naive request replay. It enables realistic end-to-end testing (create → read → delete) but depends on the core execution engine from User Story 1 and the runtime auth from User Story 2.

**Independent Test**: Provide a `create` scenario that yields a resource ID and a `delete` scenario that declares that ID as a precondition; confirm the runner runs them in the correct order, passes the captured ID to the dependent scenario, and that removing the producing scenario causes a clear, detailed failure before any dependent request is sent.

**Acceptance Scenarios**:

1. **Given** a `create` scenario that produces a resource identifier and a dependent scenario that declares a precondition on that identifier, **When** the runner executes the set, **Then** it runs the producer first, captures the produced value, and supplies it to the dependent scenario.
2. **Given** a dependent scenario that declares a precondition for a value (e.g., `ITEM_ID`) that no provided scenario produces, **When** the runner analyzes the scenarios, **Then** execution fails with a detailed error naming the unresolved precondition and the scenario(s) that require it, before sending dependent requests.
3. **Given** scenarios with interdependent preconditions, **When** the runner computes execution order, **Then** every scenario runs only after the scenarios that produce its required values have succeeded.
4. **Given** a producing scenario that fails at runtime, **When** its produced value is required by a dependent scenario, **Then** the runner reports the dependent scenario according to the declared missing-value behavior (e.g., skipped or failed) with a clear reason rather than sending an invalid request.

---

### User Story 4 - Enforce strict template structure with detailed parse errors (Priority: P4)

A scenario author writes Markdown files following the predefined API Scenario Template. The runner validates each file against the template's required structure. If any file violates the template, the run fails with a detailed, actionable error identifying the file and the specific structural problem.

**Why this priority**: Strict, predictable parsing protects the integrity of every downstream feature and gives authors fast, precise feedback. It is essential for reliability but builds on the execution, auth, and precondition capabilities.

**Independent Test**: Provide one file that conforms to the template and one that violates a required rule (e.g., missing the H1 title or a malformed scenario heading); confirm the conformant file parses and the non-conformant file produces a detailed error that identifies the file and the rule violated.

**Acceptance Scenarios**:

1. **Given** a Markdown file that conforms to the predefined template, **When** the runner parses it, **Then** parsing succeeds and all scenarios are extracted with their purpose, endpoint, payload, headers, and expected result.
2. **Given** a Markdown file that violates a required template rule, **When** the runner parses it, **Then** execution fails with a detailed error naming the file and describing the specific structural violation.
3. **Given** a file with multiple scenarios separated per the template, **When** parsed, **Then** each scenario is recognized independently and numbered as authored.

---

### Edge Cases

- **Empty input**: The provided path is an empty folder or contains no Markdown files — the runner reports that no scenarios were found and treats the run as a clear non-success with an explanatory message.
- **Invalid path**: The provided path does not exist or is not readable — the runner fails with a detailed error identifying the path.
- **Missing required input**: The base URL or the authentication config is not provided (or is malformed) — the runner fails with a detailed error naming the missing or invalid input before executing any scenario.
- **Undefined auth placeholder**: A scenario references a `<NAME>` placeholder that the auth config does not define — the runner fails with a detailed error identifying the missing name.
- **Base URL mismatch**: A scenario file's documentary `Base URL` differs from the runtime-provided base URL — the runtime base URL is authoritative and used for the request.
- **Mixed valid/invalid files**: A folder contains both conformant and non-conformant files — the runner fails the run with a detailed parse error rather than silently skipping the bad file.
- **Circular preconditions**: Two or more scenarios depend on each other's produced values — the runner detects the cycle and fails with a detailed error naming the scenarios in the cycle.
- **Duplicate produced values**: Two scenarios produce the same precondition variable name — the runner reports an ambiguity error identifying both producers.
- **Network failure / timeout**: A target endpoint is unreachable or slow — the scenario is reported as failed with the underlying transport error captured in the diagnostics, without aborting unrelated independent scenarios.
- **Optional preconditions section absent**: A file with no runtime-dependency section is treated as fully stateless with no preconditions.
- **Partial body match**: The actual response body differs from the expected body — the runner reports the scenario as failed and includes the specific differences in the diagnostics.

## Requirements *(mandatory)*

### Functional Requirements

#### Input & Configuration

- **FR-001**: The runner MUST accept either a path to a single Markdown file or a path to a folder containing Markdown scenario files as input.
- **FR-002**: When given a folder, the runner MUST recursively discover all Markdown scenario files within the folder and its subfolders, and process every scenario contained in them.
- **FR-003**: The runner MUST accept the base URL of the target REST API service as a required input and send all scenario requests to that base URL.
- **FR-004**: The runner MUST accept an authentication configuration as a required input: a set of named values mapping each placeholder name (e.g., `ENTITLEMENTS_USER_1`, `ENTITLEMENTS_INVALID`, `valid_oauth2_token`) to a literal value, supplied at run time (config file or environment variables). *(Dynamic retrieval of auth info is out of scope for v1; see FR-011.)*
- **FR-005**: When any required input (scenarios path, base URL, or authentication config) is missing, unreadable, or malformed, the runner MUST fail with a detailed error naming the missing or invalid input before executing any scenario.
- **FR-005a**: The CLI MUST support a dry-run mode that performs parsing plus execution-readiness validation — including auth placeholder checks, request-placeholder checks, and precondition resolvability/cycle detection — and then exits before sending any HTTP requests or creating any report files.

#### Parsing & Template Validation

- **FR-006**: The runner MUST parse each Markdown file according to the predefined API Scenario Template and extract all scenarios within a file, including each scenario's purpose, endpoint, payload, headers, and expected result.
- **FR-007**: The runner MUST support multiple test scenarios per Markdown file, recognizing each scenario independently as authored.
- **FR-008**: When a Markdown file fails to parse or violates the predefined template, the runner MUST fail execution and emit a detailed error identifying the offending file and the specific structural violation.

#### Authentication & Entitlement Resolution

- **FR-009**: For each `<NAME>` placeholder referenced in a scenario header (e.g., `"x-cat-entitlements": "<ENTITLEMENTS_USER_1>"` or `"Authorization": "Bearer <valid_oauth2_token>"`), the runner MUST substitute the literal value provided for `NAME` in the authentication configuration, verbatim, before sending the request.
- **FR-010**: When a scenario references a `<NAME>` placeholder that the authentication configuration does not define, the runner MUST fail with a detailed error naming the missing entry, before that request is sent.
- **FR-011**: For v1, authentication values MUST be supplied as literal values in the authentication configuration. Dynamic retrieval of auth info (e.g., fetching a token from an OAuth2 token endpoint or running an external command) is explicitly out of scope for v1 and is deferred to a later version.
- **FR-012**: The runner MUST support scenarios that intentionally omit authentication or reference a read-only/`INVALID` named value so that negative-authorization expectations (e.g., 401/403) can be verified.
- **FR-013**: The runner MUST NOT require real secrets to be embedded in scenario files; scenario files use semantic placeholders, and concrete credentials/entitlements (auth tokens, entitlement header values) are supplied only at run time via the authentication configuration (config file or environment). For v1 the runner does NOT redact these values in its report — resolved request headers, including auth tokens and entitlement values, MAY appear in full in the run report.

#### Placeholder Support

- **FR-013a**: The runner MUST support the full assertion placeholder set defined in `docs/placeholder-catalog.md` when evaluating expected response values: `<present_string>`, `<string>`, `<uuid>`, `<datetime>`, and `<number>`.
- **FR-013b**: Assertion placeholders MUST be valid as whole-field expectations. String-based assertion placeholders (`<present_string>`, `<string>`, `<uuid>`, and `<datetime>`) MUST also be valid when embedded in a larger expected string pattern (for example `Location: /notes/<uuid>`). `<number>` is body-only and matches JSON numeric values, not headers or embedded string patterns.
- **FR-013c**: The runner MUST support substitution placeholders defined in `docs/placeholder-catalog.md` before sending a request, including runtime-generated value tokens such as `<string_of_N_characters>` and `<array_of_N_SchemaName_objects>`.
- **FR-013d**: The runner MUST resolve runtime precondition variables referenced as `{VARIABLE}` using values captured from producing scenarios, and apply those substitutions consistently in endpoint paths, query strings, headers, and payloads before request execution.
- **FR-013e**: If a placeholder token is unsupported, malformed, or cannot be resolved in the current run context, the runner MUST fail with a detailed error identifying the token and its location.
- **FR-013f**: For `<array_of_N_SchemaName_objects>`, the runner MUST parse `SchemaName` as the exact token segment between `_of_N_` and `_objects`, and resolve it by exact, case-sensitive match against the OpenAPI component schema names from the contract identified by the scenario file's `Source` field.
- **FR-013g**: For `<array_of_N_SchemaName_objects>`, `N` MUST be parsed as a base-10 integer greater than or equal to 0. If `N` is invalid, `SchemaName` is missing/unknown, or the schema cannot be materialized into a valid example object, the runner MUST fail with a detailed error naming the placeholder token, parsed `N`, parsed `SchemaName`, and source file/section.
- **FR-013h**: The runner MUST also resolve `{VARIABLE}` runtime precondition references in the expected response body, so both assertion and reporting compare against the captured runtime value rather than the literal `{VARIABLE}` token.

#### Execution & Assertions

- **FR-014**: For each scenario, the runner MUST send the specified HTTP request (method, path, query string, headers, and payload) to the target REST API at the provided base URL.
- **FR-015**: For each scenario, the runner MUST compare the actual response against the expected result — including expected status code, any specified expected response headers, and any specified expected response body — and determine pass or fail accordingly.
- **FR-015a**: Response body comparison MUST be a semantic/structural match: every field present in the expected body MUST be present in the actual response; concrete expected values MUST compare by equality; semantic placeholder tokens (e.g., `<present_string>`, `<uuid>`, `<number>`) MUST assert the value's type/presence rather than an exact value; and fields present in the actual response but absent from the expected body MUST be ignored.

#### Preconditions & Ordering

- **FR-016**: The runner MUST support a preconditions concept whereby a scenario can declare that it requires one or more runtime values (e.g., a resource identifier) produced by other scenarios.
- **FR-017**: The runner MUST allow scenarios (e.g., `create`) to produce runtime values that are captured and made available to dependent scenarios (e.g., `get`, `update`, `delete`) that reference them.
- **FR-018**: The runner MUST determine an execution order that guarantees every scenario runs only after the scenarios producing its required precondition values have run.
- **FR-018a**: The runner MUST execute independent scenarios (those with no unmet precondition relationship between them) concurrently, bounded by a configurable maximum-parallelism limit, while still strictly ordering dependent scenarios per the precondition DAG. Concurrent access to shared runtime state MUST be thread-safe.
- **FR-018b**: The runner MUST treat every `{VARIABLE}` reference actually present in a scenario's endpoint, payload, or expected response body as a real consumption of that precondition value and order it after the value's producer, regardless of whether the scenario is also listed in the precondition's `Required By` column. The `Required By` column remains a valid, backward-compatible way to declare additional explicit consumers.
- **FR-018c**: The `Required By` column MAY mark one or more scenario numbers with a `(cleanup owner)` annotation, scoped to the specific `;`-separated segment it appears in. The runner MUST treat cleanup-owner scenarios as consumers of the variable and additionally order them to run only after every other consumer of that same variable has completed, so destructive cleanup (e.g., `DELETE`) cannot race with peer scenarios (e.g., `PUT`) that still need the value. A `Required By` segment MAY optionally prefix a scenario reference with a `METHOD /path` qualifier (e.g., `` `DELETE /notes/{id}` Scenario 1 ``) to name a scenario declared in a different file; a bare `Scenario N` reference resolves within the file declaring the precondition. The runner MUST fail with a detailed error if a `(cleanup owner)` scenario does not exist or does not itself reference the marked variable.
- **FR-019**: The runner MUST verify, using only the provided set of scenarios, that every declared precondition can be satisfied; if any precondition cannot be produced by any provided scenario, execution MUST fail with a detailed error naming the unresolved precondition and the scenario(s) requiring it.
- **FR-020**: The runner MUST detect circular precondition dependencies and fail with a detailed error identifying the scenarios involved in the cycle.
- **FR-021**: When a producing scenario fails at runtime such that a required value is unavailable, the runner MUST handle dependent scenarios according to the declared missing-value behavior (e.g., skip or fail) and clearly report the reason rather than issuing an invalid request.

#### Reporting & Run Outcome

- **FR-022**: The runner MUST produce a single structured, machine-readable JSON report covering every scenario, including pass/fail/skip status, expected vs. actual values for each mismatch, and captured transport or runtime errors. (A separate human-formatted report is out of scope for v1; callers render the JSON as needed.)
- **FR-022a**: The CLI MUST emit that structured JSON report directly to standard output for every run. For non-dry runs that complete without global errors, the stdout report MUST also include the created report paths. For dry runs, global-error runs, and report-write failures, no report files are created.
- **FR-023**: The runner MUST report an overall run outcome that is successful only if every executed scenario passed. The overall outcome MUST appear in the JSON report and MUST also be communicated through a process exit indication so automation can determine success vs. failure without parsing the report.

#### Delivery Targets

- **FR-024**: The runner MUST be operable from a command-line interface, accepting the required inputs described in FR-001, FR-003, and FR-004.
- **FR-025**: The runner MUST be deployable and executable as an AWS Lambda function, exposing the same scenario-execution behavior as the CLI.

### Key Entities *(include if feature involves data)*

- **Scenario Set**: The full collection of scenarios discovered from the provided input path; the unit over which preconditions are resolved and the overall run outcome is computed.
- **Scenario File**: A single Markdown document conforming to the template; contains a source reference, a documentary base URL, an optional runtime-preconditions section, and one or more scenarios.
- **Scenario**: An individual test case with a purpose, an endpoint (method + path + query), optional payload, headers, and an expected result (status code, optional response headers, optional response body).
- **Authentication Configuration**: The runtime-provided set of named auth values (placeholder name → literal value, e.g., `ENTITLEMENTS_USER_1` → entitlement string, `valid_oauth2_token` → token) used to resolve `<NAME>` placeholders referenced in scenario headers.
- **Named Auth Value**: A single entry in the authentication configuration — a name (e.g., `ENTITLEMENTS_USER_1`, `valid_oauth2_token`, `ENTITLEMENTS_INVALID`) mapped to its literal value, referenced by scenarios via a `<NAME>` placeholder. Models a caller identity or token.
- **Precondition**: A declared dependency of a scenario on a runtime value produced elsewhere, described by a variable name, its producing source, the scenarios that require it, and the behavior when the value is unavailable.
- **Runtime Value**: A captured output (e.g., a created resource identifier or a freshly fetched header) produced by one scenario and consumed by dependent scenarios.
- **Scenario Result**: The outcome of executing one scenario — pass, fail, or skipped — with expected vs. actual diagnostics.
- **Run Report**: The aggregate of all scenario results plus the overall run outcome and any global (input, parse, or precondition) errors, emitted as a single structured JSON document.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Given valid inputs, the runner discovers and executes 100% of the scenarios contained in the provided files, reporting a distinct result for every scenario.
- **SC-002**: Every scenario result clearly states pass, fail, or skip, and every failure includes the expected vs. actual values that caused it, with no failure reported as a bare "failed" without diagnostics.
- **SC-003**: The same scenario set can be run against different environments and caller identities by changing only the runtime inputs (base URL and authentication config) — with no edits to the scenario files.
- **SC-004**: A scenario that references a configured `<NAME>` placeholder is sent with that name's literal value (and the value appears in the report); a scenario that references an undefined name causes the run to fail before that request is sent, naming the missing entry.
- **SC-005**: When a declared precondition cannot be satisfied by the provided scenarios, the runner fails before sending any dependent request, and the error names the unresolved precondition and the requiring scenario(s).
- **SC-006**: When any scenario file violates the template, the run fails and the error message lets an author locate and fix the violation without inspecting the runner's internals (file plus specific rule identified).
- **SC-007**: Scenarios with dependencies always execute after their producers; across repeated runs of the same valid scenario set and inputs, the set of per-scenario results is deterministic regardless of the concurrent execution order of independent scenarios.
- **SC-008**: The same scenario set and inputs produce equivalent results whether run via the CLI or via the AWS Lambda entry point.
- **SC-009**: An automated caller can determine overall success or failure from the run's result signal without parsing the human-readable report.
- **SC-010**: Placeholder behavior in `docs/samples` is fully executable end-to-end: runtime `{VARIABLE}` tokens resolve from preconditions, auth/value placeholders resolve from runtime inputs, and assertion placeholders validate typed fields and embedded string patterns without custom per-scenario logic.
- **SC-011**: For every `<array_of_N_SchemaName_objects>` token used in scenarios, the runner deterministically resolves `SchemaName` to exactly one OpenAPI component schema from the declared `Source` contract, generates exactly `N` valid objects, and emits a precise error when resolution or generation is not possible.

## Assumptions

- The predefined template referenced by the intent is `docs/templates/api-scenario-template.md`; all scenario files are authored to conform to it, and the optional runtime-preconditions section is the contract for cross-scenario dependencies.
- The runtime-provided base URL is authoritative for sending requests and is a required input; the `Base URL` written inside a scenario file is documentary only and is never used to send requests.
- Scenario header names (e.g., `Authorization`, the entitlement header `x-cat-entitlements`) come from the scenario files; the authentication configuration supplies the concrete values that replace the placeholders those headers reference.
- Entitlement and token placeholders use stable, recognizable names (e.g., `<valid_oauth2_token>`, `<ENTITLEMENTS_USER_1>`, `<ENTITLEMENTS_INVALID>`) whose `NAME` matches a key in the authentication configuration.
- The placeholder semantics in `docs/placeholder-catalog.md` are normative for scenario authors and runner behavior; unsupported or malformed tokens are treated as errors.
- For `<array_of_N_SchemaName_objects>`, `SchemaName` is case-sensitive and MUST match an existing schema key under the OpenAPI contract's `components.schemas` object for the scenario file's `Source`.
- The target REST API(s) are reachable from the environment where the runner executes (locally for CLI, network-accessible from AWS Lambda).
- "Resource ID available" preconditions are satisfied by capturing values from producing scenarios' responses (body fields or headers) as described in the template's runtime-preconditions contract.
- Markdown files are UTF-8 encoded text; folder discovery is recursive (all Markdown files in the folder and its subfolders are processed).
- The runner is a lightweight Go application (per project constitution) targeting both a CLI entry point and an AWS Lambda handler; these deployment targets are a fixed constraint rather than an open design choice.
- Independent scenarios with no shared preconditions may be evaluated without a guaranteed relative order, while dependent scenarios are strictly ordered after their producers.
