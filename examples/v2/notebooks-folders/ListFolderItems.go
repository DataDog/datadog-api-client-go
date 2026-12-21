// List items in a notebook folder returns "OK" response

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

	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.AddFolderItems", true)
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.ListFolderItems", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.ListFolderItems(ctx, FolderDataID)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.ListFolderItems`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.ListFolderItems`:\n%s\n", responseContent)
}
