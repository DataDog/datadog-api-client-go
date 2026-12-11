// Create a notebook folder returns "Created" response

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
	body := datadogV2.FolderCreateRequest{
		Data: datadogV2.FolderCreateData{
			Attributes: datadogV2.FolderCreateAttributes{
				Description: *datadog.NewNullableString(nil),
				Name:        "L",
			},
			Relationships: &datadogV2.FolderCreateRelationships{
				Items: &datadogV2.FolderItemsRequest{
					Data: []datadogV2.FolderItemResourceIdentifier{
						datadogV2.FolderItemResourceIdentifier{
							FolderNotebookResourceIdentifier: &datadogV2.FolderNotebookResourceIdentifier{
								Id:   "12345",
								Type: datadogV2.FOLDERNOTEBOOKTYPE_NOTEBOOKS,
							}},
					},
				},
			},
			Type: datadogV2.FOLDERTYPE_FOLDERS,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebookFoldersApi(apiClient)
	resp, r, err := api.CreateFolder(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebookFoldersApi.CreateFolder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebookFoldersApi.CreateFolder`:\n%s\n", responseContent)
}
