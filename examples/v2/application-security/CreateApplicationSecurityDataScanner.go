// Create an API data scanner returns "Created" response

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
	body := datadogV2.ApplicationSecurityDataScannerCreateRequest{
		Data: datadogV2.ApplicationSecurityDataScannerCreateData{
			Type: datadogV2.APPLICATIONSECURITYDATASCANNERTYPE_APPLICATION_SECURITY_DATA_SCANNER,
			Attributes: datadogV2.ApplicationSecurityDataScannerCreateAttributes{
				Name:        "My token scanner",
				Description: datadog.PtrString("Finds API tokens in request and response parameters."),
				Key: &datadogV2.ApplicationSecurityDataScannerCondition{
					Operator: datadogV2.APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX,
					Parameters: datadogV2.ApplicationSecurityDataScannerConditionParameters{
						Regex: datadog.PtrString("(?i)token"),
						List: []string{
							"api_token",
						},
						Options: &datadogV2.ApplicationSecurityDataScannerConditionOptions{
							CaseSensitive: datadog.PtrBool(false),
							MinLength:     datadog.PtrInt64(8),
						},
					},
				},
				Value: &datadogV2.ApplicationSecurityDataScannerCondition{
					Operator: datadogV2.APPLICATIONSECURITYDATASCANNERCONDITIONOPERATOR_MATCH_REGEX,
					Parameters: datadogV2.ApplicationSecurityDataScannerConditionParameters{
						Regex: datadog.PtrString("(?i)token"),
						List: []string{
							"api_token",
						},
						Options: &datadogV2.ApplicationSecurityDataScannerConditionOptions{
							CaseSensitive: datadog.PtrBool(false),
							MinLength:     datadog.PtrInt64(8),
						},
					},
				},
				Tags: datadogV2.ApplicationSecurityDataScannerTags{
					Category: "credentials",
					Type:     "token",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateApplicationSecurityDataScanner", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewApplicationSecurityApi(apiClient)
	resp, r, err := api.CreateApplicationSecurityDataScanner(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ApplicationSecurityApi.CreateApplicationSecurityDataScanner`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ApplicationSecurityApi.CreateApplicationSecurityDataScanner`:\n%s\n", responseContent)
}
