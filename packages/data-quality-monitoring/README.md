# Data Quality Monitoring

`github.com/DataDog/datadog-api-client-go/packages/data-quality-monitoring`

## Description

Data Observability monitor runs.

Manage and run data observability monitors.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/data-quality-monitoring
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/data-quality-monitoring/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.GetDataObservabilityMonitorRunStatus", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewDataObservabilityApi(apiClient)

    resp, r, err := api.GetDataObservabilityMonitorRunStatus(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `DataObservabilityApi.GetDataObservabilityMonitorRunStatus`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `DataObservabilityApi.GetDataObservabilityMonitorRunStatus`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
