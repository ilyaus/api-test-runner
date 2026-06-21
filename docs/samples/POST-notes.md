# POST /notes - Test Scenarios

Source: `specs/002-notes-management-service/contracts/notes-api.yaml`

Base URL: `http://localhost:8080`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenarios 1 | Skip dependent scenarios if unavailable |
| `CREATED_NOTE_GROUP_ID_1` | `POST /notes` Scenario 1 response `.noteGroupId` | Scenarios 1 | Skip dependent scenarios if unavailable |

> Scenario 1 creates the canonical test note. `CREATED_NOTE_ID_1` and `CREATED_NOTE_GROUP_ID_1` are
> reused across other endpoint scenario files (GET, PATCH, DELETE, replies, note-group operations).
> The creating caller (ENTITLEMENTS_USER_1) automatically holds OWNER access on the resulting note group.
> Cleanu# POST /notes - Test Scenarios

Source: `specs/002-notes-management-service/contracts/notes-api.yaml`

Base URL: `http://localhost:8080`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenarios 1 | Skip dependent scenarios if unavailable |
| `CREATED_NOTE_GROUP_ID_1` | `POST /notes` Scenario 1 response `.noteGroupId` | Scenarios 1 | Skip dependent scenarios if unavailable |

> Scenario 1 creates the canonical test note. `CREATED_NOTE_ID_1` and `CREATED_NOTE_GROUP_ID_1` are
> reused across other endpoint scenario files (GET, PATCH, DELETE, replies, note-group operations).
> The creating caller (ENTITLEMENTS_USER_1) automatically holds OWNER access on the resulting note group.
> Cleanup for this note is owned by `DELETE-notes-noteId.md` Scenario 1.

---

## Scenario 1: Happy path — create a top-level note

**Purpose:** Happy path. Verifies that a caller with `notes:write` entitlement can create a top-level
note and receives a `201` response with the full `Note` schema and a `Location` header.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Initial test note for QA run 20260619-120000.",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ]
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-1"
}
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Headers:** `Location: /notes/<uuid>`, `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "noteId": "<uuid>",
  "noteGroupId": "<uuid>",
  "parentNoteId": null,
  "depth": 0,
  "content": "Initial test note for QA run 20260619-120000.",
  "status": "ACTIVE",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ],
  "createdBy": "<present_string>",
  "createdAt": "<present_string>",
  "updatedAt": "<present_string>",
  "replyCount": 0
}
```

---

## Scenario 2: Missing required field — `content` omitted

**Purpose:** Error path. Verifies that omitting the required `content` field returns `400 Bad Request`.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234"
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-2"
}
```

**Expect# POST /notes - Test Scenarios

Source: `specs/002-notes-management-service/contracts/notes-api.yaml`

Base URL: `http://localhost:8080`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenarios 1 | Skip dependent scenarios if unavailable |
| `CREATED_NOTE_GROUP_ID_1` | `POST /notes` Scenario 1 response `.noteGroupId` | Scenarios 1 | Skip dependent scenarios if unavailable |

> Scenario 1 creates the canonical test note. `CREATED_NOTE_ID_1` and `CREATED_NOTE_GROUP_ID_1` are
> reused across other endpoint scenario files (GET, PATCH, DELETE, replies, note-group operations).
> The creating caller (ENTITLEMENTS_USER_1) automatically holds OWNER access on the resulting note group.
> Cleanup for this note is owned by `DELETE-notes-noteId.md` Scenario 1.

---

## Scenario 1: Happy path — create a top-level note

**Purpose:** Happy path. Verifies that a caller with `notes:write` entitlement can create a top-level
note and receives a `201` response with the full `Note` schema and a `Location` header.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Initial test note for QA run 20260619-120000.",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ]
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-1"
}
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Headers:** `Location: /notes/<uuid>`, `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "noteId": "<uuid>",
  "noteGroupId": "<uuid>",
  "parentNoteId": null,
  "depth": 0,
  "content": "Initial test note for QA run 20260619-120000.",
  "status": "ACTIVE",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ],
  "createdBy": "<present_string>",
  "createdAt": "<present_string>",
  "updatedAt": "<present_string>",
  "replyCount": 0
}
```

---

## Scenario 2: Missing required field — `content` omitted

**Purpose:** Error path. Verifies that omitting the required `content` field returns `400 Bad Request`.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234"
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-2"
}
```

**Expected Result:**

- **Status Code:** 400 Bad Request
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

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Unauthenticated note attempt."
}
```

**Headers:**

```json
{
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-3"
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

---

## Scenario 4: Caller lacks `notes:write` entitlement

**Purpose:** Error path. Verifies that a caller with only `notes:read` (no write entitlement) is forbidden from creating notes.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Note from read-only caller."
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_INVALID>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-4"
}
```

**Expected Result:**

- **Status Code:** 403 Forbidden
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "errorCode": "<present_string>",
  "description": "<present_string>"
}
```
ed Result:**

- **Status Code:** 400 Bad Request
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

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Unauthenticated note attempt."
}
```

**Headers:**

```json
{
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-3"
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

---

## Scenario 4: Caller lacks `notes:write` entitlement

**Headers:**
**Purpose:** Error path. Verifies that a caller with only `notes:read` (no write entitlement) is forbidden from creating notes.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Note from read-only caller."
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_INVALID>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-4"
}
```

**Expected Result:**

- **Status Code:** 403 Forbidden
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "errorCode": "<present_string>",
  "description": "<present_string>"
}
```
p for this note is owned by `DELETE-notes-noteId.md` Scenario 1.

---

## Scenario 1: Happy path — create a top-level note

**Purpose:** Happy path. Verifies that a caller with `notes:write` entitlement can create a top-level
note and receives a `201` response with the full `Note` schema and a `Location` header.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Initial test note for QA run 20260619-120000.",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ]
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-1"
}
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Headers:** `Location: /notes/<uuid>`, `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "noteId": "<uuid>",
  "noteGroupId": "<uuid>",
  "parentNoteId": null,
  "depth": 0,
  "content": "Initial test note for QA run 20260619-120000.",
  "status": "ACTIVE",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ],
  "createdBy": "<present_string>",
  "createdAt": "<present_string>",
  "updatedAt": "<present_string>",
  "replyCount": 0
}
```

---

## Scenario 2: Missing required field — `content` omitted

**Purpose:** Error path. Verifies that omitting the required `content` field returns `400 Bad Request`.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234"
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-2"
}
```

**Expected Result:**

- **Status Code:** 400 Bad Request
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

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Unauthenticated note attempt."
}
```

**Headers:**

```json
{
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-3"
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

---

## Scenario 4: Caller lacks `notes:write` entitlement

**Purpose:** Error path. Verifies that a caller with only `notes:read` (no write entitlement) is forbidden from creating notes.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Note from read-only caller."
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_INVALID>",
  "Content-Type": "application/json",
  "Accept": "application/json",
  "X-Cat-API-Tracking-Id": "test-tracking-id-post-notes-4"
}
```

**Expected Result:**

- **Status Code:** 403 Forbidden
- **Response Headers:** `X-Cat-API-Tracking-Id: <present_string>`
- **Response Body:**

```json
{
  "errorCode": "<present_string>",
  "description": "<present_string>"
}
```
