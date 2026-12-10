# Datadog API client custom OIDC authentication

This opt-in package adds custom OIDC Workload Identity Federation authentication
to `datadog-api-client-go`. It obtains a workload identity token from the
customer's platform and exchanges it for a short-lived Datadog delegated token.
It has no dependencies beyond the core client, and applications importing only
`api/datadog` do not link this package.

## Token sources

Pass exactly one source to `oidcauth.New`. Each source obtains a fresh token on
every exchange.

| Option | Where it runs | Token |
| --- | --- | --- |
| `WithTokenFile(path)` | Anywhere the platform writes a token file, such as a Kubernetes projected service account token | Read from the file |
| `WithTokenEnv(name)` | CI systems that inject a token, such as GitLab `id_tokens` | Read from the environment variable |
| `WithGCPMetadata(serviceAccount)` | Compute Engine, GKE, Cloud Run and other GCP runtimes | Google ID token from the metadata server |
| `WithGCPImpersonation(serviceAccount, accessToken)` | Anywhere with Google credentials | Google ID token from IAM Credentials `generateIdToken`; the caller needs `roles/iam.serviceAccountOpenIdTokenCreator` on the service account |

For `WithGCPMetadata`, an empty `serviceAccount` selects the runtime's default
service account, and `GCE_METADATA_HOST` overrides the metadata server host. For
`WithGCPImpersonation`, `accessToken` returns an OAuth 2.0 access token, for
example from an `oauth2.TokenSource` built by `golang.org/x/oauth2/google`.

The token must already be addressed to Datadog: its `aud` claim must be exactly
`datadog/<org-uuid>`, as a string or a single-element array. GCP sources request
that audience. The provider decodes the token before contacting Datadog and
refuses it, without sending it, if:

- `aud` is missing, names another service or organization, or has more than one value;
- `dd_org_uuid` is present and names another organization;
- `exp` is missing or in the past.

The provider does not verify the signature; Datadog verifies it during the
exchange. Errors from identity providers report the HTTP status and the
provider's error code, such as `PERMISSION_DENIED`, never response bodies.

```go
import (
	"context"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	oidcauth "github.com/DataDog/datadog-api-client-go/v2/auth/oidc"
)

// Read the token file on every exchange so kubelet rotation is picked up.
provider, err := oidcauth.New(oidcauth.WithTokenFile("/var/run/secrets/datadog/token"))
if err != nil {
	return err
}
configuration := datadog.NewConfiguration()
configuration.DelegatedTokenConfig = &datadog.DelegatedTokenConfig{
	OrgUUID:      orgUUID,
	Provider:     oidcauth.ProviderName,
	ProviderAuth: provider,
}
// The client caches and renews the delegated token through ContextDelegatedToken.
ctx := context.WithValue(context.Background(), datadog.ContextDelegatedToken, &datadog.DelegatedTokenCredentials{})
```

An environment variable cannot change without restarting the process, so prefer
`WithTokenFile` where the platform rotates tokens. `oidcauth.WithHTTPClient`
sets the client used to obtain tokens and for the exchange, for custom proxy,
TLS, or timeout settings. Neither ever follows redirects, so tokens and proofs
cannot be forwarded to another URL. By default, token acquisition honors
environment proxy settings for external identity providers while bypassing
`HTTP_PROXY` for local cloud metadata endpoints (`metadata.google.internal` and
`169.254.169.254`); pass `WithHTTPClient` to override that behavior.

`Provider.ProofContext` returns the `oidc-<token>` proof after the same checks,
without contacting Datadog; `Provider.Proof` is the same with a background
context. Callers that exchange the proof at another endpoint, such as
`/api/v2/intake-key`, can reuse the token sources and audience checks.

Token acquisition, file reading and audience checks live in `auth/oidc/token`
(package `oidctoken`: `New`, `WithHTTPClient`, `WithTokenFile`, `WithTokenEnv`,
`WithGCPMetadata`, `WithGCPImpersonation`, `ReadFile`, `Normalize`,
`CheckDatadogScoped`), which imports only the standard library. Callers that
run their own exchange, such as the Datadog Agent, can use `oidctoken.New`
directly without linking `api/datadog`.

## Datadog setup

The organization needs a custom OIDC provider and an identity mapping:

- the provider's issuer URL must exactly match the token's `iss`, and Datadog
  must be able to reach its discovery document and keys (for GCP,
  `https://accounts.google.com`);
- the provider must set `org_uuid_source` to `aud` and list `datadog/<org-uuid>`
  in its audiences;
- the identity mapping selects which Datadog user or service account the
  workload acts as, and must match a narrow claim such as an exact `sub`.

For a Kubernetes projected token, mount the volume directory rather than a
single file with `subPath`; files mounted with `subPath` are not updated when
the token rotates.
