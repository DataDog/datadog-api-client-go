// Validate an observability pipeline with database source mssql engine returns "OK" response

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
	body := datadogV2.ObservabilityPipelineSpec{
		Data: datadogV2.ObservabilityPipelineSpecData{
			Attributes: datadogV2.ObservabilityPipelineDataAttributes{
				Config: datadogV2.ObservabilityPipelineConfig{
					Destinations: []datadogV2.ObservabilityPipelineConfigDestinationItem{
						datadogV2.ObservabilityPipelineConfigDestinationItem{
							ObservabilityPipelineDatadogLogsDestination: &datadogV2.ObservabilityPipelineDatadogLogsDestination{
								Id: "datadog-logs-destination",
								Inputs: []string{
									"my-processor-group",
								},
								Type: datadogV2.OBSERVABILITYPIPELINEDATADOGLOGSDESTINATIONTYPE_DATADOG_LOGS,
							}},
					},
					ProcessorGroups: []datadogV2.ObservabilityPipelineConfigProcessorGroup{
						{
							Enabled: true,
							Id:      "my-processor-group",
							Include: "service:my-service",
							Inputs: []string{
								"database-source",
							},
							Processors: []datadogV2.ObservabilityPipelineConfigProcessorItem{
								datadogV2.ObservabilityPipelineConfigProcessorItem{
									ObservabilityPipelineFilterProcessor: &datadogV2.ObservabilityPipelineFilterProcessor{
										Enabled: true,
										Id:      "filter-processor",
										Include: "service:my-service",
										Type:    datadogV2.OBSERVABILITYPIPELINEFILTERPROCESSORTYPE_FILTER,
									}},
							},
						},
					},
					Sources: []datadogV2.ObservabilityPipelineConfigSourceItem{
						datadogV2.ObservabilityPipelineConfigSourceItem{
							ObservabilityPipelineDatabaseSource: &datadogV2.ObservabilityPipelineDatabaseSource{
								Id:   "database-source",
								Type: datadogV2.OBSERVABILITYPIPELINEDATABASESOURCETYPE_DATABASE,
								Engine: datadogV2.ObservabilityPipelineDatabaseSourceEngine{
									Type:                datadogV2.OBSERVABILITYPIPELINEDATABASESOURCEENGINETYPE_MSSQL,
									ConnectionStringKey: datadog.PtrString("SOURCE_DATABASE_CONNECTION_STRING"),
									Auth: &datadogV2.ObservabilityPipelineDatabaseSourceEngineAuth{
										Strategy: datadogV2.OBSERVABILITYPIPELINEDATABASESOURCEENGINEAUTHSTRATEGY_ENTRA_ID,
										Credential: &datadogV2.ObservabilityPipelineDatabaseSourceEngineAuthCredential{
											ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity: &datadogV2.ObservabilityPipelineAzureDataExplorerDestinationAuthManagedIdentity{
												AzureCredentialKind: datadogV2.OBSERVABILITYPIPELINEAZUREDATAEXPLORERDESTINATIONAUTHMANAGEDIDENTITYKIND_MANAGED_IDENTITY,
											}},
									},
								},
								Queries: []datadogV2.ObservabilityPipelineDatabaseSourceQuery{
									{
										Name:     "recent-orders",
										FilePath: "queries/recent_orders.sql",
										Execution: datadogV2.ObservabilityPipelineDatabaseSourceQueryExecution{
											Mode: datadogV2.OBSERVABILITYPIPELINEDATABASESOURCEQUERYEXECUTIONMODE_BATCH,
										},
										Schedule: "0 2 * * *",
									},
								},
							}},
					},
				},
				Name: "Pipeline with Database Source MSSQL",
			},
			Type: "pipelines",
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewObservabilityPipelinesApi(apiClient)
	resp, r, err := api.ValidatePipeline(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `ObservabilityPipelinesApi.ValidatePipeline`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `ObservabilityPipelinesApi.ValidatePipeline`:\n%s\n", responseContent)
}
