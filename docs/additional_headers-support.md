# Support for using additional headers in test calls

**Overview:** API Test Runner should support adding special headers to test REST API calls when requested.

## `x-cat-session-id` header

Add optional CLI argument `--use-session-id`.  When included, API Test Runnder must request session ID from token provider.  Session ID only valid when token provider is used.  If token provider config is not present, error must be thrown.

The following payload will instruct token provider to return `sessionId` as part of response:

```json
{
  "userType": "readwrite:TD00",
  "provideSessionId": true
}
```

Token provider's response will include `sessionId`.  The value of `sessionId` should be passed in new `x-cat-session-id` header.

## `x-cat-entitlements` header

When `--use-entitlements` argument is used, additional `--domain` argument should be required.  The value of `--domain` argument should be directly passed to token provider:

```json
{
  "userType": "readwrite:TD00",
  "domain": "notes",
  "provideSessionId": true
}
```

## `x-cat-api-key` header

New `x-cat-api-key` header should be included in all test REST API calls when `X_CAT_API_KEY` environment variable is found.  If there is no such environment variable (`X_CAT_API_KEY`), `x-cat-api-key` header should not added.
