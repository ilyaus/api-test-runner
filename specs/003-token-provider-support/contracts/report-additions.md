# Report Schema Additions

## `ScenarioResult.tokenError`

`tokenError` is an optional string populated when token-provider resolution
fails at runtime.

When present:

* `status` is `"failed"`.
* The target API was not called.
* `transportError` is empty.

Malformed `USERTYPE` placeholders, missing auth-config keys, invalid
configuration, and invalid authorization-source combinations are run-level
`globalErrors`.

```json
{
  "file": "scenarios/get-notes.md",
  "scenario": 1,
  "status": "failed",
  "tokenError": "token provider returned status 503 for user type \"readwrite:TD00\""
}
