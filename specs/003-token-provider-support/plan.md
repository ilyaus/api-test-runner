# Implementation Plan: Token Provider Support

**Branch**: `003-token-provider-support` | **Updated**: 2026-07-14

## Summary

Resolve `<USERTYPE|value>` placeholders in `Authorization` through exactly one
configured source. Token-provider mode posts `{"userType":"value"}` and uses the
returned token. Auth-config mode performs an exact key lookup. Runtime provider
failures remain distinct through `ScenarioResult.TokenError`.

## Technical context

* Go 1.26.4, pure Go, CGO disabled.
* Standard library HTTP and JSON packages.
* Default provider timeout: 60 seconds.
* No token caching or persistence.

## Implementation

* `internal/interpolate/usertype.go`: parse and replace
  `<USERTYPE|value>`.
* `internal/tokenprovider`: load `tokenProviderUrl` and optional timeout; send
  the `userType` request.
* `internal/engine`: validate the exclusive authorization mode, validate user
  types before execution, and resolve only the `Authorization` header.
* `cmd/runner`: require exactly one of `--auth-config` and
  `--token-provider-config` outside dry-run mode.
* `cmd/lambda`: map either inline auth config or token-provider config into the
  same engine input.
* Unit and integration tests cover both modes, invalid combinations, malformed
  values, request payloads, and provider failures.

## Constitution check

The design remains pure Go, uses no new dependencies, keeps parsing separate
from HTTP transport, and reports expected errors without panics.
