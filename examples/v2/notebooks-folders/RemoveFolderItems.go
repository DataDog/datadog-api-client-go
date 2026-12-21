// Remove items from a notebook folder returns "OK" response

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
	// there is a valid "folder" in the system
	FolderDataID := uuid.MustParse(os.Getenv("FOLDER_DATA_ID"))

	// there is a valid "destination_folder" in the system
	DestinationFolderDataID := uuid.MustParse(os.Getenv("DESTINATION_FOLDER_DATA_ID"))

	body := datadogV2.FolderItemsRequest{
		Data: []datadogV2.FolderItemResourceIdentifier{
			datadogV2.FolderItemResourceIdentifier{
				FolderResourceIdentifier: &datadogV2.FolderResourceIdentifier{
					Type: datadogV2.FOLDERTYPE_FOLDERS,
					Id:   DestinationFolderDataID,
				}},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AddFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.RemoveFolderItems", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.RemoveFolderItems(ctx, FolderDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.RemoveFolderItems`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.RemoveFolderItems`:\n%s\n", responseContent)
}
