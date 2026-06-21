# GET /notes/{noteId} - Test Scenarios

Source: `specs/002-notes-management-service/contracts/notes-api.yaml`

Base URL: `http://localhost:8080`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenario 1 | Skip dependent scenarios if unavailable |

> Scenario 1 (happy path) requires a note that already exists. Reuse `CREATED_NOTE_ID_1` produced
> by `POST-notes.md` Scenario 1. Scenario 2 (not found) uses a null UUID and is stateless.

---

## Scenario 1: Happy path — retrieve an existing note

**Purpose:** Happy path. Verifies that a caller with `notes:read` entitlement can retrieve a note by ID and receives the full `Note` schema with a `200` response.

**Endpoint:** `GET /notes/{CREATED_NOTE_ID_1}`

**Payload:** N/A

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-get-note-1"
}
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "noteId": "<present_string>",
  "noteGroupId": "<present_string>",
  "depth": 0,
  "content": "<present_string>",
  "status": "ACTIVE",
  "createdBy": "<present_string>",
  "createdAt": "<present_string>",
  "updatedAt": "<present_string>",
  "replyCount": 0
}
```

---

## Scenario 2: Note does not exist (not found)

**Purpose:** Error path. Verifies that a request for a non-existent `noteId` returns `404 Not Found`
(FR-019 not-found-over-forbidden rule applies to single-resource reads).

**Endpoint:** `GET /notes/00000000-0000-0000-0000-000000000000`

**Payload:** N/A

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-get-note-2"
}
```

**Expected Result:**

- **Status Code:** 404 Not Found
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "errorCode": "<present_string>",
  "description": "<present_string>"
}
```

---

## Scenario 3: No authentication

**Purpose:** Error path. Verifies that a request without an `Authorization` header is rejected with `401 Unauthorized`.

**Endpoint:** `GET /notes/00000000-0000-0000-0000-000000000001`

**Payload:** N/A

**Headers:**

```json
{
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-get-note-3"
}
```

**Expected Result:**

- **Status Code:** 401 Unauthorized
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "errorCode": "<present_string>",
  "description": "<present_string>"
}
```
