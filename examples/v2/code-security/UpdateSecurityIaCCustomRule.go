// Update an IaC custom rule returns "OK" response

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
	body := datadogV2.SecurityIaCCustomRuleUpdateRequest{
		Data: datadogV2.SecurityIaCCustomRuleUpdateData{
			Attributes: datadogV2.SecurityIaCCustomRuleUpdateAttributes{
				Category:    datadogV2.SECURITYIACCUSTOMRULECATEGORY_ENCRYPTION.Ptr(),
				CweId:       datadog.PtrString("CWE-311"),
				Description: datadog.PtrString("S3 buckets must encrypt data at rest."),
				IsPublished: datadog.PtrBool(true),
				Name:        datadog.PtrString("S3 bucket without encryption"),
				Platform:    datadogV2.SECURITYIACCUSTOMRULEPLATFORM_TERRAFORM.Ptr(),
				Provider:    datadog.PtrString("aws"),
				RegoQuery: datadog.PtrString(`package datadog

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
}`),
				SampleFile: datadog.PtrString(`resource "aws_s3_bucket" "my_bucket" {
  bucket = "my-bucket"
}`),
				Severity: datadogV2.SECURITYIACCUSTOMRULESEVERITY_HIGH.Ptr(),
			},
			Id:   "custom-terraform-aws-s3-bucket-without-encryption",
			Type: datadogV2.SECURITYIACCUSTOMRULETYPE_IAC_CUSTOM_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityIaCCustomRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCodeSecurityApi(apiClient)
	resp, r, err := api.UpdateSecurityIaCCustomRule(ctx, "rule_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CodeSecurityApi.UpdateSecurityIaCCustomRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CodeSecurityApi.UpdateSecurityIaCCustomRule`:\n%s\n", responseContent)
}
