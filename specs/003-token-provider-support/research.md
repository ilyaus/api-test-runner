# Research: Token Provider Support

## Placeholder syntax

**Decision**: Use a dedicated `<USERTYPE|value>` parser and resolve it only in
the `Authorization` header.

**Rationale**: The syntax does not collide with existing `<NAME>` placeholders,
and limiting its scope prevents unexpected network-backed substitutions in
unrelated headers.

## Authorization source

**Decision**: Require exactly one source per non-dry run.

**Rationale**: Exclusive modes remove precedence rules and make it clear whether
the user type is resolved remotely or from the flat auth map.

## Provider protocol

**Decision**: Send only `{"userType":"value"}`.

**Rationale**: The provider owns user details and target selection. The runner
does not need usernames, parties, client IDs, or auth-target resolution.

## Failure attribution

**Decision**: Keep provider runtime failures in `tokenError`.

**Rationale**: This preserves the distinction between provider failures and
target API transport failures.

## Concurrency

The provider client has immutable configuration and no cache, so it is safe for
the engine's existing concurrent scenario execution.
