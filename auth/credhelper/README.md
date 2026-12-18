# Datadog API client credential helper authentication

This opt-in package gets short-lived Datadog API tokens from a credential helper:
a separate program, `datadog-credential-<name>`, that knows how to obtain a token
for a site and org. The client never stores an API key and doesn't need to know
how the helper mints tokens.

```go
import (
	"context"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	credhelperauth "github.com/DataDog/datadog-api-client-go/v2/auth/credhelper"
)

provider, err := credhelperauth.New(credhelperauth.WithOrg("prod"))
if err != nil {
	return err
}
target := provider.Target()

config := datadog.NewConfiguration()
config.DelegatedTokenConfig = provider.DelegatedTokenConfig()

ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": target.Site})
ctx = context.WithValue(ctx, datadog.ContextDelegatedToken, &datadog.DelegatedTokenCredentials{})
client := datadog.NewAPIClient(config)
```

## Config

`New` reads `credentials.json` from `$DD_CREDENTIAL_CONFIG`, `%APPDATA%\datadog`
on Windows, or `$XDG_CONFIG_HOME/datadog` (default `~/.config/datadog`):

```json
{
  "default": "prod",
  "credsStore": "ddtool",
  "sites": {
    "datadoghq.com": {
      "orgs": {
        "1234567": {"aliases": ["prod"], "orgUUID": "3f1c7e2a-5b8d-4e6f-9a01-2b3c4d5e6f70"}
      }
    }
  }
}
```

The org comes from `WithSite`, `WithOrg` (org ID or alias) and `WithOrgUUID`;
when none is passed, from `DD_SITE` with `DD_ORG` or `DD_ORG_UUID`; then from
`default`. The helper is `DD_CREDENTIAL_HELPER`, else the org's `helper`, the
site's `helper`, then `credsStore`. When nothing is configured, `New` returns an
error wrapping `ErrNotConfigured`, so callers can try another credential source.
A configured helper that fails is always an error.

## Behavior

- The helper runs with a `CredentialRequest` on stdin and must print a
  `Credential` for the same site and org; anything else is rejected without
  being used.
- The client refreshes the token before it expires, sharing one refresh across
  concurrent requests. A credential without `expirationTimestamp` is fetched
  again for every request.
- The provider refuses to run the helper unless the client is configured to send
  the token over https to the helper's site.
- Errors include the helper's stderr (up to 1 KiB) and never its stdout.
- `Erase` asks the helper to drop anything it cached for the org.
