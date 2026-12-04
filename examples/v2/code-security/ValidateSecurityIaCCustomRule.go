// Validate an IaC custom rule returns "OK" response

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
	body := datadogV2.SecurityIaCCustomRuleValidationRequest{
		Data: datadogV2.SecurityIaCCustomRuleValidationRequestData{
			Attributes: datadogV2.SecurityIaCCustomRuleValidationRequestAttributes{
				Platform: datadogV2.SECURITYIACCUSTOMRULEPLATFORM_TERRAFORM,
				RegoQuery: `package datadog

DatadogPolicy contains result if {
	some i, doc in input.document
	some type, resources in doc.resource
	some name, resource in resources
	type == "aws_s3_bucket"
	not resource.server_side_encryption_configuration
	result := {
		"documentId": doc.id,
		"resourceType": type,
		"resourceName": name,
		"searchKey": sprintf("resource.%s.%s", [type, name]),
	}
}`,
				SampleFile: datadog.PtrString(`resource "aws_s3_bucket" "my_bucket" {
  bucket = "my-bucket"
}`),
			},
			Type: datadogV2.SECURITYIACCUSTOMRULEVALIDATIONREQUESTTYPE_IAC_CUSTOM_RULE_VALIDATION_REQUEST,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ValidateSecurityIaCCustomRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCodeSecurityApi(apiClient)
	resp, r, err := api.ValidateSecurityIaCCustomRule(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CodeSecurityApi.ValidateSecurityIaCCustomRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CodeSecurityApi.ValidateSecurityIaCCustomRule`:\n%s\n", responseContent)
}
