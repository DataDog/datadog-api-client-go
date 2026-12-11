# Teams

`github.com/DataDog/datadog-api-client-go/packages/teams`

## Description

Teams, memberships, links and ownership.

View and manage teams within Datadog. See the [Teams page](https://docs.datadoghq.com/account_management/teams/) for more information.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/teams
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/teams/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.AddMemberTeam", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewTeamsApi(apiClient)

    r, err := api.AddMemberTeam(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `TeamsApi.AddMemberTeam`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
