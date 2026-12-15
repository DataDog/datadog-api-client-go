# Security Detection

`github.com/DataDog/datadog-api-client-go/packages/security-detection`

## Description

Detection rules, signals, suppressions, security filters, notification rules, historical detections, entity risk scores and threat intelligence.

Retrieves security risk scores for entities in your organization.

Create and manage your security rules, signals, filters, and more. See the [Datadog Security page](https://docs.datadoghq.com/security/) for more information.

Ingest and manage threat intelligence data for security enrichment and investigation.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/security-detection
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/security-detection/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.GetEntityRiskContributors", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewEntityRiskScoresApi(apiClient)

    resp, r, err := api.GetEntityRiskContributors(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `EntityRiskScoresApi.GetEntityRiskContributors`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `EntityRiskScoresApi.GetEntityRiskContributors`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
