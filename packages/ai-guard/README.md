# AI Guard

`github.com/DataDog/datadog-api-client-go/packages/ai-guard`

## Description

Evaluation of LLM interactions for prompt injection, jailbreaks and other threats.

Evaluate LLM interactions for security threats such as prompt injection and jailbreak attempts.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/ai-guard
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/ai-guard/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.EvaluateAIGuardRequest", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewAIGuardApi(apiClient)

    resp, r, err := api.EvaluateAIGuardRequest(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `AIGuardApi.EvaluateAIGuardRequest`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `AIGuardApi.EvaluateAIGuardRequest`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
