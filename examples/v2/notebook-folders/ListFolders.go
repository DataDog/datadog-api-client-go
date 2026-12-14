// List notebook folders returns "OK" response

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
	// there is a valid "folder" in the system
	FolderDataAttributesName := os.Getenv("FOLDER_DATA_ATTRIBUTES_NAME")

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
	resp, r, err := api.ListFolders(ctx, *datadogV2.NewListFoldersOptionalParameters().WithFilterQ(FolderDataAttributesName))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.ListFolders`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebookFoldersApi.ListFolders`:\n%s\n", responseContent)
}
