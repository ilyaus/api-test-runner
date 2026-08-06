# Helios QA CLI Scenario Template

This template is the canonical contract between generated CLI scenario files and
the CLI scenario runner. It has two scenario forms:

- **Per-command scenarios** — one file per command/subcommand, validating a single
  invocation (happy path, missing required flag, invalid value, boundary case).
- **Journey scenarios** — one file per user journey, validating an ordered sequence
  of commands that mimics a real end-to-end workflow, with state flowing from one
  step's output into the next step's input.

A CLI has **no authentication/entitlement concept**. Any credential or config a
command accepts (for example `--auth-config` or `--config`) is an ordinary input
argument and is expressed as a normal flag — never as a cross-cutting auth header.

## Deterministic File Names

### Per-command scenario files

Save each command scenario file as:

```text
<command>-<subcommand-slug>.md
```

Rules:

- `<command>` is the CLI program's primary command, lowercased (for example
  `get-data`). When the program is invoked as `<binary> <subcommand>`, use the
  subcommand here.
- `<subcommand-slug>` is any further subcommand path joined with hyphens, or omitted
  when there is none.
- Replace every space and `/` with `-`.
- Remove characters other than letters, numbers, and hyphens.
- Collapse repeated hyphens and trim leading/trailing hyphens.

Examples:

- command `get-data` -> `get-data.md`
- command `compare-data` -> `compare-data.md`
- command `config validate` -> `config-validate.md`

### Journey scenario files

Save each journey scenario file as:

```text
journey-<slug>.md
```

where `<slug>` is a short kebab-case name derived from the journey/user-story title
(letters, numbers, hyphens only; repeated hyphens collapsed).

Examples:

- "Generate then compare two reports" -> `journey-generate-then-compare.md`
- User Story 1 "Aggregate exceptions" -> `journey-us1-aggregate-exceptions.md`

## Per-Command Markdown Format

Copy the following structure exactly for each generated per-command scenario file.
Replace bracketed placeholders with concrete values derived from the CLI contract.

````markdown
# [COMMAND] - Test Scenarios

Source: `[relative/path/to/contracts/cli.md]`

CLI: `[program name or repo-relative entry point]`

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `DATA_REPORT_PATH_1` | `get-data` Scenario 1 stdout/output file `./output/data-*.json` | Scenario 3 | Use setup resource (create then mutate) |

> [One short note per non-obvious precondition: why the dependency exists, which
> command produces it, and what the runner should do when it is missing.]

---

## Scenario 1: [Short scenario title]

**Purpose:** [Why this scenario exists, such as happy path, missing required flag, invalid value, or boundary case]

**Command:** `[COMMAND with all flags/args, for example get-data --config ./config.json]`

**Stdin:** N/A

**Env:**

```json
{
  "EXAMPLE_VAR": "value"
}
```

**Working Dir / Fixtures:** [Describe the temp working directory and any fixture files the runner must create before invoking, for example "create ./config.json with one bucket"; or "N/A"]

**Expected Result:**

- **Exit Code:** [integer exit code, for example 0]
- **Stdout:**

```json
{
  "example": "representative stdout when stdout is JSON, or a short text shape"
}
```

- **Stderr:** [Expected diagnostic substring or shape, or "Empty" / "N/A"]
- **Output Files:**
  - `./output/data-<timestamp>.json`: [assertions — file exists; when JSON, the required fields/types to check]
  - or `None`

---

## Scenario 2: [Short scenario title]

**Purpose:** [Why this scenario exists, for example missing required flag]

**Command:** `[COMMAND missing a required flag]`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** N/A

**Expected Result:**

- **Exit Code:** [non-zero exit code]
- **Stdout:** Empty (or "N/A")
- **Stderr:** `<present_string>` (a clear error message is present; do not assert exact text)
- **Output Files:** None
````

## Journey Markdown Format

Copy the following structure exactly for each generated journey scenario file.

````markdown
# Journey: [Short journey title] - Test Scenario

Source: `[relative/path/to/contracts/cli.md]`

CLI: `[program name or repo-relative entry point]`

**Journey Source:** [the journey doc path or spec user-story reference this journey traces to, for example `specs/.../spec.md` User Story 2]

## Runtime Preconditions

| Variable | Source | Required By | Runner Behavior |
|---|---|---|---|
| `DATA_REPORT_PATH` | Step 1 `get-data` output file `./output/data-*.json` | Step 2 | Skip dependent steps if unavailable |

> [One short note per non-obvious precondition: which step produces the value and
> what the runner should do when it is missing.]

---

### Step 1: [Short step title]

**Purpose:** [What this step accomplishes in the workflow]

**Command:** `[COMMAND with all flags/args]`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** [fixtures the runner must create before this step, or "N/A"]

**Expected Result:**

- **Exit Code:** 0
- **Stdout:** [shape or "N/A"]
- **Stderr:** [shape or "Empty"]
- **Output Files:**
  - `./output/data-<timestamp>.json`: file exists; captured into `DATA_REPORT_PATH`

---

### Step 2: [Short step title]

