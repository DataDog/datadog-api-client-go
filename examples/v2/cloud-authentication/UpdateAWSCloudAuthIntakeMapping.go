// Update an AWS cloud authentication intake mapping returns "OK" response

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
	body := datadogV2.AWSCloudAuthIntakeMappingUpdateRequest{
		Data: datadogV2.AWSCloudAuthIntakeMappingUpdateData{
			Id:   datadog.PtrString("c5c758c6-18c2-4484-ae3f-46b84128404a"),
			Type: datadogV2.AWSCLOUDAUTHINTAKEMAPPINGTYPE_AWS_CLOUD_AUTH_INTAKE_MAPPING,
			Attributes: datadogV2.AWSCloudAuthIntakeMappingUpdateAttributes{
				ArnPattern: datadog.PtrString("arn:aws:sts::123456789012:assumed-role/DatadogAgentRole/*"),
				Capabilities: []string{
					"par_enrollment",
					"remote_config",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateAWSCloudAuthIntakeMapping", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudAuthenticationApi(apiClient)
	resp, r, err := api.UpdateAWSCloudAuthIntakeMapping(ctx, "intake_mapping_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAuthenticationApi.UpdateAWSCloudAuthIntakeMapping`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudAuthenticationApi.UpdateAWSCloudAuthIntakeMapping`:\n%s\n", responseContent)
}
