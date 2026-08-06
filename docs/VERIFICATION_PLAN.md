# Execution Engine Verification Plan

To verify that the generated Go framework code works correctly, run these integration test sequences using the provided test markdown specification files.

## Test Case 1: Markdown AST Parser Extraction Validation
* **Target Inputs:** Feed `POST-notes.md` directly into the parsing engine layer.
* **Assertions Expected:**
  * Parse validation succeeds without internal errors.
  * Extract exactly 2 Precondition rows.
  * Extract exactly 4 individual `Scenario` objects.
  * Validate that Scenario 3 maps `Payload` to an active JSON content block string and sets `ExpectedResult.StatusCode` to `401`.

## Test Case 2: DAG Topological Order Sorting Validation
* **Target Inputs:** Pass both `GET-notes-noteId.md` and `POST-notes.md` to the application file list out of order.
* **Assertions Expected:**
  * The graph solver must place `POST-notes.md` ahead of `GET-notes-noteId.md` in the execution order because the `GET` scenario depends on the `CREATED_NOTE_ID_1` variable produced by the `POST` scenario.

## Test Case 3: Dynamic Variable Extractor and Structural Assertions
* **Target Inputs:** Mock a runtime execution context where a fake HTTP response returns:
  ```json
  { "noteId": "9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d", "noteGroupId": "group-123" }