// Create a Custom OIDC intake mapping with workload capabilities

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "oidc_cloud_auth_provider" in the system
	OidcCloudAuthProviderDataID := uuid.MustParse(os.Getenv("OIDC_CLOUD_AUTH_PROVIDER_DATA_ID"))

	body := datadogV2.OIDCCloudAuthIntakeMappingCreateRequest{
		Data: datadogV2.OIDCCloudAuthIntakeMappingCreateData{
			Type: datadogV2.OIDCCLOUDAUTHINTAKEMAPPINGTYPE_CUSTOM_OIDC_INTAKE_MAPPING,
			Attributes: datadogV2.OIDCCloudAuthIntakeMappingCreateAttributes{
				ProviderId: OidcCloudAuthProviderDataID,
				ClaimMatchers: []datadogV2.OIDCCloudAuthClaimMatcherCreate{
					{
						Claim: "sub",
						Mode:  datadogV2.OIDCCLOUDAUTHCLAIMMATCHMODE_EXACT.Ptr(),
						Values: []string{
							"system:serviceaccount:agents:example-par-agent",
						},
					},
				},
				Capabilities: []string{
					"par_enrollment",
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateOIDCCloudAuthIntakeMapping", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewCloudAuthenticationApi(apiClient)
	resp, r, err := api.CreateOIDCCloudAuthIntakeMapping(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `CloudAuthenticationApi.CreateOIDCCloudAuthIntakeMapping`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `CloudAuthenticationApi.CreateOIDCCloudAuthIntakeMapping`:\n%s\n", responseContent)
}
