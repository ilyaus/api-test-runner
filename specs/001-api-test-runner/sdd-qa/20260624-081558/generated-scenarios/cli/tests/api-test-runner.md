# api-test-runner - Test Scenarios

Source: `specs/001-api-test-runner/contracts/cli.md`

CLI: `bin/api-test-runner`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
| --- | --- | --- | --- |
| `AUTH_CONFIG_PATH` | create `./auth.json` matching `specs/001-api-test-runner/contracts/auth-config.schema.json` with `ENTITLEMENTS_USER_1`, `ENTITLEMENTS_INVALID`, and `valid_oauth2_token` entries | Scenarios 1, 2, 3, 5, 8 | Use setup resource (create then mutate) |
| `PASSING_SCENARIO_FILE` | create `./fixtures/passing-single.md` from `docs/templates/api-scenario-template.md` with one passing scenario and a documentary Base URL different from the runtime `--base-url` | Scenarios 1, 3 | Use setup resource (create then mutate) |
| `MIXED_OUTCOME_DIR` | create `./fixtures/mixed/` with two valid scenario files discovered recursively: one passes and one fails at assertion time | Scenario 2 | Use setup resource (create then mutate) |
| `MALFORMED_AUTH_CONFIG_PATH` | create `./auth-malformed.json` containing invalid JSON so auth-config parsing fails before execution | Scenario 5 | Use setup resource (create then mutate) |
| `CONSUMER_ONLY_DIR` | create `./fixtures/consumer-only/` with a valid scenario file that declares a precondition not produced anywhere in the provided scenario set | Scenario 8 | Use setup resource (create then mutate) |

> `PASSING_SCENARIO_FILE` deliberately embeds a different documentary Base URL so Scenario 3 can prove the runtime `--base-url` is authoritative.
>
> `CONSUMER_ONLY_DIR` exercises the unresolved-precondition global-error path from the feature spec without relying on implementation-specific fixture files.

---

## Scenario 1: Single-file happy path produces compact stdout and report artifacts

**Purpose:** Happy path for a valid single-file invocation with all required inputs, expecting a successful run and both report artifacts.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Use an isolated temp working directory. Create `./auth.json` as a valid auth config and `./fixtures/passing-single.md` as one valid scenario file targeting a reachable REST server at `https://api.example.com`.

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
  - `./reports/<datetime>/<datetime>_run.json`: file exists; JSON validates the `report.schema.json` shape for a successful run; `outcome` is `success`; `baseUrl` is `https://api.example.com`; `summary.total` is `1`; `results` contains exactly one entry with `status` `passed`
  - `./reports/<datetime>/<datetime>_summary.csv`: file exists; CSV contains a header row and one scenario result row

---

## Scenario 2: Recursive folder run returns exit 1 when any scenario fails

**Purpose:** Failure-run path for a recursive folder invocation where execution completes, at least one scenario fails, and report artifacts are still written.

**Command:** `--scenarios ./fixtures/mixed --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 4`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Use an isolated temp working directory. Create `./fixtures/mixed/` with two valid Markdown scenario files in the folder tree, one designed to pass and one designed to fail on expected-vs-actual comparison. Keep the backing REST server reachable at `https://api.example.com`.

**Expected Result:**

- **Exit Code:** 1
- **Stdout:**

```json
{
  "outcome": "failure",
  "summary": {
    "total": 2,
    "passed": 1,
    "failed": 1,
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
  - `./reports/<datetime>/<datetime>_run.json`: file exists; `outcome` is `failure`; `summary.failed` is `1`; `results` contains one `passed` entry and one `failed` entry; failed entry includes at least one `diffs[]` object
  - `./reports/<datetime>/<datetime>_summary.csv`: file exists; CSV contains a header row and two scenario result rows

---

## Scenario 3: Runtime base URL overrides the documentary Base URL in the scenario file

**Purpose:** Critical edge case proving all requests are sent to the runtime `--base-url` even when the scenario file documents a different Base URL.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Reuse the valid `./auth.json` fixture. Create `./fixtures/passing-single.md` so its documentary Base URL is not `https://staging.example.com`, and ensure a reachable REST server is available at the runtime base URL.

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

---

## Scenario 4: Missing required base URL aborts before execution

**Purpose:** Missing required flag coverage for `--base-url`, expecting a global input error and no report artifacts.

**Command:** `--scenarios ./fixtures/passing-single.md --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Create the same valid scenario and auth fixtures used by the happy path.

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
      "kind": "input",
      "detail": "<present_string>"
    }
  ]
}
```

- **Stderr:** N/A
- **Output Files:** None

---

## Scenario 5: Malformed auth-config JSON aborts before execution

**Purpose:** Invalid value coverage for `--auth-config`, proving malformed authentication configuration is rejected as a global input error.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth-malformed.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Create `./fixtures/passing-single.md` as a valid scenario file and `./auth-malformed.json` as syntactically invalid JSON.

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
      "kind": "input",
      "detail": "<present_string>"
    }
  ]
}
```

- **Stderr:** N/A
- **Output Files:** None

---

## Scenario 6: Invalid timeout value is rejected

**Purpose:** Invalid value coverage for the optional `--timeout` flag, using a non-duration token.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --timeout not-a-duration`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Reuse the valid scenario and auth fixtures from Scenario 1.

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
      "kind": "input",
      "detail": "<present_string>"
    }
  ]
}
```

- **Stderr:** N/A
- **Output Files:** None

---

## Scenario 7: Invalid max parallelism below the documented minimum is rejected

**Purpose:** Boundary validation for `--max-parallelism`, which must be at least `1` per the CLI contract.

**Command:** `--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 0`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Reuse the valid scenario and auth fixtures from Scenario 1.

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
      "kind": "input",
      "detail": "<present_string>"
    }
  ]
}
```

- **Stderr:** N/A
- **Output Files:** None

---

## Scenario 8: Unresolved precondition aborts the run before dependent requests

**Purpose:** Critical edge case coverage for unresolved preconditions, expecting a global precondition error and no report artifacts.

**Command:** `--scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** Create `./fixtures/consumer-only/` with a valid scenario file that references a runtime precondition variable which no scenario in the provided set produces. Keep the file syntactically valid so the failure is specifically about precondition resolution.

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
