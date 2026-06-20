# API Test Runner Constitution

## Core Principles

## 1. Core Purpose
This project delivers a stateful, lightweight, highly deterministic API test execution engine written in Go. It consumes human-readable Markdown test specifications (AST format), resolves cross-scenario runtime preconditions using a Directed Acyclic Graph (DAG), executes HTTP/REST steps, and outputs highly detailed diagnostic failure reports.

## 2. Technical Commandments
* **Language Target:** Pure Go (Go 1.21+).
* **Zero Native C Dependencies:** External packages must be pure Go. No CGO or native binary dependencies allowed, ensuring immediate portability and sub-millisecond execution footprints on AWS Lambda.
* **Standard Library Priority:** Leverage Go standard library packages (`net/http`, `encoding/json`, `sync`, `context`) wherever possible.
* **Error Handling Paradigm:** No `panic()` recovery patterns inside business-critical parsing or execution flows. Every error must be wrapped with rich diagnostic context and bubbled up to the orchestrator layer to be logged inside the test reports.
* **Concurrency & Safety:** The execution context and global variable state storage maps must be structurally isolated or protected via read/write mutexes (`sync.RWMutex`) to guarantee absolute thread safety.

## 3. Code Generation & Architecture Standards
* **Test-Driven Foundation:** Every parsing rule, token interpolator, and assertion validator must be accompanied by robust native Go unit tests (`*_test.go`).
* **Decoupled Interfaces:** The compilation layer (Markdown to Go Struct) must know nothing about the network layer (`net/http`). The network layer must interact purely with structured data objects.
* **Cloud Adaptation:** Core application components must depend strictly on standard interfaces (`io.Reader`, `context.Context`). The final application entry point can alternate natively between a standard CLI interface and an AWS Lambda handler event map.