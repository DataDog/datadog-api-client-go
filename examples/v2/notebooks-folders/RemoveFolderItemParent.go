// Detach an item from its parent folder returns "OK" response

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
	// there is a valid "destination_folder" in the system

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AddFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.RemoveFolderItemParent", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.RemoveFolderItemParent(ctx, "folder:")

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.RemoveFolderItemParent`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.RemoveFolderItemParent`:\n%s\n", responseContent)
}
