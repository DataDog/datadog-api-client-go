// Validate entity context sync credentials returns "OK" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
)

func main() {
	body := datadogV2.SecurityMonitoringIntegrationCredentialsValidateRequest{
		Data: datadogV2.SecurityMonitoringIntegrationCredentialsValidateData{
			Type: datadogV2.SECURITYMONITORINGINTEGRATIONCONFIGRESOURCETYPE_INTEGRATION_CONFIG,
			Attributes: datadogV2.SecurityMonitoringIntegrationCredentialsValidateAttributes{
				SecurityMonitoringGoogleWorkspaceIntegrationCredentialsValidateAttributes: &datadogV2.SecurityMonitoringGoogleWorkspaceIntegrationCredentialsValidateAttributes{
					IntegrationType: datadogV2.SECURITYMONITORINGINTEGRATIONTYPEGOOGLEWORKSPACE_GOOGLE_WORKSPACE,
					Domain:          "siem-test.com",
					Secrets: datadogV2.SecurityMonitoringIntegrationConfigGoogleWorkspaceSecrets{
						ServiceAccountJson: datadogV2.SecurityMonitoringIntegrationConfigGoogleWorkspaceServiceAccount{
							Type:      "service_account",
							ProjectId: "my-project",
							PrivateKey: `-----BEGIN PRIVATE KEY-----
...
-----END PRIVATE KEY-----`,
							ClientEmail: "svc@my-project.iam.gserviceaccount.com",
						},
						AdminEmail: datadog.PtrString("admin@example.com"),
					},
				}},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ValidateSecurityMonitoringIntegrationCredentials", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	r, err := api.ValidateSecurityMonitoringIntegrationCredentials(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.ValidateSecurityMonitoringIntegrationCredentials`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
