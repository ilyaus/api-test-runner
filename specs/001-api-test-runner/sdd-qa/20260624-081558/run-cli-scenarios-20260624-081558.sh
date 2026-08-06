#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
REPO_ROOT=$(cd -- "${SCRIPT_DIR}/../../../.." && pwd)

RUN_DIR=${RUN_DIR:-specs/001-api-test-runner/sdd-qa/20260624-081558}
SCENARIO_ROOT=${SCENARIO_ROOT:-specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios}
CLI_SCENARIO_TESTS_DIR=${CLI_SCENARIO_TESTS_DIR:-specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios/cli/tests}
CLI_JOURNEYS_DIR=${CLI_JOURNEYS_DIR:-specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios/cli/journeys}
CLI_CONTRACT=${CLI_CONTRACT:-specs/001-api-test-runner/contracts/cli.md}
CLI_BIN=${CLI_BIN:-bin/api-test-runner}

if [[ "${RUN_DIR}" = /* ]]; then
  RUN_DIR_ABS=${RUN_DIR}
else
  RUN_DIR_ABS=${REPO_ROOT}/${RUN_DIR}
fi
if [[ "${CLI_BIN}" != /* ]]; then
  CLI_BIN=${REPO_ROOT}/${CLI_BIN}
fi

REPORT_DIR=${RUN_DIR_ABS}/reports/cli
SUMMARY_REPORT_PATH=${REPORT_DIR}/summary-report.md
RUN_AT=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

declare -a TEMP_PATHS=()
declare -a SUMMARY_ROWS=()

total_count=0
passed_count=0
failed_count=0
skipped_count=0
runner_failures=0

current_report=
current_source=
file_total=0
file_passed=0
file_failed=0
file_skipped=0
case_result=
declare -a case_checks=()

last_workdir=
last_stdout_file=
last_stderr_file=
last_stdout=
last_stderr=
last_rc=0
last_stdout_kind=text
last_report_dir=
last_summary_csv=
last_detailed_json=

register_temp() { TEMP_PATHS+=("$1"); }
cleanup() {
  local path
  for path in "${TEMP_PATHS[@]:-}"; do
    [[ -n "${path}" && -e "${path}" ]] && rm -rf -- "${path}"
  done
}
trap cleanup EXIT

append_report() { printf '%s\n' "$1" >>"${current_report}"; }
pass_check() { case_checks+=("PASS: $1"); }
fail_check() { case_checks+=("FAIL: $1"); case_result=FAIL; }

reset_case() {
  case_result=PASS
  case_checks=()
  last_report_dir=
  last_summary_csv=
  last_detailed_json=
}

start_report() {
  current_source=$1
  current_report=$2
  file_total=0
  file_passed=0
  file_failed=0
  file_skipped=0
  mkdir -p -- "${REPORT_DIR}"
  : >"${current_report}"
  append_report "# CLI Scenario Report"
  append_report ""
  append_report "- Source spec path: ${current_source}"
  append_report "- Run timestamp (UTC): ${RUN_AT}"
  append_report "- Resolved CLI_BIN: ${CLI_BIN}"
  append_report ""
}

finish_case() {
  append_report "#### Checks"
  local check
  for check in "${case_checks[@]-}"; do
    append_report "- ${check}"
  done
  append_report "- Overall result: ${case_result}"
  append_report ""
  file_total=$((file_total + 1))
  total_count=$((total_count + 1))
  case "${case_result}" in
    PASS)
      file_passed=$((file_passed + 1))
      passed_count=$((passed_count + 1))
      ;;
    FAIL)
      file_failed=$((file_failed + 1))
      failed_count=$((failed_count + 1))
      runner_failures=$((runner_failures + 1))
      ;;
    SKIP)
      file_skipped=$((file_skipped + 1))
      skipped_count=$((skipped_count + 1))
      ;;
  esac
}

finish_report() {
  append_report "## Totals"
  append_report "- Total: ${file_total}"
  append_report "- Passed: ${file_passed}"
  append_report "- Failed: ${file_failed}"
  append_report "- Skipped: ${file_skipped}"
  append_report ""
  local overall=PASS
  (( file_failed > 0 )) && overall=FAIL
  (( file_failed == 0 && file_skipped > 0 )) && overall=SKIP
  SUMMARY_ROWS+=("${current_source}|${current_report}|${file_total}|${file_passed}|${file_failed}|${file_skipped}|${overall}")
}

write_summary() {
  mkdir -p -- "${REPORT_DIR}"
  : >"${SUMMARY_REPORT_PATH}"
  {
    printf '# CLI Scenario Summary\n\n'
    printf -- '- Source scenario input: %s\n' "${SCENARIO_ROOT}"
    printf -- '- Run timestamp (UTC): %s\n' "${RUN_AT}"
    printf -- '- Resolved CLI_BIN: %s\n' "${CLI_BIN}"
    printf -- '- Report directory path: %s\n\n' "${REPORT_DIR}"
    printf '| Source file | Report path | Scenario/step count | Passed | Failed | Skipped | Overall result |\n'
    printf '| --- | --- | ---: | ---: | ---: | ---: | --- |\n'
  } >>"${SUMMARY_REPORT_PATH}"
  local row source report total passed failed skipped overall
  for row in "${SUMMARY_ROWS[@]}"; do
    IFS='|' read -r source report total passed failed skipped overall <<<"${row}"
    printf '| %s | %s | %s | %s | %s | %s | %s |\n' "$source" "$report" "$total" "$passed" "$failed" "$skipped" "$overall" >>"${SUMMARY_REPORT_PATH}"
  done
  {
    printf '\n## Grand Totals\n\n'
    printf -- '- Total: %s\n' "${total_count}"
    printf -- '- Passed: %s\n' "${passed_count}"
    printf -- '- Failed: %s\n' "${failed_count}"
    printf -- '- Skipped: %s\n' "${skipped_count}"
  } >>"${SUMMARY_REPORT_PATH}"
}

render_case_header() {
  append_report "$1"
  append_report ""
  append_report "- Purpose: $2"
  append_report "- Command invoked: $3"
  append_report "- Working directory: ${last_workdir}"
}

render_streams() {
  append_report "- Captured exit code: ${last_rc}"
  append_report "- Stdout:"
  if [[ "${last_stdout_kind}" == json ]]; then
    append_report '```json'
  else
    append_report '```text'
  fi
  if [[ -n "${last_stdout}" ]]; then
    printf '%s\n' "${last_stdout}" >>"${current_report}"
  else
    append_report '(empty)'
  fi
  append_report '```'
  append_report "- Stderr:"
  append_report '```text'
  if [[ -n "${last_stderr}" ]]; then
    printf '%s\n' "${last_stderr}" >>"${current_report}"
  else
    append_report '(empty)'
  fi
  append_report '```'
}

run_cli() {
  local workdir=$1
  shift
  local out err rc
  out=$(mktemp)
  err=$(mktemp)
  register_temp "${out}"
  register_temp "${err}"
  last_workdir=${workdir}
  pushd "${workdir}" >/dev/null
  set +e
  "${CLI_BIN}" "$@" >"${out}" 2>"${err}"
  rc=$?
  set -e
  popd >/dev/null
  last_stdout_file=${out}
  last_stderr_file=${err}
  last_rc=${rc}
  last_stdout=$(cat "${out}")
  last_stderr=$(cat "${err}")
  last_stdout_kind=text
  if [[ -s "${out}" ]] && jq -e . >/dev/null 2>&1 <"${out}"; then
    last_stdout_kind=json
    last_stdout=$(jq -c . <"${out}")
  fi
}

assert_exit() {
  local expected=$1
  [[ "${last_rc}" -eq "${expected}" ]] && pass_check "exit code expected ${expected}, got ${last_rc}" || fail_check "exit code expected ${expected}, got ${last_rc}"
}
assert_json() {
  local file=$1 expr=$2 ok=$3 bad=$4
  jq -e "${expr}" >/dev/null 2>&1 <"${file}" && pass_check "${ok}" || fail_check "${bad}"
}
assert_csv_rows() {
  local file=$1 expected=$2
  local actual
  actual=$(awk 'END { print NR }' "${file}")
  [[ "${actual}" == "${expected}" ]] && pass_check "CSV row count expected ${expected}, got ${actual}" || fail_check "CSV row count expected ${expected}, got ${actual}"
}
load_report_paths() {
  last_report_dir=$(jq -r '.reportDirectory // empty' <"${last_stdout_file}")
  last_summary_csv=$(jq -r '.summaryCsvPath // empty' <"${last_stdout_file}")
  last_detailed_json=$(jq -r '.detailedJsonPath // empty' <"${last_stdout_file}")
}
assert_reports_present() {
  load_report_paths
  [[ -n "${last_report_dir}" && -n "${last_summary_csv}" && -n "${last_detailed_json}" ]] && pass_check 'stdout advertised report paths' || { fail_check 'stdout missing one or more report paths'; return; }
  [[ -d "${last_workdir}/${last_report_dir}" ]] && pass_check "${last_report_dir} exists" || fail_check "${last_report_dir} expected to exist"
  [[ -f "${last_workdir}/${last_summary_csv}" ]] && pass_check "${last_summary_csv} exists" || fail_check "${last_summary_csv} expected to exist"
  [[ -f "${last_workdir}/${last_detailed_json}" ]] && pass_check "${last_detailed_json} exists" || fail_check "${last_detailed_json} expected to exist"
}
assert_no_reports() {
  assert_json "${last_stdout_file}" 'has("reportDirectory") | not' 'stdout omitted reportDirectory as expected' 'stdout unexpectedly included reportDirectory'
  assert_json "${last_stdout_file}" 'has("summaryCsvPath") | not' 'stdout omitted summaryCsvPath as expected' 'stdout unexpectedly included summaryCsvPath'
  assert_json "${last_stdout_file}" 'has("detailedJsonPath") | not' 'stdout omitted detailedJsonPath as expected' 'stdout unexpectedly included detailedJsonPath'
  [[ ! -e "${last_workdir}/reports" ]] && pass_check 'working directory has no reports path' || fail_check 'working directory unexpectedly created reports path'
}

validate_success_api() {
  local base_url=$1 total=$2
  assert_exit 0
  assert_json "${last_stdout_file}" '.outcome == "success"' 'stdout outcome is success' 'stdout outcome expected success'
  assert_json "${last_stdout_file}" ".summary.total == ${total} and .summary.passed == ${total} and .summary.failed == 0 and .summary.skipped == 0" 'stdout summary matched expected totals' 'stdout summary totals did not match expected success run'
  assert_json "${last_stdout_file}" '.globalErrorCount == 0' 'stdout globalErrorCount is 0' 'stdout globalErrorCount expected 0'
  assert_reports_present
  assert_json "${last_workdir}/${last_detailed_json}" ".baseUrl == \"${base_url}\"" 'detailed report baseUrl matched runtime base URL' 'detailed report baseUrl mismatch'
}
validate_recursive_failure() {
  assert_exit 1
  assert_json "${last_stdout_file}" '.outcome == "failure"' 'stdout outcome is failure' 'stdout outcome expected failure'
  assert_json "${last_stdout_file}" '.summary.total == 2 and .summary.passed == 1 and .summary.failed == 1 and .summary.skipped == 0' 'stdout summary matched expected mixed totals' 'stdout summary totals did not match expected mixed outcome'
  assert_json "${last_stdout_file}" '.globalErrorCount == 0' 'stdout globalErrorCount is 0' 'stdout globalErrorCount expected 0'
  assert_reports_present
  assert_json "${last_workdir}/${last_detailed_json}" '.outcome == "failure" and .summary.failed == 1' 'detailed report recorded one failed scenario' 'detailed report expected failure with one failed scenario'
  assert_json "${last_workdir}/${last_detailed_json}" '([.results[].status] | sort) == ["failed", "passed"]' 'detailed report contains one passed and one failed result' 'detailed report did not contain one passed and one failed result'
  assert_json "${last_workdir}/${last_detailed_json}" '[.results[] | select(.status == "failed") | .diffs | length] | any(. > 0)' 'failed result included at least one diff' 'failed result did not include any diffs'
  assert_csv_rows "${last_workdir}/${last_summary_csv}" 3
}
validate_global_error() {
  local kind=$1
  assert_exit 2
  assert_json "${last_stdout_file}" '.outcome == "failure"' 'stdout outcome is failure' 'stdout outcome expected failure'
  assert_json "${last_stdout_file}" '.summary.total == 0 and .summary.passed == 0 and .summary.failed == 0 and .summary.skipped == 0' 'stdout summary stayed at zero totals' 'stdout summary expected zero totals for global error'
  assert_json "${last_stdout_file}" '.globalErrorCount >= 1' 'stdout globalErrorCount is non-zero' 'stdout globalErrorCount expected at least 1'
  assert_json "${last_stdout_file}" ".globalErrors[0].kind == \"${kind}\"" "first global error kind is ${kind}" "first global error kind expected ${kind}"
  assert_json "${last_stdout_file}" '.globalErrors[0].detail | type == "string" and length > 0' 'first global error detail is present' 'first global error detail expected a non-empty string'
  assert_no_reports
}
validate_staging_override() {
  validate_success_api https://staging.example.com 1
  assert_json "${last_workdir}/${last_detailed_json}" '[.results[].request.url | startswith("https://staging.example.com")] | all' 'all request URLs used the runtime staging base URL' 'one or more request URLs did not use the runtime staging base URL'
}
validate_stateful_success() {
  validate_success_api https://api.example.com 2
  assert_json "${last_workdir}/${last_detailed_json}" '[.results[] | select(.file == "nested/GET-notes-noteId.md") | .request.url | contains("/notes/")] | any' 'consumer request URL contains producer-derived note id' 'consumer request URL did not include the producer-derived note id'
}

create_auth() {
  cat >"$1" <<'JSON'
{
  "valid_oauth2_token": "mock-token",
  "ENTITLEMENTS_USER_1": "notes:read notes:write",
  "ENTITLEMENTS_INVALID": "notes:read"
}
JSON
}
create_malformed_auth() { printf '{"valid_oauth2_token": ' >"$1"; }
create_passing_single() {
  cat >"$1" <<'MD'
# POST /notes - Test Scenarios

Source: `specs/001-api-test-runner/contracts/cli.md`

Base URL: `http://documentary.invalid`

---

## Scenario 1: Create a note

**Purpose:** Happy path scenario for one valid note create request.

**Endpoint:** `POST /notes`

**Payload:**

```json
{
  "entityReferenceId": "CUST-001234",
  "content": "Initial test note for QA run 20260624-081558.",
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
  "content": "Initial test note for QA run 20260624-081558.",
  "status": "ACTIVE",
  "tags": [
    { "tagKey": "category", "tagValue": "qa-test" }
  ],
  "createdBy": "<string>",
  "createdAt": "<datetime>",
  "updatedAt": "<datetime>",
  "replyCount": 0
}
```
MD
}
create_mixed() {
  mkdir -p -- "$1/nested"
  create_passing_single "$1/POST-notes.md"
  cat >"$1/nested/GET-notes-missing.md" <<'MD'
# GET /notes/{noteId} - Test Scenarios

Source: `specs/001-api-test-runner/contracts/cli.md`

Base URL: `http://documentary.invalid`

---

## Scenario 1: Expect a missing note to succeed

**Purpose:** Intentionally fails assertion time so the run outcome is failure with one failed scenario.

**Endpoint:** `GET /notes/33333333-0000-0000-0000-000000000001`

**Payload:** N/A

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Accept": "application/json"
}
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:**

```json
{
  "noteId": "<present_string>"
}
```
MD
}
create_consumer_only() {
  cat >"$1" <<'MD'
# GET /notes/{noteId} - Test Scenarios

Source: `specs/001-api-test-runner/contracts/cli.md`

Base URL: `http://documentary.invalid`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
| --- | --- | --- | --- |
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenario 1 | Skip dependent scenarios if unavailable |

---

## Scenario 1: Retrieve the created note

**Purpose:** Reads the note created by the producer.

**Endpoint:** `GET /notes/{CREATED_NOTE_ID_1}`

**Payload:** N/A

**Headers:**

```json
{
  "Authorization": "Bearer <valid_oauth2_token>",
  "x-cat-entitlements": "<ENTITLEMENTS_USER_1>",
  "Accept": "application/json"
}
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:**

```json
{
  "noteId": "<present_string>"
}
```
MD
}
create_stateful_dir() {
  mkdir -p -- "$1/nested"
  cat >"$1/POST-notes.md" <<'MD'
# POST /notes - Test Scenarios

Base URL: `http://documentary.invalid`

---

## Scenario 1: Create a note

**Purpose:** Creates a note and returns its id.

**Endpoint:** `POST /notes`

**Payload:**

```json
{ "content": "hello" }
```

**Headers:**

```json
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_USER_1>" }
```

**Expected Result:**

- **Status Code:** 201 Created
- **Response Body:**

```json
{ "noteId": "<present_string>" }
```
MD
  cat >"$1/nested/GET-notes-noteId.md" <<'MD'
# GET /notes/{noteId} - Test Scenarios

Base URL: `http://documentary.invalid`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `CREATED_NOTE_ID_1` | `POST /notes` Scenario 1 response `.noteId` | Scenario 1 | Skip dependent scenarios if unavailable |

---

## Scenario 1: Retrieve the created note

**Purpose:** Reads the note created by the producer.

**Endpoint:** `GET /notes/{CREATED_NOTE_ID_1}`

**Payload:** N/A

**Headers:**

```json
{ "Authorization": "Bearer <valid_oauth2_token>", "x-cat-entitlements": "<ENTITLEMENTS_USER_1>" }
```

**Expected Result:**

- **Status Code:** 200 OK
- **Response Body:**

```json
{ "noteId": "<present_string>" }
```
MD
}

run_case() {
  local heading=$1 purpose=$2 shown_cmd=$3 setup_fn=$4 validate_spec=$5
  shift 5
  reset_case
  local workdir
  local -a validate_parts
  workdir=$(mktemp -d)
  register_temp "${workdir}"
  mkdir -p -- "${workdir}/fixtures"
  "${setup_fn}" "${workdir}"
  run_cli "${workdir}" "$@"
  render_case_header "${heading}" "${purpose}" "${shown_cmd}"
  render_streams
  read -r -a validate_parts <<<"${validate_spec}"
  "${validate_parts[@]}"
  finish_case
}

skip_step() {
  local heading=$1 purpose=$2 shown_cmd=$3 reason=$4
  reset_case
  case_result=SKIP
  render_case_header "${heading}" "${purpose}" "${shown_cmd}"
  append_report "- Captured exit code: not run"
  append_report "- Skip reason: ${reason}"
  append_report "#### Checks"
  append_report "- PASS: step skipped: ${reason}"
  append_report "- Overall result: SKIP"
  append_report ""
  finish_case
}

setup_single() { create_auth "$1/auth.json"; create_passing_single "$1/fixtures/passing-single.md"; }
setup_recursive() { create_auth "$1/auth.json"; create_mixed "$1/fixtures/mixed"; }
setup_malformed() { create_passing_single "$1/fixtures/passing-single.md"; create_malformed_auth "$1/auth-malformed.json"; }
setup_consumer() { create_auth "$1/auth.json"; mkdir -p -- "$1/fixtures/consumer-only"; create_consumer_only "$1/fixtures/consumer-only/GET-notes-noteId.md"; }
setup_recursive_journey() { create_auth "$1/auth.json"; mkdir -p -- "$1/fixtures/consumer-only"; create_consumer_only "$1/fixtures/consumer-only/GET-notes-noteId.md"; create_stateful_dir "$1/fixtures/stateful"; }
setup_single_journey() { create_auth "$1/auth.json"; create_passing_single "$1/fixtures/passing-single.md"; }

run_per_command_report() {
  start_report "specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios/cli/tests/api-test-runner.md" "${REPORT_DIR}/api-test-runner-report.md"
  run_case '### Scenario 1: Single-file happy path produces compact stdout and report artifacts' 'Happy path for a valid single-file invocation with all required inputs, expecting a successful run and both report artifacts.' '--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json' setup_single 'validate_success_api https://api.example.com 1' --scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json
  run_case '### Scenario 2: Recursive folder run returns exit 1 when any scenario fails' 'Failure-run path for a recursive folder invocation where execution completes, at least one scenario fails, and report artifacts are still written.' '--scenarios ./fixtures/mixed --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 4' setup_recursive validate_recursive_failure --scenarios ./fixtures/mixed --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 4
  run_case '### Scenario 3: Runtime base URL overrides the documentary Base URL in the scenario file' 'Critical edge case proving all requests are sent to the runtime --base-url even when the scenario file documents a different Base URL.' '--scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json' setup_single validate_staging_override --scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json
  run_case '### Scenario 4: Missing required base URL aborts before execution' 'Missing required flag coverage for --base-url, expecting a global input error and no report artifacts.' '--scenarios ./fixtures/passing-single.md --auth-config ./auth.json' setup_single 'validate_global_error input' --scenarios ./fixtures/passing-single.md --auth-config ./auth.json
  run_case '### Scenario 5: Malformed auth-config JSON aborts before execution' 'Invalid value coverage for --auth-config, proving malformed authentication configuration is rejected as a global input error.' '--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth-malformed.json' setup_malformed 'validate_global_error input' --scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth-malformed.json
  run_case '### Scenario 6: Invalid timeout value is rejected' 'Invalid value coverage for the optional --timeout flag, using a non-duration token.' '--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --timeout not-a-duration' setup_single 'validate_global_error input' --scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --timeout not-a-duration
  run_case '### Scenario 7: Invalid max parallelism below the documented minimum is rejected' 'Boundary validation for --max-parallelism, which must be at least 1 per the CLI contract.' '--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 0' setup_single 'validate_global_error input' --scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 0
  run_case '### Scenario 8: Unresolved precondition aborts the run before dependent requests' 'Critical edge case coverage for unresolved preconditions, expecting a global precondition error and no report artifacts.' '--scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json' setup_consumer 'validate_global_error precondition' --scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json
  finish_report
}

run_recursive_journey_report() {
  start_report "specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios/cli/journeys/journey-recursive-discovery-and-precondition-diagnostics.md" "${REPORT_DIR}/journey-recursive-discovery-and-precondition-diagnostics-report.md"
  local workdir
  workdir=$(mktemp -d)
  register_temp "${workdir}"
  mkdir -p -- "${workdir}/fixtures"
  setup_recursive_journey "${workdir}"
  reset_case
  run_cli "${workdir}" --scenarios ./fixtures/stateful --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 8
  render_case_header '### Step 1: Execute a recursively discovered stateful scenario set' 'Confirm the CLI can discover scenario files recursively and execute a producer-before-consumer set successfully.' '--scenarios ./fixtures/stateful --base-url https://api.example.com --auth-config ./auth.json --max-parallelism 8'
  render_streams
  validate_stateful_success
  finish_case
  if [[ "${case_result}" == FAIL ]]; then
    skip_step '### Step 2: Re-run with the producer removed to validate unresolved-precondition diagnostics' 'Confirm the CLI aborts with a global precondition error before sending the dependent request when the producing scenario is absent.' '--scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json' 'prior step 1 failed'
  else
    reset_case
    run_cli "${workdir}" --scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json
    render_case_header '### Step 2: Re-run with the producer removed to validate unresolved-precondition diagnostics' 'Confirm the CLI aborts with a global precondition error before sending the dependent request when the producing scenario is absent.' '--scenarios ./fixtures/consumer-only --base-url https://api.example.com --auth-config ./auth.json'
    render_streams
    validate_global_error precondition
    finish_case
  fi
  finish_report
}

run_single_journey_report() {
  start_report "specs/001-api-test-runner/sdd-qa/20260624-081558/generated-scenarios/cli/journeys/journey-single-file-environment-validation.md" "${REPORT_DIR}/journey-single-file-environment-validation-report.md"
  local workdir
  workdir=$(mktemp -d)
  register_temp "${workdir}"
  mkdir -p -- "${workdir}/fixtures"
  setup_single_journey "${workdir}"
  reset_case
  run_cli "${workdir}" --scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json
  render_case_header '### Step 1: Execute a valid single scenario file' 'Confirm the CLI succeeds against a reachable REST server when given one valid scenario file, a runtime base URL, and a valid auth config.' '--scenarios ./fixtures/passing-single.md --base-url https://api.example.com --auth-config ./auth.json'
  render_streams
  validate_success_api https://api.example.com 1
  finish_case
  if [[ "${case_result}" == FAIL ]]; then
    skip_step '### Step 2: Re-run the same scenario file against a different runtime base URL' 'Confirm the runtime --base-url remains authoritative even when the scenario file documents a different Base URL.' '--scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json' 'prior step 1 failed'
  else
    reset_case
    run_cli "${workdir}" --scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json
    render_case_header '### Step 2: Re-run the same scenario file against a different runtime base URL' 'Confirm the runtime --base-url remains authoritative even when the scenario file documents a different Base URL.' '--scenarios ./fixtures/passing-single.md --base-url https://staging.example.com --auth-config ./auth.json'
    render_streams
    validate_staging_override
    finish_case
  fi
  finish_report
}

main() {
  command -v jq >/dev/null 2>&1 || { echo 'jq is required' >&2; exit 2; }
  [[ -x "${CLI_BIN}" ]] || { echo "CLI_BIN is not executable: ${CLI_BIN}" >&2; exit 2; }
  mkdir -p -- "${REPORT_DIR}"
  run_per_command_report
  run_recursive_journey_report
  run_single_journey_report
  write_summary
  (( runner_failures == 0 ))
}

main "$@"
