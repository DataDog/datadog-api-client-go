// Validate an observability pipeline with Archive Search destinations returns "OK" response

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
			Type: "pipelines",
			Attributes: datadogV2.ObservabilityPipelineDataAttributes{
				Name: "Pipeline with Archive Search destinations",
				Config: datadogV2.ObservabilityPipelineConfig{
					PipelineType: datadogV2.OBSERVABILITYPIPELINECONFIGPIPELINETYPE_LOGS.Ptr(),
					Sources: []datadogV2.ObservabilityPipelineConfigSourceItem{
						datadogV2.ObservabilityPipelineConfigSourceItem{
							ObservabilityPipelineDatadogAgentSource: &datadogV2.ObservabilityPipelineDatadogAgentSource{
								Id:   "logs-source",
								Type: datadogV2.OBSERVABILITYPIPELINEDATADOGAGENTSOURCETYPE_DATADOG_AGENT,
							}},
					},
					Destinations: []datadogV2.ObservabilityPipelineConfigDestinationItem{
						datadogV2.ObservabilityPipelineConfigDestinationItem{
							ObservabilityPipelineAmazonS3Destination: &datadogV2.ObservabilityPipelineAmazonS3Destination{
								Id: "amazon_s3-archive",
								Inputs: []string{
									"logs-source",
								},
								Type: datadogV2.OBSERVABILITYPIPELINEAMAZONS3DESTINATIONTYPE_AMAZON_S3,
								ArchiveSearch: *datadogV2.NewNullableObservabilityPipelineAmazonS3DestinationArchiveSearch(&datadogV2.ObservabilityPipelineAmazonS3DestinationArchiveSearch{
									Enabled:                   *datadog.NewNullableBool(datadog.PtrBool(false)),
									AccountId:                 *datadog.NewNullableString(datadog.PtrString("123456789012")),
									RoleName:                  *datadog.NewNullableString(datadog.PtrString("")),
									ReconciledArchiveRecordId: *datadog.NewNullableString(datadog.PtrString("test-archive-s3")),
								}),
								Bucket:       "test-archive",
								Region:       "us-east-1",
								StorageClass: datadogV2.OBSERVABILITYPIPELINEAMAZONS3DESTINATIONSTORAGECLASS_STANDARD,
								KeyPrefix:    datadog.PtrString("logs/"),
							}},
						datadogV2.ObservabilityPipelineConfigDestinationItem{
							ObservabilityPipelineGoogleCloudStorageDestination: &datadogV2.ObservabilityPipelineGoogleCloudStorageDestination{
								Id: "google_cloud_storage-archive",
								Inputs: []string{
									"logs-source",
								},
								Type: datadogV2.OBSERVABILITYPIPELINEGOOGLECLOUDSTORAGEDESTINATIONTYPE_GOOGLE_CLOUD_STORAGE,
								ArchiveSearch: *datadogV2.NewNullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch(&datadogV2.ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch{
									ClientEmail: *datadog.NewNullableString(datadog.PtrString("test-archive@example.com")),
									ProjectId:   *datadog.NewNullableString(nil),
								}),
								Bucket:       "test-archive",
								StorageClass: datadogV2.OBSERVABILITYPIPELINEGOOGLECLOUDSTORAGEDESTINATIONSTORAGECLASS_STANDARD,
							}},
						datadogV2.ObservabilityPipelineConfigDestinationItem{
							AzureStorageDestination: &datadogV2.AzureStorageDestination{
								Id: "azure_storage-archive",
								Inputs: []string{
									"logs-source",
								},
								Type: datadogV2.AZURESTORAGEDESTINATIONTYPE_AZURE_STORAGE,
								ArchiveSearch: *datadogV2.NewNullableAzureStorageDestinationArchiveSearch(&datadogV2.AzureStorageDestinationArchiveSearch{
									Enabled:        *datadog.NewNullableBool(datadog.PtrBool(true)),
									TenantId:       *datadog.NewNullableString(datadog.PtrString("test-tenant")),
									ClientId:       *datadog.NewNullableString(datadog.PtrString("test-client")),
									StorageAccount: *datadog.NewNullableString(datadog.PtrString("teststorage")),
								}),
								ContainerName: "test-archive",
							}},
					},
				},
			},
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
