// Create an APM metric monitor returns "OK" response

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV1"
)

func main() {
	body := datadogV1.Monitor{
		Name:    datadog.PtrString("Example-Monitor"),
		Type:    datadogV1.MONITORTYPE_APM_METRIC_ALERT,
		Query:   `formula("query1").rollup("avg").last("5m") > 0.5`,
		Message: datadog.PtrString("APM metric alert triggered"),
		Tags: []string{
			"test:examplemonitor",
			"env:ci",
		},
		Options: &datadogV1.MonitorOptions{
			Thresholds: &datadogV1.MonitorThresholds{
				Critical: datadog.PtrFloat64(0.5),
			},
			Variables: []datadogV1.MonitorFormulaAndFunctionQueryDefinition{
				datadogV1.MonitorFormulaAndFunctionQueryDefinition{
					MonitorFormulaAndFunctionApmMetricQueryDefinition: &datadogV1.MonitorFormulaAndFunctionApmMetricQueryDefinition{
						Name:          "query1",
						DataSource:    datadogV1.MONITORFORMULAANDFUNCTIONAPMMETRICDATASOURCE_APM_METRICS,
						Stat:          datadogV1.MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P95,
						Service:       datadog.PtrString("web-store"),
						SpanKind:      datadogV1.MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_SERVER.Ptr(),
						OperationMode: datadogV1.MONITORFORMULAANDFUNCTIONAPMMETRICOPERATIONMODE_UNION.Ptr(),
						GroupBy: []string{
							"operation_name",
						},
						QueryFilter: datadog.PtrString("env:prod"),
					}},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV1.NewMonitorsApi(apiClient)
	resp, r, err := api.CreateMonitor(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `MonitorsApi.CreateMonitor`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `MonitorsApi.CreateMonitor`:\n%s\n", responseContent)
}
