# Network Monitoring

`github.com/DataDog/datadog-api-client-go/packages/network-monitoring`

## Description

Network connection and DNS aggregations, and network devices, interfaces and their tags.

The Cloud Network Monitoring API allows you to fetch aggregated connections and DNS traffic with their attributes. See the [Cloud Network Monitoring page](https://docs.datadoghq.com/network_monitoring/cloud_network_monitoring/) and [DNS Monitoring page](https://docs.datadoghq.com/network_monitoring/dns/) for more information.

The Network Device Monitoring API allows you to fetch devices and interfaces and their attributes. See the [Network Device Monitoring page](https://docs.datadoghq.com/network_monitoring/) for more information.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/network-monitoring
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/network-monitoring/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewCloudNetworkMonitoringApi(apiClient)

    resp, r, err := api.GetAggregatedConnections(ctx)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `CloudNetworkMonitoringApi.GetAggregatedConnections`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `CloudNetworkMonitoringApi.GetAggregatedConnections`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
