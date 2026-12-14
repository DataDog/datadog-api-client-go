// Update a notebook folder returns "OK" response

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

	body := datadogV2.FolderUpdateRequest{
		Data: datadogV2.FolderUpdateData{
			Type: datadogV2.FOLDERTYPE_FOLDERS,
			Id:   FolderDataID,
			Attributes: datadogV2.FolderUpdateAttributes{
				Name:        datadog.PtrString("Example-Notebook-Folder"),
				Description: *datadog.NewNullableString(datadog.PtrString("Updated by the API BDD suite")),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AddFolderItemParent", true)
	configuration.SetUnstableOperationEnabled("v2.AddFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.GetFolder", true)
	configuration.SetUnstableOperationEnabled("v2.ListFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.ListFolders", true)
	configuration.SetUnstableOperationEnabled("v2.RemoveFolderItemParent", true)
	configuration.SetUnstableOperationEnabled("v2.RemoveFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.UpdateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.UpdateFolderItemParent", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebookFoldersApi(apiClient)
	resp, r, err := api.UpdateFolder(ctx, FolderDataID, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.UpdateFolder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebookFoldersApi.UpdateFolder`:\n%s\n", responseContent)
}
