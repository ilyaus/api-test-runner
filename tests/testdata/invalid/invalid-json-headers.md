# POST /widgets - Test Scenarios

Base URL: `http://localhost:8080`

---

## Scenario 1: Headers block is not JSON

**Purpose:** The headers fenced block contains prose instead of valid JSON.

**Endpoint:** `POST /widgets`

**Payload:** N/A

**Headers:**

```json
Authorization: Bearer token, not a JSON object
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Body:** Empty (no content schema defined)
