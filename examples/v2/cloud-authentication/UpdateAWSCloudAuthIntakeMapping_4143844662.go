// Update AWS intake mapping ARN pattern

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
	// there is a valid "aws_cloud_auth_intake_mapping_with_par" in the system
	AwsCloudAuthIntakeMappingWithParDataID := os.Getenv("AWS_CLOUD_AUTH_INTAKE_MAPPING_WITH_PAR_DATA_ID")

	// there is an integrated AWS test account for WIF

	body := datadogV2.AWSCloudAuthIntakeMappingUpdateRequest{
		Data: datadogV2.AWSCloudAuthIntakeMappingUpdateData{
			Type: datadogV2.AWSCLOUDAUTHINTAKEMAPPINGTYPE_AWS_CLOUD_AUTH_INTAKE_MAPPING,
			Attributes: datadogV2.AWSCloudAuthIntakeMappingUpdateAttributes{
				ArnPattern: datadog.PtrString("arn:aws:sts::123456789012:assumed-role/DatadogAgent-updated-de20b7e944abfac3/*"),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateAWSCloudAuthIntakeMapping", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudAuthenticationApi(apiClient)
	resp, r, err := api.UpdateAWSCloudAuthIntakeMapping(ctx, AwsCloudAuthIntakeMappingWithParDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAuthenticationApi.UpdateAWSCloudAuthIntakeMapping`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudAuthenticationApi.UpdateAWSCloudAuthIntakeMapping`:\n%s\n", responseContent)
}
