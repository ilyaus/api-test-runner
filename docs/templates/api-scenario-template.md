# Helios QA API Scenario Template

## Deterministic File Name

Save each endpoint scenario file as:

```text
<METHOD>-<path-slug>.md
```

Rules:

- `<METHOD>` is the uppercase HTTP method from the OpenAPI operation, for example `GET`, `POST`, `PUT`, `PATCH`, or `DELETE`.
- `<path-slug>` is the endpoint path without a leading slash.
- Replace every `/` with `-`.
- Replace path parameters such as `{id}` with the parameter name without braces, for example `id`.
- Remove characters other than letters, numbers, and hyphens.
- Collapse repeated hyphens and trim leading/trailing hyphens.

Examples:

- `GET /notes` -> `GET-notes.md`
- `POST /notes/search` -> `POST-notes-search.md`
- `PUT /notes/{id}` -> `PUT-notes-id.md`
- `DELETE /notes/{id}` -> `DELETE-notes-id.md`

## Markdown Format

Copy the following structure exactly for each generated scenario file. Replace bracketed placeholders with concrete values derived from the API contract.

````markdown
# [METHOD] [PATH] - Test Scenarios

Source: `[relative/path/to/openapi.yaml]`

Base URL: `[scheme://host/base/path]`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenarios 1, 3 | Skip dependent scenarios if unavailable |
| Current ETag | `GET /notes/{CREATED_NOTE_ID_1}` response `ETag` header | Scenario 1 | Fetch live before the request |

> [One short note per non-obvious precondition: why the dependency exists, which
> caller/role satisfies it, and what the runner should do when it is missing.]

---

## Scenario 1: [Short scenario title]

**Purpose:** [Why this scenario exists, such as happy path, missing required field, unauthorized, forbidden, not found, unsupported media type, or boundary case]

**Endpoint:** `[METHOD] [PATH_WITH_QUERY_STRING]`

**Payload:**

```json
{
  "example": "request body"
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "Content-Type": "application/json",
  "Accept": "application/json"
}
```

**Expected Result:**

- **Status Code:** [HTTP_STATUS_CODE] [REASON_PHRASE]
- **Response Headers:** `[Header-Name: expected value or semantic placeholder]`
- **Response Body:**

```json
{
  "example": "representative response body"
}
```

---

## Scenario 2: [Short scenario title]

**Purpose:** [Why this scenario exists]

**Endpoint:** `[METHOD] [PATH_WITH_QUERY_STRING]`

**Payload:** N/A

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "Accept": "application/json"
}
```

**Expected Result:**

- **Status Code:** [HTTP_STATUS_CODE] [REASON_PHRASE]
- **Response Body:** Empty (no content schema defined)
````

## Format Rules

- The H1 title MUST be `# [METHOD] [PATH] - Test Scenarios`.
- `Source` MUST be the relative path to the OpenAPI/Swagger file used to generate the scenarios.
- `Base URL` MUST be present. Use the contract server URL when available; otherwise use the service base path if known.
- A `## Runtime Preconditions` section is OPTIONAL. Include it only when at least
  one scenario in the file depends on runtime state produced earlier in the run
  (for example a created resource ID, a freshly fetched `ETag`, or a required
  caller role). Place it after `Base URL` and before the first `---` separator.
  Omit it entirely for fully stateless scenario files; a missing section MUST be
  treated as "no runtime dependencies" by the runner.
- Separate scenarios with `---`.
- Scenario headings MUST use `## Scenario N: Title`, where `N` starts at `1` and increments by one.
- Use bold labels exactly as shown: `**Purpose:**`, `**Endpoint:**`, `**Payload:**`, `**Headers:**`, and `**Expected Result:**`.
- `Endpoint` MUST contain the HTTP method followed by the request path and query string. Do not include `Base URL` in the endpoint line.
- For no request body, write `**Payload:** N/A` on one line.
- For request bodies, put `**Payload:**` on its own line followed by a fenced `json` block.
- Headers MUST be a fenced `json` object, even when only one header is present.
- Expected status MUST be a bullet in the form `- **Status Code:** <code> <reason phrase>`.
- Include `- **Response Headers:** ...` only when the response header is part of the expected behavior.
- For JSON responses, write `- **Response Body:**` followed by a fenced `json` block.
- For empty responses, write `- **Response Body:** Empty (no content schema defined)`.
- Keep example bearer tokens as semantic placeholders such as `<valid_oauth2_token>`; do not include real secrets.

