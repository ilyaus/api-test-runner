# System Architecture Specification

## 1. Execution Flow Lifecycle
The engine processes test files in a strictly ordered, three-tier pipe execution cycle:

```text
  [ Phase 1: Parsing ]
           │
           ▼ Read markdown files -> Convert to AST -> Extract Metadata & Scenarios
  [ Phase 2: Graph Building ]
           │
           ▼ Topological Sort of 'Runtime Preconditions' -> Construct Execution Order
  [ Phase 3: Execution Loop ]
           │
           ▼ Dynamic Token Substitution -> HTTP Request -> Assertion Mapping -> State Capture