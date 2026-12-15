# Device Monitoring

`github.com/DataDog/datadog-api-client-go/packages/device-monitoring`

## Description

End-user devices reported by the Datadog Agent, with their health, hardware and connectivity attributes.

Inspect devices reported by the Datadog Agent on end-user laptops, desktops,
and mobile devices, including their health, hardware, and connectivity attributes.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/device-monitoring
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/device-monitoring/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.GetEUDMDevice", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewEndUserDeviceMonitoringApi(apiClient)

    resp, r, err := api.GetEUDMDevice(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `EndUserDeviceMonitoringApi.GetEUDMDevice`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `EndUserDeviceMonitoringApi.GetEUDMDevice`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
