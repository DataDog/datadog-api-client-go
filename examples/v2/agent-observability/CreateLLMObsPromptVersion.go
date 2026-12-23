// Create a new Agent Observability prompt version returns "OK" response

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
	body := datadogV2.LLMObsCreatePromptVersionRequest{
		Data: datadogV2.LLMObsCreatePromptVersionData{
			Type: datadogV2.LLMOBSPROMPTVERSIONTYPE_PROMPT_TEMPLATE_VERSIONS,
			Attributes: datadogV2.LLMObsCreatePromptVersionDataAttributes{
				Template: datadogV2.LLMObsPromptTemplate{
					LLMObsPromptTextTemplate: datadog.PtrString("You are a helpful assistant for {{audience}}.")},
				Config: map[string]interface{}{
					"model":           "provider-model",
					"temperature":     0.2,
					"response_format": "{'type': 'json_object'}",
				},
				Labels: []datadogV2.LLMObsPromptVersionLabel{
					datadogV2.LLMOBSPROMPTVERSIONLABEL_PRODUCTION,
				},
				EnvIds: []string{},
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewAgentObservabilityApi(apiClient)
	resp, r, err := api.CreateLLMObsPromptVersion(ctx, "prompt_id", body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentObservabilityApi.CreateLLMObsPromptVersion`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `AgentObservabilityApi.CreateLLMObsPromptVersion`:\n%s\n", responseContent)
}
