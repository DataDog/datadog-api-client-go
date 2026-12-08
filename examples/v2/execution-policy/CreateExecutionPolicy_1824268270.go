// Create an AWS execution policy with scope and account target returns "Created" response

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
				Name:   "Cassette AWS Execution Policy exampleexecutionpolicy",
				Effect: datadogV2.EXECUTIONPOLICYEFFECT_DENY,
				ActionPattern: datadogV2.ExecutionPolicyActionPattern{
					Integration: datadogV2.EXECUTIONPOLICYINTEGRATION_INTEGRATION_AWS,
					ActionFqns: []string{
						"com.datadoghq.aws.s3.listS3Buckets",
					},
				},
				Scope: &datadogV2.ExecutionPolicyScope{
					Aws: &datadogV2.ExecutionPolicyAWSScope{
						Rules: []datadogV2.ExecutionPolicyAWSScopeRule{
							{
								TargetRegions: []string{
									"us-east-1",
								},
							},
						},
					},
				},
				Targets: []datadogV2.ExecutionPolicyTarget{
					{
						Name: *datadog.NewNullableString(datadog.PtrString("Test AWS account")),
						AgentTags: []string{
							"aws_integration_id:34d69378-e778-4bfc-a513-4c8b49ca2676",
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
