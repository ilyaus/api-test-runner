# Implementation Plan: API Test Runner

**Branch**: `001-api-test-runner` | **Date**: 2026-06-21 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-api-test-runner/spec.md`

## Summary

The API Test Runner is a lightweight, pure-Go engine that executes REST API test scenarios authored in Markdown (per `docs/templates/api-scenario-template.md`). It accepts a scenarios path (single file or recursively-discovered folder), a target base URL, and an authentication configuration of literal user-type credentials/entitlements. The runner compiles Markdown into structured scenarios, resolves cross-scenario runtime preconditions through a Directed Acyclic Graph (DAG), executes independent scenarios concurrently (bounded) while strictly ordering dependents, performs semantic/structural assertions on responses, and emits a single structured JSON report plus a process exit code. The same engine is exposed through a CLI entry point and an AWS Lambda handler.

Technical approach: strict layered architecture with hard package boundaries — the compilation (Markdown→struct) layer is independent of the network layer; the network layer operates only on structured data; a thread-safe runtime value store (`sync.RWMutex`) backs concurrent execution; all errors are wrapped with rich diagnostic context and surfaced into the report rather than via `panic` recovery.

## Technical Context

**Language/Version**: Go 1.26 (constitution floor: Go 1.21+); pure Go, CGO disabled (`CGO_ENABLED=0`).

**Primary Dependencies**:
- `github.com/yuin/goldmark` — pure-Go CommonMark parser used to tokenize Markdown into an AST that the template extractor walks (no CGO, no native deps).
- `github.com/aws/aws-lambda-go` — pure-Go Lambda handler runtime for the Lambda entry point.
- Standard library for everything else: `net/http`, `encoding/json`, `sync`, `context`, `io`, `errors`, `path/filepath`, `io/fs`.

**Storage**: N/A (stateless engine; runtime values held in-memory in a thread-safe store for the duration of a run).

**Testing**: `go test` with co-located `*_test.go` unit tests (constitution: TDD foundation for every parsing rule, token interpolator, and assertion validator); integration tests under `tests/integration/` exercise the engine end-to-end against an in-process `net/http/httptest` mock server; table-driven tests with `testdata/` fixtures.

**Target Platform**: Linux (CLI binary) and AWS Lambda (Linux, `provided.al2`/`al2023` custom runtime or `bootstrap` zip). Cross-compiled static binaries.

**Project Type**: Single Go project (library core + two thin entry points: CLI and Lambda).

**Performance Goals**: Sub-millisecond per-scenario engine overhead (excluding network I/O), consistent with the constitution's "sub-millisecond execution footprints"; bounded concurrency keeps memory flat regardless of scenario count; cold-start friendly on Lambda (small static binary, no reflection-heavy startup).

**Constraints**: Zero native C dependencies / no CGO; standard-library priority; no `panic()`-based control flow in parsing or execution; all shared mutable state must be mutex-protected or structurally isolated; compilation layer MUST NOT import the network layer.

**Scale/Scope**: Hundreds to low-thousands of scenarios per run across many files; a single REST API target per run; a handful of named auth values per run.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Constitution Principle | Gate | Status |
|---|---|---|
| Pure Go / Zero native C deps (no CGO) | All deps (`goldmark`, `aws-lambda-go`) are pure Go; build with `CGO_ENABLED=0` | ✅ PASS |
| Standard Library Priority | `net/http`, `encoding/json`, `sync`, `context`, `io/fs` used for core behavior; third-party limited to Markdown AST + Lambda glue | ✅ PASS |
| Error Handling (no panic recovery; wrapped diagnostic errors) | Typed, wrapped errors (`%w`) bubbled to orchestrator and recorded in the JSON report; no `recover()` in parse/execute flows | ✅ PASS |
| Concurrency & Safety (RWMutex / isolation) | `internal/state` runtime store guarded by `sync.RWMutex`; per-scenario contexts isolated; bounded worker pool | ✅ PASS |
| Test-Driven Foundation (`*_test.go`) | Co-located unit tests required for parser, interpolator, planner, assertion; integration tests for engine | ✅ PASS |
| Decoupled Interfaces (compile layer ⊥ network layer) | `internal/parser` and `internal/model` import no `net/http`; `internal/httpexec` consumes structs only; enforced by package boundaries | ✅ PASS |
| Cloud Adaptation (`io.Reader`, `context.Context`; CLI + Lambda) | Engine API takes `context.Context` and reads config via `io.Reader`; `cmd/runner` (CLI) and `cmd/lambda` (handler) are thin adapters | ✅ PASS |

No violations. **Complexity Tracking is empty** (see below).

## Project Structure

### Documentation (this feature)

```text
specs/001-api-test-runner/
├── plan.md              # This file (/speckit.plan command output)
├── spec.md              # Feature specification (with Clarifications)
├── research.md          # Phase 0 output (/speckit.plan command)
├── data-model.md        # Phase 1 output (/speckit.plan command)
├── quickstart.md        # Phase 1 output (/speckit.plan command)
├── contracts/           # Phase 1 output (/speckit.plan command)
│   ├── cli.md               # CLI invocation + flags contract
│   ├── lambda-event.md      # Lambda request/response event contract
│   ├── auth-config.schema.json   # Authentication config input schema
│   └── report.schema.json        # JSON run-report output schema
└── tasks.md             # Phase 2 output (/speckit.tasks command - NOT created here)
```

### Source Code (repository root)

```text
cmd/
├── runner/              # CLI entry point (main.go): flag parsing -> engine.Run
└── lambda/              # AWS Lambda entry point (main.go): lambda.Start(handler)

internal/
├── model/               # Core domain structs: ScenarioFile, Scenario, ExpectedResult,
│                        #   Precondition, RunnerBehavior enums (no net/http imports)
├── parser/              # Compilation layer: Markdown (goldmark AST) -> model structs;
│                        #   strict template validation with rich error context
├── auth/                # AuthConfig (flat name → literal value map); placeholder resolution (literal v1)
├── interpolate/         # Token/variable interpolation ({VAR} paths, <PLACEHOLDER> headers)
├── planner/             # DAG build from preconditions; resolvability + cycle detection;
│                        #   topological levels for concurrency scheduling
├── state/               # Thread-safe runtime value store (sync.RWMutex)
├── httpexec/            # Network layer: build *http.Request from structs, send, capture
│                        #   response; depends only on structured data
├── assert/              # Semantic/structural assertions: status, headers, body tokens
├── report/              # JSON report model + serialization; overall outcome computation
└── engine/              # Orchestrator: scenario discovery (recursive .md walk) + wires layers;
                         #   bounded worker pool honoring DAG

tests/
├── integration/         # End-to-end engine runs against net/http/httptest mock server
└── testdata/            # Scenario fixtures (valid + malformed), auth configs, golden reports

# Unit tests are co-located as *_test.go beside each package's source (constitution).
go.mod                   # module github.com/ilyaus/api-test-runner
Makefile                 # build/test/lint targets (build CLI + Lambda, CGO_ENABLED=0)
```

**Structure Decision**: Single Go project. The library core lives in `internal/` with one package per architectural layer to enforce the constitution's decoupling rule via Go's import graph (e.g., `internal/parser` and `internal/model` cannot import `internal/httpexec`). Two thin `cmd/` adapters (`runner` for CLI, `lambda` for AWS) depend on `internal/engine` only. Unit tests are co-located with sources; integration tests and fixtures live under `tests/`.

## Complexity Tracking

> No constitution violations. No entries required.

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| — | — | — |
