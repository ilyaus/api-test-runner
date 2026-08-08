# Data Model: Token Provider Support

## Authorization mode

Exactly one source is active in a non-dry run.

| Mode | Configuration | Resolution |
| --- | --- | --- |
| Auth config | Non-empty `AuthConfig` | Exact user-type key lookup |
| Token provider | Non-zero `TokenProviderConfig` | HTTP token request |

## UserTypePlaceholder

| Field | Type | Notes |
| --- | --- | --- |
| `Raw` | string | Original `<USERTYPE|value>` token |
| `UserType` | string | Non-empty value sent or looked up verbatim |

Only the `Authorization` header is scanned and resolved.

## TokenProviderConfig

| Field | Type | Notes |
| --- | --- | --- |
| `URL` | string | Required provider endpoint |
| `Timeout` | `time.Duration` | Optional; defaults to 60 seconds |

## TokenProviderRequest

| Field | JSON key | Source |
| --- | --- | --- |
| `UserType` | `userType` | `UserTypePlaceholder.UserType` |

## TokenProviderResponse

The runner requires a non-empty `token`. Other response fields are accepted for
compatibility but do not affect behavior.

## Failure states

* Invalid mode, malformed placeholder, missing auth-config key, or invalid
  configuration: run-level `GlobalError`.
* Provider request or response failure: scenario-level `TokenError`.
* Target API request failure: scenario-level `TransportError`.
