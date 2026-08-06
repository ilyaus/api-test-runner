# Phase 0 Research: API Test Runner

**Feature**: API Test Runner | **Date**: 2026-06-21 | **Plan**: [plan.md](./plan.md)

This document resolves the technology and approach decisions implied by the spec and the project constitution. The spec contained no remaining `[NEEDS CLARIFICATION]` markers (all five open questions were resolved in the `/speckit.clarify` session); the research below covers dependency choices, best-practice patterns, and integration approaches.

---

## R1. Markdown compilation (Markdown → struct)

- **Decision**: Use `github.com/yuin/goldmark` to parse each file into a CommonMark AST, then run a strict, template-aware extractor that walks the AST and maps headings/sections/fenced code blocks to `model` structs. Template violations produce wrapped errors with file + section context.
- **Rationale**: goldmark is the de-facto pure-Go, CGO-free CommonMark parser; it gives a reliable token/AST stream so the extractor enforces the strict template (`# [METHOD] [PATH] - Test Scenarios`, `## Scenario N:`, bold labels, fenced `json` blocks, optional `## Runtime Preconditions` table) without hand-rolling a Markdown tokenizer. Honors "Zero Native C Dependencies" and keeps the parser independent of the network layer.
- **Alternatives considered**:
  - *Hand-rolled line scanner*: zero dependencies and maximally deterministic, but brittle around fenced blocks, tables, and nested formatting; higher long-term maintenance. Rejected for v1; the extractor layer keeps goldmark swappable if needed.
  - `github.com/gomarkdown/markdown`: also pure Go but a smaller ecosystem and less ergonomic AST traversal than goldmark.

## R2. Strict template validation & rich error context

- **Decision**: Validate structure in the extractor with a typed `ParseError` carrying file path, scenario number/section, the offending rule, and a human-readable message; aggregate is fail-fast at the run level (any malformed file fails the run). No `panic`.
- **Rationale**: Spec FR-008 and SC-006 require detailed, locatable parse errors; the constitution forbids panic-based flow and mandates wrapped diagnostic errors. Typed errors serialize cleanly into the JSON report.
- **Alternatives considered**: Returning bare `errors.New` strings — rejected (loses structured location data the report needs). Collecting and continuing past malformed files — rejected (spec requires the run to fail on any template violation).

## R3. Precondition modeling & DAG resolution

- **Decision**: Model the `## Runtime Preconditions` table as `Precondition{Variable, Source(producerOp + responseField/header), RequiredBy[], RunnerBehavior}`. Build a DAG where edges go producer→consumer (a scenario that produces `CREATED_NOTE_ID_1` → scenarios that consume it). Validate that every consumed variable has exactly one producer (else unresolved/ambiguous error), then topologically sort into levels. Use Kahn's algorithm; a non-empty residual set after processing indicates a cycle, reported with the involved scenarios.
- **Rationale**: The constitution explicitly names DAG-based precondition resolution. Kahn's algorithm naturally yields dependency "levels" that map directly to bounded-concurrency scheduling (R5) and gives clean cycle detection. Spec FR-016–FR-021 require resolvability checks, cycle detection, and ordering before any dependent request is sent.
- **Alternatives considered**: DFS-based topological sort with coloring — equivalent correctness but levels are less directly available for the scheduler; Kahn's preferred. Lazy/just-in-time resolution at execution time — rejected because the spec requires failing *before* sending dependent requests when a precondition is unresolvable.

## R4. Variable & auth placeholder interpolation

- **Decision**: Two interpolation namespaces resolved by a single `interpolate` package operating on structured fields (never raw bytes):
  1. **Runtime precondition variables** — `{VARIABLE}` tokens in endpoint paths/payloads (e.g., `GET /notes/{CREATED_NOTE_ID_1}`) resolved from the thread-safe `state` store after producers run.
  2. **Auth/entitlement placeholders** — `<PLACEHOLDER>` tokens in headers (e.g., `<valid_oauth2_token>`, `<ENTITLEMENTS_USER_1>`) resolved from the `AuthConfig` at request-build time.
  Any unresolved token referencing an undefined auth/user-type entry fails with a detailed error (FR-010); an unresolved runtime variable triggers the declared `RunnerBehavior` (skip/fail, FR-021).
- **Rationale**: The sample scenarios use distinct delimiters (`{...}` for captured runtime IDs in paths, `<...>` for auth/entitlement placeholders in headers), so two clearly-scoped namespaces avoid ambiguity. Keeping interpolation on parsed structs preserves the compile-vs-network decoupling.
- **Alternatives considered**: A single unified `${...}` syntax — rejected because it would diverge from the existing template/sample conventions the runner must consume. Regex-replacing raw request text — rejected (fragile, and couples layers).

## R5. Concurrency model (bounded, DAG-ordered)

- **Decision**: Execute level-by-level from the DAG topological sort. Within a level, run scenarios concurrently via a worker pool bounded by a configurable `--max-parallelism` (default e.g. 8). A scenario starts only after all its producers have completed; producer failure resolves dependents via their `RunnerBehavior`. Shared runtime state is written only through the `sync.RWMutex`-guarded `state` store.
- **Rationale**: Satisfies clarified Q3 (concurrent independent scenarios bounded by a limit; DAG strictly orders dependents) and the constitution's concurrency/thread-safety mandate. Level-based scheduling guarantees determinism of results (SC-007) regardless of intra-level interleaving.
- **Alternatives considered**: Unbounded goroutine-per-scenario — rejected (resource blowup, no Lambda-friendly memory bound). Fully sequential — rejected by clarification Q3. Per-file sequential — rejected (cross-file producer/consumer relationships exist in the samples).

