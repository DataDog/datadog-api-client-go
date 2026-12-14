// Update an On-Call configuration policy returns "OK" response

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
	body := datadogV2.ConfigurationPolicyUpdateRequest{
		Data: datadogV2.ConfigurationPolicyUpdateRequestData{
			Attributes: datadogV2.ConfigurationPolicyRequestAttributes{
				Enabled:    true,
				Enforced:   true,
				PolicyType: datadogV2.CONFIGURATIONPOLICYPOLICYTYPE_NOTIFICATION_PROFILE,
				Scope: datadogV2.ConfigurationPolicyScope{
					Channel:         datadogV2.CONFIGURATIONPOLICYCHANNEL_PUSH,
					MaxDelayMinutes: 5,
					Urgency:         datadogV2.CONFIGURATIONPOLICYURGENCY_HIGH,
				},
			},
			Id: datadog.PtrString("3f2c9c3e-5f5b-4c8f-9a5e-2f0e7b0d1a11"),
			Relationships: &datadogV2.ConfigurationPolicyRequestRelationships{
				Teams: &datadogV2.DataRelationshipsTeams{
					Data: []datadogV2.DataRelationshipsTeamsDataItems{
						{
							Id:   "00000000-da3a-0000-0000-000000000000",
							Type: datadogV2.DATARELATIONSHIPSTEAMSDATAITEMSTYPE_TEAMS,
						},
					},
				},
			},
			Type: datadogV2.CONFIGURATIONPOLICYTYPE_CONFIGURATION_POLICIES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateOnCallConfigurationPolicy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOnCallApi(apiClient)
	resp, r, err := api.UpdateOnCallConfigurationPolicy(ctx, "3f2c9c3e-5f5b-4c8f-9a5e-2f0e7b0d1a11", body, *datadogV2.NewUpdateOnCallConfigurationPolicyOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallApi.UpdateOnCallConfigurationPolicy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OnCallApi.UpdateOnCallConfigurationPolicy`:\n%s\n", responseContent)
}
