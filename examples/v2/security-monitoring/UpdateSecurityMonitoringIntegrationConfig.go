// Update an entity context sync configuration returns "OK" response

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
	body := datadogV2.SecurityMonitoringIntegrationConfigUpdateRequest{
		Data: datadogV2.SecurityMonitoringIntegrationConfigUpdateData{
			Type: datadogV2.SECURITYMONITORINGINTEGRATIONCONFIGRESOURCETYPE_INTEGRATION_CONFIG,
			Attributes: datadogV2.SecurityMonitoringIntegrationConfigUpdateAttributes{
				SecurityMonitoringGoogleWorkspaceIntegrationConfigUpdateAttributes: &datadogV2.SecurityMonitoringGoogleWorkspaceIntegrationConfigUpdateAttributes{
					IntegrationType: datadogV2.SECURITYMONITORINGINTEGRATIONTYPEGOOGLEWORKSPACE_GOOGLE_WORKSPACE,
					Domain:          datadog.PtrString("siem-test.com"),
					Enabled:         datadog.PtrBool(true),
					Name:            datadog.PtrString("My GWS Integration (renamed)"),
					Secrets: &datadogV2.SecurityMonitoringIntegrationConfigGoogleWorkspaceSecrets{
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
					Settings: map[string]interface{}{
						"setting1": "value1",
					},
				}},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateSecurityMonitoringIntegrationConfig", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewSecurityMonitoringApi(apiClient)
	resp, r, err := api.UpdateSecurityMonitoringIntegrationConfig(ctx, "integration_config_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurityMonitoringApi.UpdateSecurityMonitoringIntegrationConfig`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `SecurityMonitoringApi.UpdateSecurityMonitoringIntegrationConfig`:\n%s\n", responseContent)
}