## R6. HTTP execution (network layer)

- **Decision**: A `httpexec` package builds `*http.Request` from fully-interpolated structs and sends via a configured `*http.Client` with a per-request timeout (context-based) and a base URL injected from runtime input (authoritative over the file's documentary `Base URL`). It returns a structured `Response{Status, Headers, Body}`; it performs no assertions.
- **Rationale**: Constitution requires the network layer to operate purely on structured data and the compile layer to be network-agnostic. Context timeouts make transport failures recoverable per-scenario (spec network-failure edge case) without aborting the run.
- **Alternatives considered**: Third-party HTTP client (resty, etc.) — rejected; `net/http` (stdlib priority) suffices. Global default client — rejected in favor of an injected client for testability against `httptest`.

## R7. Assertion semantics (semantic/structural match)

- **Decision**: `assert` package compares: (a) status code exactly; (b) expected response headers by presence/value with token support (e.g., `<present_string>`); (c) response body via recursive semantic match — every field in `expected` must exist in `actual`; concrete scalars compare by equality; tokens (`<present_string>`, `<uuid>`, and similar type/presence tokens) assert type/presence; extra fields in `actual` are ignored. Mismatches yield a structured diff (path, expected, actual).
- **Rationale**: Directly implements clarified Q1 (FR-015a) and matches how the sample scenarios are authored (mix of concrete values and type tokens). Structured diffs satisfy SC-002 (no bare "failed").
- **Alternatives considered**: Strict deep-equality — rejected by Q1 (would break on incidental/extra fields). JSON Schema validation of bodies — heavier and not how scenarios are authored; rejected for v1.

## R8. Report format & run outcome

- **Decision**: Emit a single structured JSON document (see `contracts/report.schema.json`) capturing per-scenario status (`passed`/`failed`/`skipped`), expected-vs-actual diffs, captured errors, and an overall outcome. The process exits `0` on overall success, non-zero otherwise. No human-formatted report in v1.
- **Rationale**: Implements clarified Q4 (FR-022/FR-023). A machine-readable single document serves both CLI redirection and the Lambda response body; the exit code gives automation a parse-free success signal (SC-009).
- **Alternatives considered**: JUnit XML / dual human+JSON — out of scope per Q4 (deferred).

## R9. Authentication configuration (v1 literal)

- **Decision**: `AuthConfig` is provided as a JSON input (file path via CLI flag / event field): a flat map of placeholder name → literal value (e.g., `ENTITLEMENTS_USER_1`, `valid_oauth2_token`). The resolver looks up the `NAME` inside a scenario header `<NAME>`, verifies it exists (else FR-010 error), and substitutes the literal value verbatim. Dynamic retrieval (token endpoints, external commands) is explicitly out of scope for v1.
- **Rationale**: Implements clarified Q2 (FR-004/FR-011) and the simplified named-value model. A flat map keeps the input pure-Go (`encoding/json`), trivially overridable by environment variables of the same `NAME`, and Lambda-friendly. Secrets stay out of scenario files (FR-013); the config is supplied at run time.
- **Alternatives considered**: A structured per-user-type document (entitlementsHeader + userTypes + oauth2Tokens) — rejected as over-engineered for v1; the header name already lives in the scenario file, so only the placeholder value needs supplying. YAML config — adds a dependency; JSON (stdlib) preferred.

## R10. Folder discovery (recursive)

- **Decision**: When the input path is a directory, walk it recursively with `io/fs.WalkDir`, selecting files with a `.md` extension. A single-file path is used directly. Empty discovery is a clear non-success (spec edge case).
- **Rationale**: Implements clarified Q5 (FR-002); `io/fs.WalkDir` is stdlib and efficient.
- **Alternatives considered**: Non-recursive `os.ReadDir` — rejected by Q5. Glob patterns — unnecessary for v1.

## R11. CLI ⇄ Lambda dual entry point

- **Decision**: `internal/engine` exposes `Run(ctx context.Context, in RunInput) (Report, error)` where `RunInput` carries scenarios path/reader, base URL, parsed `AuthConfig`, and max-parallelism. `cmd/runner` parses flags and prints the JSON report; `cmd/lambda` decodes the event into `RunInput` and returns the `Report` as the response. Build both with `CGO_ENABLED=0`.
- **Rationale**: Implements the constitution's Cloud Adaptation principle (`context.Context`, `io.Reader`, interchangeable entry points) and spec FR-024/FR-025/SC-008 (behavioral parity).
- **Alternatives considered**: A single binary switching mode by env detection — rejected; two small explicit `main` packages are clearer and keep Lambda glue out of the CLI binary.

---

## Resolved Unknowns Summary

| Topic | Decision |
|---|---|
| Markdown parsing | goldmark AST + strict template extractor |
| Parse errors | Typed `ParseError`, fail-fast, wrapped context |
| Preconditions | DAG (Kahn's), level-based, single-producer validation, cycle detection |
| Interpolation | `{VAR}` runtime vars + `<PLACEHOLDER>` auth tokens, struct-level |
| Concurrency | Level-by-level, bounded worker pool, RWMutex state store |
| HTTP | stdlib `net/http`, injected client, context timeouts, runtime base URL authoritative |
| Assertions | Semantic/structural body match with type/presence tokens |
| Report | Single structured JSON + process exit code |
| Auth | v1 literal JSON `AuthConfig`; dynamic retrieval out of scope |
| Discovery | Recursive `io/fs.WalkDir` over `.md` |
| Entry points | `engine.Run(ctx, RunInput)` behind CLI + Lambda adapters, `CGO_ENABLED=0` |

No outstanding clarifications. Ready for Phase 1 design.
