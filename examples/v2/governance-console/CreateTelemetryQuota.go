// Create a telemetry quota returns "Created" response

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
	body := datadogV2.TelemetryQuotaCreateRequest{
		Data: datadogV2.TelemetryQuotaCreateData{
			Type: datadogV2.TELEMETRYQUOTATYPE_TELEMETRY_QUOTA,
			Attributes: datadogV2.TelemetryQuotaCreateAttributes{
				Origin:      datadogV2.TELEMETRYQUOTAORIGIN_SPANS,
				Name:        "Example-Governance-Console",
				Limit:       1000000000000,
				Granularity: datadogV2.TELEMETRYQUOTAGRANULARITY_MONTHLY,
				Enabled:     datadog.PtrBool(false),
				NotificationThresholds: []datadogV2.TelemetryQuotaNotificationThreshold{
					{
						Threshold: 90,
						Targets: []string{
							"@test@example.com",
						},
					},
				},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateTelemetryQuota", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGovernanceConsoleApi(apiClient)
	resp, r, err := api.CreateTelemetryQuota(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GovernanceConsoleApi.CreateTelemetryQuota`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GovernanceConsoleApi.CreateTelemetryQuota`:\n%s\n", responseContent)
}
