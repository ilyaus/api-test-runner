# Contract: AWS Lambda Event

**Feature**: API Test Runner | **Entry point**: `cmd/lambda` | **Plan**: [../plan.md](../plan.md)

The Lambda handler decodes an invocation event into `RunInput`, calls `engine.Run(ctx, RunInput)`, and returns the run report as the response. Behavior is identical to the CLI (FR-025, SC-008). Built pure-Go with `CGO_ENABLED=0` for a custom runtime (`provided.al2`/`al2023`).

## Handler signature

```text
func Handle(ctx context.Context, req RunRequest) (RunReport, error)
```

`ctx` carries the Lambda deadline; the engine respects it for per-request timeouts and overall cancellation (constitution: `context.Context`).

## Request event (`RunRequest`)

```json
{
  "scenarios": "<inline markdown OR s3/path reference>",
  "scenariosInline": [
    { "path": "POST-notes.md", "content": "# POST /notes - Test Scenarios\n..." }
  ],
  "baseUrl": "https://api.example.com",
  "authConfig": { "...": "see auth-config.schema.json" },
  "tokenProvider": {
    "tokenProviderUrl": "https://token-provider.internal/v1/tokens",
    "tokenProviderAuth": {
      "type": "OAuth2.0",
      "authUrl": "https://login.microsoftonline.com/<tenant-id>/oauth2/v2.0/token"
    },
    "defaultAuthTargetId": "VisionLink",
    "timeoutMs": 10000
  },
  "maxParallelism": 8,
  "timeoutSeconds": 30
}
```

| Field | Required | Maps to | Notes |
|---|---|---|---|
| `scenariosInline` | one of `scenariosInline` / `scenarios` | `RunInput.ScenariosPath` (via reader) | Inline files avoid filesystem access in Lambda; each item is a `{path, content}` pair (FR-001/002). |
| `scenarios` | one of `scenariosInline` / `scenarios` | `RunInput.ScenariosPath` | Alternative path/URI form when files are mounted/available. |
| `baseUrl` | yes | `RunInput.BaseURL` | Authoritative target (FR-003). |
| `authConfig` | yes | `RunInput.Auth` | Inline JSON object (FR-004), schema in `auth-config.schema.json`. |
| `tokenProvider` | no | `RunInput.TokenProvider` | Optional token-provider configuration with required `tokenProviderAuth` (`None` or `OAuth2.0`). |
| `maxParallelism` | no | `RunInput.MaxParallelism` | Default 8 (FR-018a). |
| `timeoutSeconds` | no | http client timeout | Default 30. |

> The engine reads scenarios via `io.Reader`/`io/fs` so inline content and on-disk paths share one code path (constitution: `io.Reader`).

## Response

- **Success path**: returns the `RunReport` object (see `report.schema.json`) as the function result; the report's `outcome` field distinguishes success vs. failure. The Lambda invocation itself succeeds (no error returned) for both `success` and `failure` outcomes — callers inspect `outcome`.
- **Aborted path** (invalid input, parse error, unresolved/circular precondition): the handler returns a `RunReport` whose `outcome` is `"failure"` with populated `globalErrors`. A returned Go `error` is reserved for unexpected internal faults only.

## Parity guarantee (SC-008)

Given equivalent inputs, the Lambda response report and the CLI stdout report are structurally identical; only the transport differs (function return value vs. stdout + exit code).
