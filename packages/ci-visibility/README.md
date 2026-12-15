# CI Visibility

`github.com/DataDog/datadog-api-client-go/packages/ci-visibility`

## Description

CI pipelines, pipeline events, GitHub accounts and CI job logs.

Manage CI Visibility opt-in status for your GitHub accounts and repositories. See the
[CI Visibility GitHub Actions setup page](https://docs.datadoghq.com/continuous_integration/pipelines/github/)
for more information.

Send CI job logs over HTTP for CI Visibility.

Search or aggregate your CI Visibility pipeline events and send them to your Datadog site over HTTP. See the [CI Pipeline Visibility in Datadog page](https://docs.datadoghq.com/continuous_integration/pipelines/) for more information.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/ci-visibility
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/ci-visibility/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewCIVisibilityGitHubAccountsApi(apiClient)

    resp, r, err := api.ListCIAppGitHubAccounts(ctx)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `CIVisibilityGitHubAccountsApi.ListCIAppGitHubAccounts`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `CIVisibilityGitHubAccountsApi.ListCIAppGitHubAccounts`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
