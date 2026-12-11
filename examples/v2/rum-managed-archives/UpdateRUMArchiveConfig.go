// Create or update an archive configuration returns "OK" response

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
	body := datadogV2.RUMArchiveConfigUpsertRequest{
		Data: datadogV2.RUMArchiveConfigUpsertData{
			Attributes: datadogV2.RUMArchiveConfigUpsertAttributes{
				Enabled:       true,
				RetentionDays: datadog.PtrInt32(90),
			},
			Id:   uuid.MustParse("abcd1234-0000-0000-abcd-1234abcd5678"),
			Type: datadogV2.RUMARCHIVECONFIGTYPE_RUM_ARCHIVE_CONFIG,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewRUMManagedArchivesApi(apiClient)
	resp, r, err := api.UpdateRUMArchiveConfig(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `RUMManagedArchivesApi.UpdateRUMArchiveConfig`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `RUMManagedArchivesApi.UpdateRUMArchiveConfig`:\n%s\n", responseContent)
}
