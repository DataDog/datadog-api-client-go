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
			Type: datadogV2.FOLDERTYPE_FOLDERS,
			Attributes: datadogV2.FolderCreateAttributes{
				Name:        "nbk-876-bdd-create-Example-Notebooks-Folder",
				Description: *datadog.NewNullableString(datadog.PtrString("Created by the API BDD suite")),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateFolder", true)
	configuration.SetUnstableOperationEnabled("v2.DeleteFolder", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewNotebooksFoldersApi(apiClient)
	resp, r, err := api.CreateFolder(ctx, body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `NotebooksFoldersApi.CreateFolder`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `NotebooksFoldersApi.CreateFolder`:\n%s\n", responseContent)
}
