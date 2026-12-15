# Bits AI

`github.com/DataDog/datadog-api-client-go/packages/bits-ai`

## Description

Bits AI SRE investigations, and Bits Security Analyst investigations of Cloud SIEM signals.

Use the Bits AI endpoints to retrieve AI-powered investigations.

Use the Bits Security Analyst endpoints to start investigations of your Cloud SIEM signals, find their
investigations, read an investigation's verdict and findings, and count investigations.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/bits-ai
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/bits-ai/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewBitsAIApi(apiClient)

    resp, r, err := api.GetInvestigation(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `BitsAIApi.GetInvestigation`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `BitsAIApi.GetInvestigation`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
