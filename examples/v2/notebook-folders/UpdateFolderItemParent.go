// Update an item's parent folder returns "OK" response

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
	body := datadogV2.FolderItemParentRequest{
		Data: *datadogV2.NewNullableFolderNullableResourceIdentifier(&datadogV2.FolderNullableResourceIdentifier{
			Id:   uuid.MustParse("44444444-4444-4444-8444-444444444444"),
			Type: datadogV2.FOLDERTYPE_FOLDERS,
		}),
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateFolderItemParent", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebookFoldersApi(apiClient)
	resp, r, err := api.UpdateFolderItemParent(ctx, "notebook:1234", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.UpdateFolderItemParent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebookFoldersApi.UpdateFolderItemParent`:\n%s\n", responseContent)
}
