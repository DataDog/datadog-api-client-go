# Error Tracking

`github.com/DataDog/datadog-api-client-go/packages/error-tracking`

## Description

Error Tracking issues.

View and manage issues within Error Tracking. See the [Error Tracking page](https://docs.datadoghq.com/error_tracking/) for more information.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/error-tracking
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/error-tracking/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.AddErrorTrackingIssueTeamOwner", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewErrorTrackingApi(apiClient)

    resp, r, err := api.AddErrorTrackingIssueTeamOwner(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `ErrorTrackingApi.AddErrorTrackingIssueTeamOwner`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `ErrorTrackingApi.AddErrorTrackingIssueTeamOwner`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
