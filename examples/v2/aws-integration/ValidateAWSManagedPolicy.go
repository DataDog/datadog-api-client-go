// Validate AWS managed policy returns "AWS managed policy validation result" response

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
	body := datadogV2.AWSManagedPolicyValidationRequest{
		Data: datadogV2.AWSManagedPolicyValidationRequestData{
			Attributes: datadogV2.AWSManagedPolicyValidationRequestAttributes{
				AccountId:         "123456789012",
				ManagedPolicyName: "SecurityAudit",
			},
			Type: datadogV2.AWSMANAGEDPOLICYVALIDATIONTYPE_MANAGED_POLICY_VALIDATION,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ValidateAWSManagedPolicy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewAWSIntegrationApi(apiClient)
	resp, r, err := api.ValidateAWSManagedPolicy(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AWSIntegrationApi.ValidateAWSManagedPolicy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `AWSIntegrationApi.ValidateAWSManagedPolicy`:\n%s\n", responseContent)
}
