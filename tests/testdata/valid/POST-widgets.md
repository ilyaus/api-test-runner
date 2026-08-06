# POST /widgets - Test Scenarios

Source: `specs/contracts/widgets-api.yaml`

Base URL: `http://localhost:8080`

---

## Scenario 1: Happy path — create a widget

**Purpose:** Happy path. Verifies a widget can be created and returns 201.

**Endpoint:** `POST /widgets`

**Payload:**

```json
{
  "name": "example"
}
```

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Content-Type": "application/json"
}
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Headers:** `X-Request-Id: <present_string>`
- **Response Body:**

```json
{
  "widgetId": "<present_string>",
  "name": "example"
}
```

---

## Scenario 2: No authentication

**Purpose:** Error path. A request without an Authorization header is rejected.

**Endpoint:** `GET /widgets`

**Payload:** N/A

**Headers:**

```json
{
  "Accept": "application/json"
}
```

**Expected Result:**

- **Status Code:** 401 Unauthorized
- **Response Body:** Empty (no content schema defined)
