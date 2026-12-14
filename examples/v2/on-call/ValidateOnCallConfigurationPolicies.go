// Validate a notification rule change returns "OK" response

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
	body := datadogV2.ConfigurationPolicyValidationRequest{
		Data: datadogV2.ConfigurationPolicyValidationRequestData{
			Attributes: datadogV2.ConfigurationPolicyValidationRequestAttributes{
				NotificationRule: &datadogV2.ConfigurationPolicyValidationNotificationRule{
					Category:     datadogV2.ONCALLNOTIFICATIONRULECATEGORY_HIGH_URGENCY,
					ChannelType:  datadogV2.CONFIGURATIONPOLICYVALIDATIONCHANNELTYPE_EMAIL,
					DelayMinutes: 15,
				},
				NotificationRuleId: datadog.PtrString("1562fab3-a8c2-49e2-8f3a-28dcda2405e2"),
				PolicyType:         datadogV2.CONFIGURATIONPOLICYPOLICYTYPE_NOTIFICATION_PROFILE,
			},
			Type: datadogV2.CONFIGURATIONPOLICYVALIDATIONTYPE_CONFIGURATION_POLICY_VALIDATIONS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.ValidateOnCallConfigurationPolicies", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewOnCallApi(apiClient)
	resp, r, err := api.ValidateOnCallConfigurationPolicies(ctx, body, *datadogV2.NewValidateOnCallConfigurationPoliciesOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `OnCallApi.ValidateOnCallConfigurationPolicies`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `OnCallApi.ValidateOnCallConfigurationPolicies`:\n%s\n", responseContent)
}
