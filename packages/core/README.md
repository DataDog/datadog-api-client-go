# github.com/DataDog/datadog-api-client-go/packages/core

This module is the runtime core of the Datadog Go client packages: configuration, authentication, HTTP, retries,
compression, servers, errors, pagination and serialization. Each client package requires it; add it together with the
packages of the APIs you use.

## Requirements

- Go 1.22+

## Usage

```go
import "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
```

The client packages build on the configuration and client of this module:

```go
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
```

Pass `apiClient` to the API constructors of a client package's `datadogV1` or `datadogV2` namespace.

### Authentication

`datadog.NewDefaultContext` reads the API keys from these environment variables:

- `DD_API_KEY` for `apiKeyAuth`
- `DD_APP_KEY` for `appKeyAuth`

To provide your own credentials, set `ContextAPIKeys` on the context:

```go
    ctx := context.WithValue(
        context.Background(),
        datadog.ContextAPIKeys,
        map[string]datadog.APIKey{
            "apiKeyAuth": {
                Key: os.Getenv("DD_CLIENT_API_KEY"),
            },
            "appKeyAuth": {
                Key: os.Getenv("DD_CLIENT_APP_KEY"),
            },
        },
    )
```

The context keys of this module are different values from those of `github.com/DataDog/datadog-api-client-go/v2`. A
context built with that module's `datadog.NewDefaultContext` carries no credentials for calls through the client
packages, so build their context with this module's `datadog.NewDefaultContext`.

### Unstable Endpoints

The client packages include access to Datadog API endpoints while they are in an unstable state and may undergo
breaking changes. An extra configuration step is required to enable these endpoints:

```go
    configuration.SetUnstableOperationEnabled("<APIVersion>.<OperationName>", true)
```

where `<APIVersion>` is `v1` or `v2` and `<OperationName>` is the name of the method used to interact with that
endpoint. `SetUnstableOperationEnabled` records any key, so a mistyped key isn't reported until the call fails with
`Unstable operation '<APIVersion>.<OperationName>' is disabled`.

### Changing Server

When talking to a different server, like the `eu` instance, change the `ContextServerVariables`:

```go
    ctx = context.WithValue(ctx,
        datadog.ContextServerVariables,
        map[string]string{
            "site": "datadoghq.eu",
    })
```

The `DD_SITE` environment variable sets it in `datadog.NewDefaultContext`.

#### Changing Server on operations

Some operations use servers of their own, which their client package supplies. To replace them, set an entry of
`OperationServers`, keyed `"<APIVersion>.<ApiName>.<OperationName>"`:

```go
    configuration.OperationServers["<APIVersion>.<ApiName>.<OperationName>"] = datadog.ServerConfigurations{
        {URL: "https://example.com"},
    }
```

`<ApiName>` is the operation's class in `github.com/DataDog/datadog-api-client-go/v2`, which differs from its client
package's class for operations moved to another package. Setting `OperationServers` to `nil` sends every operation to
`Servers`.

### User-Agent

Each request sends `datadog-api-client-go/<package>/<version>` before `configuration.UserAgent`, which defaults to
`core/<core version> (go <version>; os <os>; arch <arch>)`. Replacing `UserAgent` keeps the package token.

### Disable compressed payloads

If you want to disable GZIP compressed responses, set the `compress` flag
on your configuration object:

```go
    configuration.Compress = false
```

### Enable requests logging

If you want to enable requests logging, set the `debug` flag on your configuration object:

```go
    configuration.Debug = true
```

### Enable retry

If you want to enable retry when getting status code `429` rate-limited or `5xx`, set `EnableRetry` to `true`

```go
    configuration.RetryConfiguration.EnableRetry = true
```

The default max retry is `3`, you can change it with `MaxRetries`

```go
    configuration.RetryConfiguration.MaxRetries = 3
```

Retry delays use `BackOffBase * BackOffMultiplier^retryCount`. For `429`
responses, `X-Ratelimit-Reset` can extend that delay but cannot shorten it.
`RetryJitter` adds a random duration up to the configured value.

`HTTPRetryTimeout` is the window after a call starts during which a retry may
begin; it does not cancel an HTTP request already in progress. Use
`HTTPClient.Timeout` to limit each individual HTTP request.

### Configure proxy

If you want to configure proxy, set env var `HTTP_PROXY`, and `HTTPS_PROXY` or set custom
`HTTPClient` with proxy configured on configuration object:

```go
    proxyUrl, _ := url.Parse("http://127.0.0.1:80")
    configuration.HTTPClient = &http.Client{
        Transport: &http.Transport{Proxy: http.ProxyURL(proxyUrl)}
    }
```

### Encoder/Decoder

By default, this module uses the Go standard library [`encoding/json`](https://pkg.go.dev/encoding/json) to encode and
decode data. As an alternative you can opt in to use [`goccy/go-json`](https://github.com/goccy/go-json) by specifying
the go build tag `goccy_gojson`.

## Generated-code surface

These exported symbols are called by the generated client packages. They keep backward compatibility within a major
version of this module, and `PackageUserAgent` and `Configuration.ServerURLWithDefaults` aren't meant for direct use:

- `Service` and `APIClient`;
- `APIClient.PrepareRequest`, `CallAPI` and `Decode`;
- `Configuration.IsUnstableOperationEnabled`, `Debug`, `DelegatedTokenConfig` and `ServerURLWithDefaults`;
- `PackageUserAgent`, `ReportError`, `ParameterToString`, `ReplacePathParameter`, `SetAuthKeys`,
  `UseDelegatedTokenAuth` and `ReadBody`;
- `FormFile`, `GenericOpenAPIError` and `PaginationResult`;
- `Marshal`, `Unmarshal`, `UnmarshalUseNumber`, `DeleteKeys`, `Strlen` and the `Nullable*` types.

## Author

support@datadoghq.com
