// Create an Azure execution policy with scope and account target returns "Created" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	body := datadogV2.ExecutionPolicyCreateRequest{
		Data: datadogV2.ExecutionPolicyCreateRequestData{
			Type: datadogV2.EXECUTIONPOLICYTYPE_EXECUTION_POLICY,
			Attributes: datadogV2.ExecutionPolicyWriteAttributes{
				Name:   "Cassette Azure Execution Policy exampleexecutionpolicy",
				Effect: datadogV2.EXECUTIONPOLICYEFFECT_DENY,
				ActionPattern: datadogV2.ExecutionPolicyActionPattern{
					Integration: datadogV2.EXECUTIONPOLICYINTEGRATION_INTEGRATION_AZURE,
					ActionFqns: []string{
						"com.datadoghq.azure.*",
					},
				},
				Scope: &datadogV2.ExecutionPolicyScope{
					Azure: &datadogV2.ExecutionPolicyAzureScope{
						Rules: []datadogV2.ExecutionPolicyAzureScopeRule{
							{
								TargetSubscriptions: []string{
									"11111111-1111-1111-1111-111111111111",
								},
							},
						},
					},
				},
				Targets: []datadogV2.ExecutionPolicyTarget{
					{
						Name: *datadog.NewNullableString(datadog.PtrString("Test Azure account")),
						AgentTags: []string{
							"azure_client_id:33333333-3333-3333-3333-333333333333",
							"azure_tenant_id:22222222-2222-2222-2222-222222222222",
						},
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateExecutionPolicy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewExecutionPolicyApi(apiClient)
	resp, r, err := api.CreateExecutionPolicy(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ExecutionPolicyApi.CreateExecutionPolicy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ExecutionPolicyApi.CreateExecutionPolicy`:\n%s\n", responseContent)
}
