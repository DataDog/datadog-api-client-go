# Agent Observability

`github.com/DataDog/datadog-api-client-go/packages/ai-observability`

## Description

LLM and agent observability and Model Lab experiment tracking.

Manage Agent Observability spans, data, projects, datasets, dataset records, experiments, prompts, and annotations.

Manage Model Lab projects, runs, artifacts, and facets for ML experiment tracking.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/ai-observability
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/ai-observability/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.AggregateLLMObsExperimentation", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewAgentObservabilityApi(apiClient)

    resp, r, err := api.AggregateLLMObsExperimentation(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `AgentObservabilityApi.AggregateLLMObsExperimentation`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `AgentObservabilityApi.AggregateLLMObsExperimentation`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
