# Requirements Checklist: Token Provider Support

## Contract

* [X] Authorization syntax is explicitly `<USERTYPE|value>`.
* [X] Token-provider request body is exactly `{"userType":"value"}`.
* [X] Auth-config resolution uses the exact user-type key.
* [X] Exactly one runtime authorization source is required.
* [X] Dry-run behavior is documented.

## Validation and failures

* [X] Empty and malformed user types are rejected before execution.
* [X] Missing auth-config user types are rejected before execution.
* [X] Provider failures are distinct from target transport failures.
* [X] No unresolved placeholder is sent to the target API.

## Quality

* [X] Unit and integration tests cover both authorization modes.
* [X] Configuration and protocol schemas match the implementation.
* [X] No token caching or persistence is introduced.
