# Configuration samples

This folder documents supported runtime configuration files for the API test
runner.

## Files

* `auth.config.example.json` — placeholder values for `--auth-config`.
* `token-provider.local.json` — token-provider config for local providers with
  `tokenProviderAuth.type = "None"`.
* `token-provider.oauth2.json` — token-provider config for deployed providers
  with `tokenProviderAuth.type = "OAuth2.0"`.

## OAuth2 environment variables

When `tokenProviderAuth.type` is `OAuth2.0`, set:

* `AEX_CLIENT_ID`
* `AEX_CLIENT_SECRET`
