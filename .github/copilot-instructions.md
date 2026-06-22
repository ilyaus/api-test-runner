<!-- SPECKIT START -->
For additional context about technologies to be used, project structure,
shell commands, and other important information, read the current plan:
`specs/001-api-test-runner/plan.md`

Active feature: **API Test Runner** (`specs/001-api-test-runner/`).
- Language/stack: Pure Go 1.26 (CGO disabled); stdlib-first (`net/http`, `encoding/json`, `sync`, `context`, `io/fs`); deps `goldmark` (Markdown AST), `aws-lambda-go`.
- Architecture: layered `internal/` packages (`model`, `parser`, `auth`, `interpolate`, `planner`, `state`, `httpexec`, `assert`, `report`, `engine`) with the compile layer decoupled from the network layer; entry points `cmd/runner` (CLI) and `cmd/lambda`.
- Design docs: [spec](../specs/001-api-test-runner/spec.md), [plan](../specs/001-api-test-runner/plan.md), [research](../specs/001-api-test-runner/research.md), [data-model](../specs/001-api-test-runner/data-model.md), [contracts](../specs/001-api-test-runner/contracts/), [quickstart](../specs/001-api-test-runner/quickstart.md).
<!-- SPECKIT END -->

