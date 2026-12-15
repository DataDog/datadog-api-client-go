# Security Findings

`github.com/DataDog/datadog-api-client-go/packages/security-findings`

## Description

Findings, triage, findings automation rules, vulnerabilities and SBOMs.

Search and triage security findings, create cases and tickets for them, and manage automation rules.

List vulnerabilities and vulnerable assets, get SBOMs, and import vulnerabilities from third-party scanners.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/security-findings
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/security-findings/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewSecurityFindingsApi(apiClient)

    resp, r, err := api.AttachCase(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `SecurityFindingsApi.AttachCase`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `SecurityFindingsApi.AttachCase`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
