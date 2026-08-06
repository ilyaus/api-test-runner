# GET /widgets - Test Scenarios

Base URL: `http://localhost:8080`

---

## Scenario 1: Missing the Endpoint label

**Purpose:** This scenario omits the required **Endpoint:** label.

**Payload:** N/A

**Headers:**

```json
{ "Accept": "application/json" }
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:** Empty (no content schema defined)
