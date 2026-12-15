# Cloud Security

`github.com/DataDog/datadog-api-client-go/packages/cloud-security`

## Description

Misconfigurations, compliance frameworks, agentless scanning, CSM agents, coverage analysis, ownership and settings.

Datadog Agentless Scanning provides visibility into risks and vulnerabilities
within your hosts, running containers, and serverless functions—all without
requiring teams to install Agents on every host or where Agents cannot be installed.
Agentless offers also Sensitive Data Scanning capabilities on your storage.
Go to https://www.datadoghq.com/blog/agentless-scanning/ to learn more.

Datadog Cloud Security Misconfigurations provides aggregated views of
compliance rules and findings across your cloud resources, helping you assess
posture against industry frameworks (such as HIPAA, SOC 2, ISO 27001) and custom
frameworks. Learn more at https://docs.datadoghq.com/security/cloud_security_management/misconfigurations/#maintain-compliance-with-industry-frameworks-and-benchmarks.

Datadog Cloud Security Management (CSM) delivers real-time threat detection
and continuous configuration audits across your entire cloud infrastructure,
all in a unified view for seamless collaboration and faster remediation.
Go to https://docs.datadoghq.com/security/cloud_security_management to learn more

Datadog Cloud Security Management (CSM) delivers real-time threat detection
and continuous configuration audits across your entire cloud infrastructure,
all in a unified view for seamless collaboration and faster remediation.
Go to https://docs.datadoghq.com/security/cloud_security_management to learn more.

Datadog Cloud Security Management (CSM) Ownership infers the most likely owner
for a cloud resource by combining ownership signals from across the platform,
and lets you review the inference, inspect its evidence, and submit feedback to
persist, override, or correct the inferred owner.
For more information, see [Cloud Security Management](https://docs.datadoghq.com/security/cloud_security_management).

Datadog Cloud Security Management (CSM) Settings APIs allow you to list and filter
your cloud hosts monitored by CSM, covering both agentless and agent-based discovery.
For more information, see [Cloud Security Management](https://docs.datadoghq.com/security/cloud_security_management).

## Requirements

- Go 1.22+

## Installation

```sh
go get github.com/DataDog/datadog-api-client-go/packages/core github.com/DataDog/datadog-api-client-go/packages/cloud-security
```

## Getting Started

```go
package main

import (
    "context"
    "fmt"
    "os"

    "github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
    "github.com/DataDog/datadog-api-client-go/packages/cloud-security/datadogV2"
)

func main() {
    ctx := datadog.NewDefaultContext(context.Background())
    configuration := datadog.NewConfiguration()
    apiClient := datadog.NewAPIClient(configuration)
    api := datadogV2.NewAgentlessScanningApi(apiClient)

    resp, r, err := api.CreateAwsOnDemandTask(ctx, /* parameters */)
    if err != nil {
        fmt.Fprintf(os.Stderr, "Error when calling `AgentlessScanningApi.CreateAwsOnDemandTask`: %v\n", err)
        fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
    }
    fmt.Fprintf(os.Stdout, "Response from `AgentlessScanningApi.CreateAwsOnDemandTask`: %v\n", resp)
}
```

See the README of `github.com/DataDog/datadog-api-client-go/packages/core` for authentication, servers, unstable operations and retries.

## Author

support@datadoghq.com
