# Journey: Validate a single scenario file across target environments - Test Scenario

Source: `specs/001-api-test-runner/contracts/cli.md`

CLI: `bin/api-test-runner`

**Journey Source:** `specs/001-api-test-runner/quickstart.md` (V1, V5)

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
| --- | --- | --- | --- |
| `AUTH_CONFIG_PATH` | create `./auth.json` matching `specs/001-api-test-runner/contracts/auth-config.schema.json` with valid named auth values | Steps 1, 2 | Use setup resource (create then mutate) |
| `SINGLE_FILE_SCENARIOS` | create `./fixtures/passing-single.md` from `docs/templates/api-scenario-template.md` with one passing scenario whose documentary Base URL differs from both runtime base URLs | Steps 1, 2 | Use setup resource (create then mutate) |

> This journey stays within the documented single CLI command. The shared setup files let the runner validate the same authored scenario against two runtime environments without editing the scenario file.

---

### Step 1: Execute a valid single scenario file

**Purpose:** Confirm the CLI succeeds against a reachable REST server when given one valid scenario file, a runtime base URL, and a valid auth config.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Use one isolated temp working directory. Create `./auth.json` and `./fixtures/passing-single.md` before the step. The scenario fixture must represent a request that the REST server at `https://api.example.com` will satisfy.

**Expected Result:**

- **Exit Code:** 0
- **Stdout:**

```json
{
  "outcome": "success",
  "summary": {
    "total": 1,
    "passed": 1,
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
  - `./reports/<datetime>/<datetime>_run.json`: file exists; `baseUrl` is `https://api.example.com`; `results` contains one `passed` scenario
  - `./reports/<datetime>/<datetime>_summary.csv`: file exists

---

### Step 2: Re-run the same scenario file against a different runtime base URL

**Purpose:** Confirm the runtime `--base-url` remains authoritative even when the scenario file documents a different Base URL.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Reuse the working directory and fixtures from Step 1. The backing REST server must also be reachable at `https://staging.example.com`.

**Expected Result:**

- **Exit Code:** 0
- **Stdout:**

```json
{
  "outcome": "success",
  "summary": {
    "total": 1,
    "passed": 1,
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
  - `./reports/<datetime>/<datetime>_run.json`: file exists; `baseUrl` is `https://staging.example.com`; every `results[].request.url` starts with `https://staging.example.com`
  - `./reports/<datetime>/<datetime>_summary.csv`: file exists
