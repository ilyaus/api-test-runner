# Token Provider Wire Protocol

## Scenario placeholder

```json
{
  "Authorization": "<USERTYPE|readwrite:TD00>"
}
```

## Request

For each placeholder occurrence, the runner sends one `POST` request with:

```json
{
  "userType": "readwrite:TD00"
}
```

The request uses `Content-Type: application/json`. No credentials are attached
to the provider request.

## Response

The runner requires a non-empty `token`:

```json
{
  "token": "eyJhb...",
  "entitlements": "notes:read notes:write",
  "auth_target_id": "VisionLink",
  "retrieved_at": "2026-07-07T17:58:58.391523Z",
  "source": "cache"
}
```

The runner always requires `token`. With `--use-entitlements`, it uses a
non-empty optional `entitlements` value in `x-cat-entitlements`; when the field
is absent, it uses `token` in `Authorization`. The runner does not cache provider
responses.

## Failures

Non-2xx responses, invalid JSON, missing tokens, connection errors, and timeouts
produce a scenario `tokenError`. The target API is not called for that scenario.
