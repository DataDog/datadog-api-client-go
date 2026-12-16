// Update a telemetry quota returns "OK" response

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
	// there is a valid "telemetry_quota" in the system
	TelemetryQuotaDataID := uuid.MustParse(os.Getenv("TELEMETRY_QUOTA_DATA_ID"))

	body := datadogV2.TelemetryQuotaUpdateRequest{
		Data: datadogV2.TelemetryQuotaUpdateData{
			Id:   TelemetryQuotaDataID,
			Type: datadogV2.TELEMETRYQUOTATYPE_TELEMETRY_QUOTA,
			Attributes: datadogV2.TelemetryQuotaUpdateAttributes{
				Name:  datadog.PtrString("Example-Governance-Console-updated"),
				Limit: datadog.PtrInt64(999999999999),
				NotificationThresholds: []datadogV2.TelemetryQuotaNotificationThreshold{
					{
						Threshold: 75,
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
	configuration.SetUnstableOperationEnabled("v2.UpdateTelemetryQuota", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewGovernanceConsoleApi(apiClient)
	resp, r, err := api.UpdateTelemetryQuota(ctx, TelemetryQuotaDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `GovernanceConsoleApi.UpdateTelemetryQuota`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `GovernanceConsoleApi.UpdateTelemetryQuota`:\n%s\n", responseContent)
}
