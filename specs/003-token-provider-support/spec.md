# Feature Specification: Token Provider Support

**Feature Branch**: `003-token-provider-support`

**Updated**: 2026-07-14

**Status**: Implemented

## Summary

The runner supports an authorization placeholder in this form:

```json
{
  "Authorization": "<USERTYPE|readwrite:TD00>"
}
```

For non-dry runs, exactly one authorization source is required:

* `--token-provider-config`: call the configured provider with the extracted user
  type.
* `--auth-config`: look up the extracted user type in the existing flat auth map.

Providing both sources or neither source is a global input error. Dry runs do not
load or require runtime authorization configuration.

## User stories

### Resolve a user type with the token provider

Given `Authorization: <USERTYPE|readwrite:TD00>` and
`--token-provider-config`, the runner posts:

```json
{
  "userType": "readwrite:TD00"
}
```

The returned `token` replaces the placeholder before the target API is called.

### Resolve a user type with auth config

Given the same header and `--auth-config`, the runner looks up the exact key
`readwrite:TD00` and substitutes its value. Missing keys fail the run before any
scenario executes.

### Report token-provider failures

Provider connection errors, timeouts, non-2xx responses, malformed JSON, and
missing tokens fail the affected scenario through `tokenError`. The target API
is not called for that scenario.

## Functional requirements

* **FR-001**: Non-dry CLI runs MUST require exactly one of
  `--auth-config` and `--token-provider-config`.
* **FR-002**: The runner MUST recognize `<USERTYPE|value>` in the
  `Authorization` header.
* **FR-003**: The user type value MUST be non-empty and MUST be extracted
  verbatim after trimming surrounding whitespace.
* **FR-004**: In token-provider mode, the runner MUST send exactly
  `{"userType":"value"}` as the provider request body.
* **FR-005**: In auth-config mode, the runner MUST look up `value` as an exact
  auth-config key.
* **FR-006**: The runner MUST replace the placeholder with the resolved token
  before calling the target API.
* **FR-007**: Malformed or unresolved user-type placeholders MUST fail the
  entire run before execution.
* **FR-008**: Runtime provider failures MUST populate `tokenError`, not
  `transportError`.
* **FR-009**: The runner MUST NOT cache or persist provider tokens.
* **FR-010**: `USERTYPE` placeholders outside the `Authorization` header MUST
  remain unchanged.
* **FR-011**: Token-provider configuration MUST require `tokenProviderUrl` and
  `tokenProviderAuth.type`; `timeoutMs` is optional and defaults to 60000ms.

## Success criteria

* Provider mode sends the exact user type from the scenario.
* Auth-config mode resolves the same scenario without contacting a provider.
* Both and neither authorization-source combinations are rejected.
* No target request is sent with an unresolved `USERTYPE` placeholder.
