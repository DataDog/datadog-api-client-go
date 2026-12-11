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
	body := datadogV2.FolderItemsRequest{
		Data: []datadogV2.FolderItemResourceIdentifier{
			datadogV2.FolderItemResourceIdentifier{
				FolderNotebookResourceIdentifier: &datadogV2.FolderNotebookResourceIdentifier{
					Id:   "12345",
					Type: datadogV2.FOLDERNOTEBOOKTYPE_NOTEBOOKS,
				}},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.RemoveFolderItems", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebookFoldersApi(apiClient)
	resp, r, err := api.RemoveFolderItems(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.RemoveFolderItems`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebookFoldersApi.RemoveFolderItems`:\n%s\n", responseContent)
}
