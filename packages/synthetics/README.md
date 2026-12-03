# Synthetic Monitoring

`github.com/DataDog/datadog-api-client-go/packages/synthetics`

## Description

Synthetic tests, global variables, private locations, results and DEM journeys.

Manage Digital Experience Monitoring journeys.

Synthetic tests use simulated requests and actions so you can monitor the availability and performance of systems and applications. Datadog supports the following types of synthetic tests:
- [API tests](https://docs.datadoghq.com/synthetics/api_tests/)
- [Browser tests](https://docs.datadoghq.com/synthetics/browser_tests)
- [Network Path tests](https://docs.datadoghq.com/synthetics/network_path_tests/)
- [Mobile Application tests](https://docs.datadoghq.com/synthetics/mobile_app_testing)
You can use the Datadog API to create, manage, and organize tests and test suites programmatically.
For more information, see the [Synthetic Monitoring documentation](https://docs.datadoghq.com/synthetics/).

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/synthetics
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/synthetics/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewDEMApi(apiClient)

    resp, r, err := api.BatchGetJourneysByTestSuiteIDs(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `DEMApi.BatchGetJourneysByTestSuiteIDs`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `DEMApi.BatchGetJourneysByTestSuiteIDs`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
