# Quickstart: Token Provider Support

## Scenario header

```json
{
  "Authorization": "<USERTYPE|readwrite:TD00>"
}
```

## Token-provider mode

Create a token-provider config:

```json
{
  "tokenProviderUrl": "http://localhost:8090/token",
  "tokenProviderAuth": {
    "type": "None"
  },
  "timeoutMs": 10000
}
```

Run with only the provider configuration:

```bash
api-test-runner \
  --scenarios ./scenarios \
  --base-url http://localhost:8080 \
  --token-provider-config ./token-provider.json
```

The provider receives:

```json
{
  "userType": "readwrite:TD00"
}
```

## Deployed provider mode (OAuth2.0)

Set environment variables:

```bash
export AEX_CLIENT_ID=your-client-id
export AEX_CLIENT_SECRET=your-client-secret
```

Use a deployed provider configuration:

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

## Auth-config mode

Create an auth config with the exact user type as its key:

```json
{
  "readwrite:TD00": "literal-token"
}
```

Run with only the auth configuration:

```bash
api-test-runner \
  --scenarios ./scenarios \
  --base-url http://localhost:8080 \
  --auth-config ./auth.json
```

Providing both configuration flags, or neither flag, fails with exit code 2.
Dry runs do not require either runtime configuration.
