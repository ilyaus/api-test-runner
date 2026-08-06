# Journey: Validate recursive discovery and precondition diagnostics - Test Scenario

Source: `specs/001-api-test-runner/contracts/cli.md`

CLI: `bin/api-test-runner`

**Journey Source:** `specs/001-api-test-runner/quickstart.md` (V6, V7)

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
| --- | --- | --- | --- |
| `AUTH_CONFIG_PATH` | create `./auth.json` matching `specs/001-api-test-runner/contracts/auth-config.schema.json` with valid named auth values | Steps 1, 2 | Use setup resource (create then mutate) |
| `STATEFUL_SCENARIO_DIR` | create `./fixtures/stateful/` with a producer scenario file and a consumer scenario file that uses the producer's runtime value, both authored from `docs/templates/api-scenario-template.md` | Step 1 | Use setup resource (create then mutate) |
| `CONSUMER_ONLY_DIR` | create `./fixtures/consumer-only/` with only the consumer scenario file so its required runtime value is unresolved | Step 2 | Use setup resource (create then mutate) |

> The contract exposes only one command, so this workflow models a QA engineer first validating a correct stateful scenario set and then validating the failure mode when the producer is removed.

---

### Step 1: Execute a recursively discovered stateful scenario set

**Purpose:** Confirm the CLI can discover scenario files recursively and execute a producer-before-consumer set successfully.

**Command:** `--scenarios ./fixtures/stateful --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 8`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Use one isolated temp working directory. Create `./fixtures/stateful/` so recursive discovery finds both files. The producer scenario must create a runtime value that the consumer scenario references, and the REST server at `https://api.example.com` must satisfy both requests.

**Expected Result:**

- **Exit Code:** 0
- **Stdout:**

```json
{
  "outcome": "success",
  "summary": {
    "total": 2,
    "passed": 2,
    "failed": 0,
    "skipped": 0
  },
  "globalErrorCount": 0,
  "reportDirectory": "reports/<datetime>",
  "summaryCsvPath": "reports/<datetime>/<datetime>_summary.csv",
  "detailedJsonPath": "reports/<datetime>/<datetime>_run.json"
}
```

- **Stderr:** N/A
- **Output Files:**
  - `./reports/<datetime>/<datetime>_run.json`: file exists; `results` contains two `passed` entries; the consumer entry's resolved request URL, headers, or body includes the producer-derived runtime value
  - `./reports/<datetime>/<datetime>_summary.csv`: file exists

---

### Step 2: Re-run with the producer removed to validate unresolved-precondition diagnostics

**Purpose:** Confirm the CLI aborts with a global precondition error before sending the dependent request when the producing scenario is absent.

**Command:** `--scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Reuse the working directory and `./auth.json` from Step 1. Provide only the consumer scenario file in `./fixtures/consumer-only/`.

**Expected Result:**

- **Exit Code:** 2
- **Stdout:**

```json
{
  "outcome": "failure",
  "summary": {
    "total": 0,
    "passed": 0,
    "failed": 0,
    "skipped": 0
  },
  "globalErrorCount": 1,
  "globalErrors": [
    {
      "kind": "precondition",
      "detail": "<present_string>"
    }
  ]
}
```

- **Stderr:** N/A
- **Output Files:** None
