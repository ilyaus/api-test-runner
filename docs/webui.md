# Experimental web UI (spike)

> **Status: exploratory design spike, not a production feature.** `cmd/webui` is a thin
> adapter over `engine.Run`, exactly like the CLI. It has no authentication, no access
> control, and reads scenario/auth files from the server's local filesystem — do not
> expose it beyond localhost.

## Run it

```sh
make build
./bin/webui --addr :8080   # default :8080
```

Then open <http://localhost:8080>. The form mirrors the `cmd/runner` flags:
scenarios path, base URL, auth config path (or inline auth JSON), max parallelism,
timeout, and dry run. Paths are resolved relative to the server's working directory.

## Try a dry run against the samples

From the repository root:

- Scenarios path: `docs/samples`
- Base URL: `https://api.example.com`
- Auth config path: `tests/testdata/mock-auth.json`
- Dry run: checked

The page renders the outcome, summary counts, per-scenario results, and any global errors.

## Differences from the CLI

Unlike `cmd/runner`, the handler never calls `report.WriteArtifacts`: a non-dry run issues
live HTTP requests but writes no `reports/` artifacts, so the report exists only in the
HTTP response. This is deliberate — a long-lived server should not write to the filesystem
on every request — but it means the UI leaves no on-disk audit trail.

## API

`POST /api/run` accepts JSON and returns a `report.RunReport`:

```json
{
  "scenarios": "docs/samples",
  "baseUrl": "https://api.example.com",
  "authConfigPath": "tests/testdata/mock-auth.json",
  "authInline": {"NAME": "value"},
  "maxParallelism": 8,
  "timeout": "30s",
  "dryRun": true
}
```

Static assets are embedded with `embed`, so the binary is self-contained and builds
with `CGO_ENABLED=0`; no external build tooling is required.
