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
	// there is a valid "destination_folder" in the system

	// there is a valid "target_folder" in the system
	TargetFolderDataID := uuid.MustParse(os.Getenv("TARGET_FOLDER_DATA_ID"))

	body := datadogV2.FolderItemParentRequest{
		Data: *datadogV2.NewNullableFolderNullableResourceIdentifier(&datadogV2.FolderNullableResourceIdentifier{
			Type: datadogV2.FOLDERTYPE_FOLDERS,
			Id:   TargetFolderDataID,
		}),
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AddFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.UpdateFolderItemParent", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.UpdateFolderItemParent(ctx, "folder:", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.UpdateFolderItemParent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.UpdateFolderItemParent`:\n%s\n", responseContent)
}
