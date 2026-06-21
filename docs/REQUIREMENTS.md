# Product and Functional Requirements

## 1. Functional Requirements

### FR-001: Markdown AST Parsing Scope
* The parser must process standard markdown syntax matching the `api-scenario-template.md` specification structure.
* It must extract global document values: `Source` and `Base URL`.
* It must successfully isolate tables bounded under the `## Runtime Preconditions` block header.
* It must iterate through individual test steps using thematic block breaks (`---`) and isolate the following fields: `Scenario Title`, `Purpose`, `Endpoint`, `Payload`, `Headers`, and `Expected Result`.

### FR-002: Graph Orchestration & Preconditions
* The engine must sequence file parsing dynamically based on dependencies, ensuring a `POST` scenario that outputs `CREATED_NOTE_ID_1` is fully executed before any `GET` or `DELETE` scenarios that require that variable.
* Circular runtime dependencies must trigger an immediate configuration error before network execution begins.

### FR-003: Dynamic Value Substitution
* The execution context must replace runtime tracking variable keys (e.g., `{CREATED_NOTE_ID_1}`) across URLs, query strings, headers, and request bodies.
* It must substitute configuration/authorization profile tokens (e.g., `<valid_oauth2_token>`, `<ENTITLEMENTS_USER_1>`) based on mapping files passed to the engine.

### FR-004: Semantic Response Assertions
* **Status Code:** Strict integer equality verification.
* **Response Headers:** Match explicitly listed headers. If the expected header contains `<present_string>`, assert that the header exists and is not empty.
* **Response Body Validation:** Match JSON keys structurally. Support special assertion tokens:
  * `<present_string>`: Any string value where length > 0.
  * `<uuid>`: String matches the standard RFC 4122 regular expression pattern.
  * `null`: Explicit JSON null value validation.

### FR-005: Failure Diagnostics & Output Reporting
* If an assertion fails, the reporter must capture the exact reason why:
  * Expected vs. Actual Status Code.
  * Structural JSON mismatch details (missing keys, mismatched datatypes, or failed token matches).
* Write the complete execution suite log directly to a single JSON payload or output stream.

## 2. Non-Functional Requirements

### NFR-001: Execution Context Timeout Bound
* Total network time allocation per test step must accept a configurable context deadline (default: 5000ms), enforced using `context.WithTimeout`.

### NFR-002: Low Memory Lifecycle Footprint
* The engine must stream parsing contexts directly via interfaces to minimize allocation overhead, keeping the compiled binary size small for immediate AWS Lambda initialization.