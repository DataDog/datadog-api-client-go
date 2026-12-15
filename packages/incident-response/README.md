# Incident Response

`github.com/DataDog/datadog-api-client-go/packages/incident-response`

## Description

Incidents and their configuration, On-Call schedules, escalation policies, routing rules and paging.

Manage incident response, as well as associated attachments, metadata, and todos. See the [Incident Management page](https://docs.datadoghq.com/service_management/incident_management/) for more information.

Configure your [Datadog On-Call](https://docs.datadoghq.com/service_management/on-call/)
directly through the Datadog API.

Trigger and manage [Datadog On-Call](https://docs.datadoghq.com/service_management/on-call/)
pages directly through the Datadog API.

**Note**: On-Call Paging endpoints use a dedicated On-Call host for each Datadog site, not your organization's custom subdomain or the `api.` domain. Send all On-Call Paging requests, including requests to create a page, to the On-Call host for your site, such as `navy.oncall.datadoghq.com` for US1. The endpoint URLs on this page show the host for the site you select.

The host only determines which Datadog site receives the request. Your access token determines which organization the request applies to.

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/incident-response
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/incident-response/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    configuration.SetUnstableOperationEnabled("v2.CreateGlobalIncidentHandle", true)
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewIncidentsApi(apiClient)

    resp, r, err := api.CreateGlobalIncidentHandle(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `IncidentsApi.CreateGlobalIncidentHandle`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `IncidentsApi.CreateGlobalIncidentHandle`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
