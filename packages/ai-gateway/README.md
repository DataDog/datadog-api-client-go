# AI Gateway

`github.com/DataDog/datadog-api-client-go/packages/ai-gateway`

## Description

AI Gateway providers, routing, access, budgets, rate limits and data capture.

AI Gateway routes your applications' LLM requests to the model providers you connect, and
applies your organization's routing, access, spending, rate limit, and data capture rules.

These endpoints allow you to configure:

- Providers: the model providers your organization connects, and the models and pricing each offers.
- Routing rules: the named routes your applications call, and the models that serve each one.
- Access: inbound routing policies and model groups that decide who can use which models.
- Budgets and rate limits: spending caps and request limits, and their current usage.
- Data capture and governance: what request data is recorded, and organization-wide controls.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/ai-gateway
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/ai-gateway/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.BulkCreateAiGatewayModels", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewAIGatewayApi(apiClient)

    resp, r, err := api.BulkCreateAiGatewayModels(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `AIGatewayApi.BulkCreateAiGatewayModels`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `AIGatewayApi.BulkCreateAiGatewayModels`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
