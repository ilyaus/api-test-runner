# Tasks: Token Provider Support

## Parsing and configuration

* [X] Implement `<USERTYPE|value>` parsing and replacement in
  `internal/interpolate/usertype.go`.
* [X] Require `tokenProviderUrl`, require `tokenProviderAuth.type`, and support optional `timeoutMs`.
* [X] Require exactly one authorization source for non-dry runs.

## Provider client

* [X] Send `{"userType":"value"}` to the configured provider.
* [X] Parse and require a non-empty response token.
* [X] Keep the client stateless and do not cache tokens.
* [X] Report provider request and response failures with contextual user-type
  details.

## Engine and adapters

* [X] Validate `USERTYPE` placeholders before scenario execution.
* [X] Resolve user types through the provider in token-provider mode.
* [X] Resolve user types by exact key in auth-config mode.
* [X] Limit `USERTYPE` resolution to the `Authorization` header.
* [X] Preserve distinct `tokenError` and `transportError` reporting.
* [X] Update CLI and Lambda input mapping.

## Tests and documentation

* [X] Add parser, config, provider-client, and engine unit tests.
* [X] Add CLI integration tests for provider and auth-config modes.
* [X] Test both invalid flag combinations.
* [X] Test provider runtime failure attribution.
* [X] Update the feature specification, contracts, quickstart, and CLI docs.
