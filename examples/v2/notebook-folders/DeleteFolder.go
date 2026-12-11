// Delete a notebook folder returns "No Content" response

package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
	"github.com/DataDog/datadog-api-client-go/v2/api/datadogV2"
	"github.com/google/uuid"
)

func main() {
	// there is a valid "folder" in the system
	FolderDataID := uuid.MustParse(os.Getenv("FOLDER_DATA_ID"))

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
	r, err := api.DeleteFolder(ctx, FolderDataID, *datadogV2.NewDeleteFolderOptionalParameters())

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.DeleteFolder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
