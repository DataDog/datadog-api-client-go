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

provider, err := credhelperauth.New(
	credhelperauth.WithHelper("example"),
	credhelperauth.WithSite("datadoghq.com"),
	credhelperauth.WithOrgUUID("3f1c7e2a-5b8d-4e6f-9a01-2b3c4d5e6f70"),
)
if err != nil {
	return err
}

config := datadog.NewConfiguration()
config.DelegatedTokenConfig = provider.DelegatedTokenConfig()

ctx := context.WithValue(context.Background(), datadog.ContextServerVariables, map[string]string{"site": provider.Site()})
ctx = context.WithValue(ctx, datadog.ContextDelegatedToken, &datadog.DelegatedTokenCredentials{})
client := datadog.NewAPIClient(config)
```

## Choosing the helper, site and org

There is no shared config file: the caller says which helper, site and org to
use, typically from its own config.

| Option | Environment | Meaning |
|---|---|---|
| `WithHelper(name)` | `DD_CREDENTIAL_HELPER` | Runs `datadog-credential-<name>` from `PATH`. |
| `WithSite(site)` | `DD_SITE` | The site the token is for, such as `datadoghq.eu` or a custom domain. |
| `WithOrgUUID(uuid)` | `DD_ORG_UUID` | The org UUID. |
| `WithOrg(org)` | `DD_ORG` | An org identifier the helper resolves, such as a numeric org ID. `DD_ORG` is read only when `DD_ORG_UUID` is unset. |

A helper, a site and an org (UUID or identifier) are required. When no option is
passed, `New` reads the environment; when any option is passed, it reads none of
it, so code and environment values never mix. With no option and no
`DD_CREDENTIAL_HELPER`, `New` returns `ErrNotConfigured`, so callers can try
another credential source. A configured helper that fails is always an error.

With only an org identifier, the first credential's `orgUUID` is pinned and
sent on every later request, so the org can't change under the client.

## Behavior

- The helper runs with a `CredentialRequest` on stdin and must print a
  `Credential` for the requested site and org; anything else is rejected
  without being used.
- The client refreshes the token before it expires, sharing one refresh across
  concurrent requests. A credential without `expirationTimestamp` is fetched
  again for every request.
- The provider refuses to run the helper unless the client is configured to send
  the token over https to the site or a subdomain of it. Only pass a site you
  would already trust with Datadog credentials.
- Errors include the helper's stderr (up to 1 KiB) and never its stdout.
- `Erase` asks the helper to drop anything it cached for the request.
