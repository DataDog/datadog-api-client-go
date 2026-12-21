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
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	configuration.SetUnstableOperationEnabled("v2.ListFolders", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.ListFolders(ctx, *datadogV2.NewListFoldersOptionalParameters().WithFilterQ(FolderDataAttributesName).WithPageNumber(1).WithPageSize(1))

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.ListFolders`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.ListFolders`:\n%s\n", responseContent)
}
