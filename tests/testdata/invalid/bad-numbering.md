# GET /widgets - Test Scenarios

Base URL: `http://localhost:8080`

---

## Scenario 1: First

**Purpose:** Happy path.

**Endpoint:** `GET /widgets`

**Payload:** N/A

**Headers:**

```json
{ "Accept": "application/json" }
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)

---

## Scenario 3: Skips number two

**Purpose:** Error path; the scenario numbering jumps from 1 to 3.

**Endpoint:** `GET /widgets/missing`

**Payload:** N/A

**Headers:**

```json
{ "Accept": "application/json" }
```

**Expected Result:**

- **Status Code:** 404 Not Found
- **Response Body:** Empty (no content schema defined)
