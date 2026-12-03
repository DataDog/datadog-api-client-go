// Publish or unpublish an IaC custom rule returns "OK" response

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
	body := datadogV2.SecurityIaCCustomRulePublishRequest{
		Data: datadogV2.SecurityIaCCustomRulePublishData{
			Attributes: datadogV2.SecurityIaCCustomRulePublishAttributes{
				IsPublished: true,
			},
			Id:   "custom-terraform-aws-s3-bucket-without-encryption",
			Type: datadogV2.SECURITYIACCUSTOMRULETYPE_IAC_CUSTOM_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.PublishSecurityIaCCustomRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCodeSecurityApi(apiClient)
	resp, r, err := api.PublishSecurityIaCCustomRule(ctx, "rule_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CodeSecurityApi.PublishSecurityIaCCustomRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CodeSecurityApi.PublishSecurityIaCCustomRule`:\n%s\n", responseContent)
}