## Runtime Preconditions Section

This section is the structured contract for scenarios whose execution depends on
state created earlier in the same run. The scenario generator emits it; the
scenario runner consumes it to bind runtime values, order steps, and decide when
to skip rather than emit false failures. It is OPTIONAL — emit it only when a
dependency exists.

The section is a single Markdown table with exactly these four columns,
optionally followed by short `>` blockquote notes:

| Column | Meaning |
|---|---|
| `Variable` | Stable, runner-facing name for the captured value, for example `CREATED_NOTE_ID_1`, `CREATED_NOTE_GROUP_ID_1`, `CREATED_IMPORT_BATCH_ID_1`, `CREATED_ACCESS_GRANT_ID_1`, or `Current ETag`. Reuse the same name across files when the same producer value is consumed. |
| `Source` | Where the value comes from, expressed only in spec terms: the producing operation and the response field or header, for example `POST /notes` Scenario 1 response `.noteId`, or `GET /notes/{id}` response `ETag` header. Setup-only resources state how the runner must create them, for example "create a note then soft-delete it". |
| `Required By` | Which scenarios in this file consume the value, by scenario number, for example `Scenarios 1, 3`. |
| `Runner Behavior` | What the runner should do when the value is unavailable. Use one of: `Skip dependent scenarios if unavailable`, `Use setup resource (create then mutate)`, `Fetch live before the request`, or `Use null UUID for intentional not-found`. |

Authoring rules for this section:

- Every `Variable` MUST be traceable to a producing operation/response in the
  same OpenAPI contract, or to an explicit setup sequence built only from
  documented operations. Never introduce a value that cannot be produced from
  the spec.
- Name variables consistently so a runner can bind a producer's output in one
  file to a consumer's `{pathParameter}` in another file.
- Use `Use null UUID for intentional not-found` ONLY for scenarios that
  deliberately assert a 404/not-found path. Happy-path scenarios MUST NOT depend
  on a null/placeholder UUID.
- Keep blockquote notes to one or two short lines per non-obvious precondition:
  state why the dependency exists, which caller/role satisfies it, and the
  expected behavior when it is missing.
- Backward compatibility: older scenario files without this section remain valid
  and MUST be parsed as stateless/legacy input.

### Examples

ETag-dependent update (`PATCH` with `If-Match`):

```markdown
## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenarios 1, 3, 4 | Skip dependent scenarios if unavailable |
| Current ETag | `GET /notes/{CREATED_NOTE_ID_1}` response `ETag` header | Scenario 1 | Fetch live before the request |

> Scenario 1 (happy path) needs a real note plus its current ETag.
> Scenario 2 (missing `If-Match`) and Scenario 5 (no entitlements) are stateless.
```

State-transition setup (restore needs a soft-deleted note):

```markdown
## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| Restore test note (DELETED state) | Runner setup: `POST /notes` then `DELETE /notes/{id}` | Scenario 1 | Use setup resource (create then mutate) |

> The runner creates a dedicated note and soft-deletes it before Scenario 1.
> Scenario 3 (not found) uses the null UUID and is stateless.
```

Ownership-dependent collection (access grants require an OWNER caller):

```markdown
## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_GROUP_ID_1` | `POST /notes` Scenario 1 response `.noteGroupId` | Scenarios 1, 3 | Skip dependent scenarios if unavailable |

> The caller auto-receives an OWNER grant on the note group it creates, so reuse
> `CREATED_NOTE_GROUP_ID_1` instead of a hardcoded group the caller cannot access.
> Scenario 2 (not found) always targets the null UUID.
```
