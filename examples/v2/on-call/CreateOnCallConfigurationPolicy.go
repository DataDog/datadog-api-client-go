// Create an On-Call configuration policy returns "Created" response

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
	body := datadogV2.ConfigurationPolicyCreateRequest{
		Data: datadogV2.ConfigurationPolicyCreateRequestData{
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
	configuration.SetUnstableOperationEnabled("v2.CreateOnCallConfigurationPolicy", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOnCallApi(apiClient)
	resp, r, err := api.CreateOnCallConfigurationPolicy(ctx, body, *datadogV2.NewCreateOnCallConfigurationPolicyOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallApi.CreateOnCallConfigurationPolicy`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OnCallApi.CreateOnCallConfigurationPolicy`:\n%s\n", responseContent)
}
