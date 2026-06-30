<!-- SPECKIT START -->
For additional context about technologies to be used, project structure,
shell commands, and other important information, read the current plan:
`specs/002-report-outputs/plan.md`

Active feature: **Report Outputs** (`specs/002-report-outputs/`).
- Language/stack: Pure Go 1.26.4 (CGO disabled); stdlib-first report output (`encoding/json`, `encoding/csv`, `os`, `path/filepath`, `time`, `io`).
- Architecture: keep `engine.Run` as the detailed `report.RunReport` producer; add report artifact writers under `internal/report`; update `cmd/runner` to emit compact stdout JSON and persist artifacts for non-global-error runs only.
- Design docs: [spec](../specs/002-report-outputs/spec.md), [plan](../specs/002-report-outputs/plan.md), [research](../specs/002-report-outputs/research.md), [data-model](../specs/002-report-outputs/data-model.md), [contracts](../specs/002-report-outputs/contracts/), [quickstart](../specs/002-report-outputs/quickstart.md).
<!-- SPECKIT END -->

