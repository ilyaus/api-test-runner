# API Scenario Placeholder Catalog

Placeholder tokens used in generated test scenarios. Two categories: **assertion** placeholders (used in expected response fields) and **substitution** placeholders (replaced before the request is sent).

## Assertion placeholders

| Placeholder | Meaning | Example actual value |
| --- | --- | --- |
| `<present_string>` | Field must be present and a non-null string. Do not match exact content. | `"BAD_REQUEST"`, `"Note not found"` |
| `<string>` | Field must be a string. No content constraint beyond type. | `"test-standard-user-1"` |
| `<number>` | Field must be a number. No content constraint beyond type. | `123`, `45.67` |
| `<uuid>` | Field must be a UUID (RFC 4122 format). | `"a1b2c3d4-e5f6-7890-abcd-ef1234567890"` |
| `<datetime>` | Field must be an ISO 8601 / RFC 3339 datetime string. | `"2026-06-15T12:00:01Z"` |

## Substitution placeholders

| Placeholder | Substituted with | Example |
| --- | --- | --- |
| `<valid_oauth2_token>` | A valid OAuth2 bearer token for the test caller. Injected into the `Authorization: Bearer …` header. | `"eyJhbGci..."` |
| `<string_of_N_characters>` | A string of exactly `N` characters generated at runtime. `N` is parsed from the token name. | `<string_of_10001_characters>` → 10001-char string |
| `<array_of_N_SchemaName_objects>` | An array of exactly `N` objects conforming to `SchemaName` from the OpenAPI contract. Both `N` and `SchemaName` are parsed from the token name. | `<array_of_101_CreateNoteRequest_objects>` → 101 valid `CreateNoteRequest` objects |

## SchemaName resolution rules

For `<array_of_N_SchemaName_objects>` tokens, the runner uses deterministic parsing and lookup:

* Token form MUST be exactly `<array_of_<N>_<SchemaName>_objects>`.
* `N` is parsed as base-10 integer and MUST be `>= 0`.
* `SchemaName` is parsed as the exact substring between `_of_<N>_` and `_objects`.
* `SchemaName` matching is case-sensitive.
* `SchemaName` MUST resolve to exactly one key in `components.schemas` of the OpenAPI file referenced by the scenario file's `Source` field.
* If parsing fails, no matching schema exists, or object generation from that schema fails, execution fails with a detailed error naming the original token, parsed `N`, parsed `SchemaName`, and scenario location.
