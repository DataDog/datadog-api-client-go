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
| `WithGCPMetadata(serviceAccount)` | Compute Engine, GKE, Cloud Run and other GCP runtimes | Google ID token with `aud = datadog/<org-uuid>`, from the metadata server |
| `WithGCPImpersonation(serviceAccount, accessToken)` | Anywhere with Google credentials | Google ID token from IAM Credentials `generateIdToken`; the caller needs `roles/iam.serviceAccountOpenIdTokenCreator` on the service account |
| `WithAzureManagedIdentity(app, clientID)` | Azure VMs, Container Instances and other hosts with a managed identity | Microsoft Entra access token for `app`, identifying the managed identity |
| `WithAzureClientSecret(app, tenantID, clientID, secret)` | Anywhere | Microsoft Entra access token for `app`, identifying the client application |
| `WithAzureClientAssertion(app, tenantID, clientID, assertion)` | AKS workload identity, or any platform token trusted by a federated identity credential | Microsoft Entra access token for `app`, identifying the client application |

For `WithGCPImpersonation`, `accessToken` returns an OAuth 2.0 access token, for
example from an `oauth2.TokenSource` built by `golang.org/x/oauth2/google`. For
AKS workload identity, pass `oidcauth.AssertionFromFile(os.Getenv("AZURE_FEDERATED_TOKEN_FILE"))`
as the assertion. `GCE_METADATA_HOST` and `AZURE_AUTHORITY_HOST` override the
metadata server and the Entra authority host.

## How the token names the organization

The token must name exactly one organization, the one in
`DelegatedTokenConfig.OrgUUID`, in one of two ways:

- **Audience:** `aud` is exactly `datadog/<org-uuid>`, as a string or a
  single-element array. The token is then accepted only by Datadog. File,
  environment and GCP sources use this.
- **Claim:** `aud` is a single other value and a signed `dd_org_uuid` claim
  names the organization. Microsoft Entra ID can't issue a `datadog/` audience,
  so Azure sources request a token for the customer's Datadog Entra application
  (`app`, its client ID or App ID URI), and a claims-mapping policy on that
  application adds `dd_org_uuid`. Because the audience is the customer's
  application, the token is also accepted wherever that application is.
  `dd_org_uuid` may omit the hyphens, as some identity providers require.

The provider decodes the token before contacting Datadog and refuses it, without
sending it, if:

- `aud` is missing, has more than one value, or is a `datadog/` audience for
  another organization;
- `aud` is not a Datadog audience and there is no `dd_org_uuid` claim;
- `dd_org_uuid` is present and names another organization;
- `exp` is missing or in the past.

The provider does not verify the signature; Datadog verifies it during the
exchange. Errors from identity providers report the HTTP status and the
provider's error code, such as `PERMISSION_DENIED` or `invalid_client
AADSTS700213`, never response bodies.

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
`HTTP_PROXY` for local cloud metadata endpoints (`metadata.google.internal`,
`metadata.goog`, and `169.254.169.254`); pass `WithHTTPClient` to override that
behavior.

`Provider.ProofContext` returns the `oidc-<token>` proof after the same checks,
without contacting Datadog; `Provider.Proof` is the same with a background
context. Callers that exchange the proof at another endpoint, such as
`/api/v2/intake-key`, can reuse the token sources and organization checks.

Token acquisition, file reading and organization checks live in `auth/oidc/token`
(package `oidctoken`: `New`, `WithHTTPClient`, `WithTokenFile`, `WithTokenEnv`,
`WithGCPMetadata`, `WithGCPImpersonation`, `WithAzureManagedIdentity`,
`WithAzureClientSecret`, `WithAzureClientAssertion`, `AssertionFromFile`,
`ReadFile`, `Normalize`, `CheckDatadogScoped`), which imports only the standard
library. Callers that run their own exchange, such as the Datadog Agent, can use
`oidctoken.New` directly without linking `api/datadog`.

## Datadog setup

The organization needs a custom OIDC provider and an identity mapping:

- the provider's issuer URL must exactly match the token's `iss`, and Datadog
  must be able to reach its discovery document and keys;
- the provider sets `org_uuid_source` to `aud` and lists `datadog/<org-uuid>`
  in its audiences, or, for Microsoft Entra ID, sets `org_uuid_source` to
  `dd_org_uuid` and lists the Datadog application's client ID, which is the
  token's `aud`;
- the identity mapping selects which Datadog user or service account the
  workload acts as, and must match a narrow claim such as an exact `sub`.

For a Kubernetes projected token, mount the volume directory rather than a
single file with `subPath`; files mounted with `subPath` are not updated when
the token rotates.
