// Create an IaC custom rule returns "Created" response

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
	body := datadogV2.SecurityIaCCustomRuleCreateRequest{
		Data: datadogV2.SecurityIaCCustomRuleCreateData{
			Attributes: datadogV2.SecurityIaCCustomRuleCreateAttributes{
				Category:    datadogV2.SECURITYIACCUSTOMRULECATEGORY_ENCRYPTION,
				CweId:       datadog.PtrString("CWE-311"),
				Description: datadog.PtrString("S3 buckets must encrypt data at rest."),
				Name:        "S3 bucket without encryption",
				Platform:    datadogV2.SECURITYIACCUSTOMRULEPLATFORM_TERRAFORM,
				Provider:    datadog.PtrString("aws"),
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
				Severity: datadogV2.SECURITYIACCUSTOMRULESEVERITY_HIGH,
			},
			Id:   datadog.PtrString("custom-terraform-aws-s3-bucket-without-encryption"),
			Type: datadogV2.SECURITYIACCUSTOMRULETYPE_IAC_CUSTOM_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateSecurityIaCCustomRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCodeSecurityApi(apiClient)
	resp, r, err := api.CreateSecurityIaCCustomRule(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CodeSecurityApi.CreateSecurityIaCCustomRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CodeSecurityApi.CreateSecurityIaCCustomRule`:\n%s\n", responseContent)
}