**Purpose:** [What this step accomplishes; how it consumes the prior step's output]

**Command:** `[COMMAND consuming ${DATA_REPORT_PATH} or a flag derived from it]`

**Stdin:** N/A

**Env:** N/A

**Working Dir / Fixtures:** [reuse the same working dir as Step 1]

**Expected Result:**

- **Exit Code:** 0
- **Stdout:** [shape]
- **Stderr:** [shape or "Empty"]
- **Output Files:**
  - `./output/compare-<timestamp>.json`: file exists; required fields present
````

## Format Rules

- The per-command H1 title MUST be `# [COMMAND] - Test Scenarios`. The journey H1
  title MUST be `# Journey: [title] - Test Scenario`.
- `Source` MUST be the relative path to the CLI contract (`contracts/cli.md`) used
  to generate the scenarios.
- `CLI` MUST be present. Use the program name from the contract, or a repo-relative
  entry point when known. The runner resolves the actual executable from `CLI_BIN`.
- Journey files MUST include a `**Journey Source:**` line naming the journey doc or
  spec user story the journey traces to.
- A `## Runtime Preconditions` section is OPTIONAL for per-command files (include it
  only when a scenario depends on state produced earlier in the run) and is the
  normal mechanism by which journey steps share state. Place it after the `CLI`
  line and before the first `---` separator. A missing section MUST be treated as
  "no runtime dependencies" by the runner.
- Separate per-command scenarios with `---` and use `## Scenario N: Title`, where
  `N` starts at `1` and increments by one.
- Separate journey steps with `---` and use `### Step N: Title`, where `N` starts at
  `1` and increments by one. Steps run in order; a failed step short-circuits the
  journey and later steps are recorded as skipped.
- Use bold labels exactly as shown: `**Purpose:**`, `**Command:**`, `**Stdin:**`,
  `**Env:**`, `**Working Dir / Fixtures:**`, and `**Expected Result:**`. There are
  NO `**Headers:**` or auth labels — those were HTTP-only.
- `Command` MUST contain the full invocation as the user would type it after the CLI
  program name (subcommand, flags, positional args). Do not include the resolved
  absolute binary path; the runner prepends `CLI_BIN`.
- For no stdin, write `**Stdin:** N/A`. For stdin input, put `**Stdin:**` on its own
  line followed by a fenced block (json or text).
- For no environment overrides, write `**Env:** N/A`. Otherwise `**Env:**` on its
  own line followed by a fenced `json` object.
- Expected exit code MUST be a bullet in the form `- **Exit Code:** <integer>`.
- `- **Stdout:**` is followed by a fenced block when a concrete shape is expected,
  or `Empty` / `N/A` on the same line.
- `- **Stderr:**` carries an expected diagnostic substring/shape, or `Empty` / `N/A`.
- `- **Output Files:**` is followed by a bullet list of `path: assertions`, or the
  word `None` on the same line.

## Assertion Authoring Rules

- **Exit code is the primary, mandatory expectation** for every scenario/step. It
  is the CLI analog of an HTTP status code: take it from the contract's documented
  success (`0`) and failure (non-zero / specific codes such as `1`, `2`) behavior.
- **Stdout** is validated by shape when it is JSON (required fields present, correct
  JSON types, request-echo/stable values), and by literal substring/presence when it
  is human-readable text. Do not assert exact full free-text output.
- **Error output is validated by structure/presence only.** For failure scenarios,
  assert the exit code and that a clear error message is present on stderr (or
  stdout), but do NOT exact-match or invent human-readable error text. Use
  `<present_string>` for required-but-free-text messages.
- **Output files** are validated by existence first, then (for JSON artifacts) by
  required-field presence and JSON type, mirroring the response-body rules of the
  API flow. For oversized artifacts, assert shape/counts rather than dumping
  contents.
- Avoid index-specific assertions on arrays/collections unless the contract defines
  stable ordering.

## Boundary Placeholders

For size and boundary cases that require long strings or large arrays as input
(stdin or fixture file contents), use compact typed placeholders the runner expands
programmatically, not inlined large values:

- `<string_of_N_characters>` — a string of exactly `N` characters.
- `<array_of_N_SchemaName_objects>` — a JSON array of exactly `N` objects, each a
  minimal valid instance of `SchemaName` resolved from a `*.schema.json` referenced
  by the contract.

Do not introduce placeholder formats other than these and `<present_string>`.

## Runtime Preconditions Section

This section is the structured contract for scenarios/steps whose execution depends
on state created earlier in the same run. The generator emits it; the runner
consumes it to bind runtime values (output file paths, captured stdout values),
order steps, and decide when to skip rather than emit false failures.

The section is a single Markdown table with exactly these four columns, optionally
followed by short `>` blockquote notes:

| Column | Meaning |
|---|---|
| `Variable` | Stable, runner-facing name for the captured value, for example `DATA_REPORT_PATH`, `COMPARE_REPORT_PATH`, or `CONFIG_PATH`. Reuse the same name across files/steps when the same producer value is consumed. |
| `Source` | Where the value comes from, expressed only in contract terms: the producing command and the stdout field or output-file glob it writes, for example "`get-data` Step 1 output file `./output/data-*.json`". Setup-only fixtures state how the runner must create them, for example "create `./config.json` with two buckets". |
| `Required By` | Which scenarios/steps consume the value, for example `Step 2` or `Scenarios 1, 3`. |
| `Runner Behavior` | What the runner should do when the value is unavailable. Use one of: `Skip dependent scenarios if unavailable`, `Use setup resource (create then mutate)`, `Fetch live before the request`, or `Use missing-path for intentional not-found`. |

Authoring rules for this section:

- Every `Variable` MUST be traceable to a producing command/output documented in the
  same CLI contract, or to an explicit setup sequence built only from documented
  commands. Never introduce a value that cannot be produced from the contract.
- Name variables consistently so a runner can bind a producer's output in one step
  to a consumer's flag/arg in a later step.
- Use `Use missing-path for intentional not-found` ONLY for scenarios that
  deliberately assert a missing-input/error path. Happy-path scenarios MUST NOT
  depend on a path the run never creates.
- Keep blockquote notes to one or two short lines per non-obvious precondition.
- Backward compatibility: files without this section are stateless and MUST be
  parsed as such by the runner.
