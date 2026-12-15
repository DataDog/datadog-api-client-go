# Delivery Performance

`github.com/DataDog/datadog-api-client-go/packages/delivery-performance`

## Description

Deployment and incident events for DORA metrics, and AI Impact.

Search, send, or delete events for Delivery Performance (formerly DORA Metrics) to measure and improve your software delivery performance. See the [Delivery Performance page](https://docs.datadoghq.com/delivery_performance/) for more information.

**Note**: Delivery Performance is not available in the US1-FED site.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/delivery-performance
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/delivery-performance/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewDeliveryPerformanceApi(apiClient)

    r, err := api.CreateAIImpactUserActivity(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `DeliveryPerformanceApi.CreateAIImpactUserActivity`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
