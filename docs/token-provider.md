# Implement support for token provider

## Overview

When test scenarios require an OAuth2 token, the test runner will call a token provider service to obtain a valid token. The token provider service is expected to be running and accessible at the URL specified in the configuration file.

Token-provider auth mode is configured through `tokenProviderAuth`:

* `type: "None"` for local providers that do not require auth.
* `type: "OAuth2.0"` for deployed providers protected by MS Entra.

In OAuth2.0 mode, the runner first obtains an Entra access token using client-credentials and sends `Authorization: Bearer <access_token>` to the token provider request.

The runner reads Entra credentials from environment variables:

* `AEX_CLIENT_ID`
* `AEX_CLIENT_SECRET`

Test scenarios will have headers defined as:

```json
{
  "Authorization": "<USERTYPE|readwrite:TD00>",
  "Accept": "application/json"
}
```

If `--token-provider-config` is used, the runner replaces the placeholder with
a valid OAuth2 token obtained from the provider. If `--auth-config` is used,
the runner looks up `readwrite:TD00` as an exact key. Exactly one of these
configuration flags is required for non-dry runs.

Token provider is expecting the following request format:

```json
{
  "userType": "readwrite:TD00"
}
```

The token provider service will return a valid OAuth2 token in the following format:

```json
{
  "token": "eyJhb ...",
  "entitlements": "notes:read notes:write",
  "auth_target_id": "VisionLink",
  "retrieved_at": "2026-07-07T17:58:58.391523Z",
  "source": "cache"
}
```

API Test Runner should not cache or save tokens outside of runtime.

## Token-provider config examples

### Local (no auth)

```json
{
  "tokenProviderUrl": "http://localhost:8090/token",
  "tokenProviderAuth": {
    "type": "None"
  },
  "timeoutMs": 10000
}
```

### Deployed (MS Entra OAuth2)

```json
{
  "tokenProviderUrl": "https://aex-mlops-qa.platform.int.helios-internal.cat.com/api/tokenProvider/v1/tokens",
  "tokenProviderAuth": {
    "type": "OAuth2.0",
    "authUrl": "https://login.microsoftonline.com/ceb177bf-013b-49ab-8a9c-4abce32afc1e/oauth2/v2.0/token"
  },
  "defaultAuthTargetId": "test",
  "timeoutMs": 10000
}
```

The OAuth2 token request body follows:

* `grant_type=client_credentials`
* `scope=<AEX_CLIENT_ID>/.default`
* `client_id=<AEX_CLIENT_ID>`
* `client_secret=<AEX_CLIENT_SECRET>`

When `--use-entitlements` is set and the response contains non-empty
`entitlements`, the runner sends that value in `x-cat-entitlements` instead of
sending the token in `Authorization`. If `entitlements` is absent, the runner
keeps the token in `Authorization`.
