// Update a custom pricing rule returns "OK" response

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
	body := datadogV2.LLMObsCustomPricingRuleUpdateRequest{
		Data: datadogV2.LLMObsCustomPricingRuleUpdateData{
			Attributes: datadogV2.LLMObsCustomPricingRuleUpdateAttributes{
				AppliesToTools:     *datadog.NewNullableBool(nil),
				CacheAudioReadMtok: *datadog.NewNullableFloat64(nil),
				CacheImageReadMtok: *datadog.NewNullableFloat64(nil),
				CacheReadInputMtok: *datadog.NewNullableFloat64(nil),
				CacheWriteMtok:     *datadog.NewNullableFloat64(nil),
				ExtraTiers: []datadogV2.LLMObsCustomPricingTier{
					{
						CacheAudioReadMtok: datadog.PtrFloat64(0.5),
						CacheImageReadMtok: datadog.PtrFloat64(0.5),
						CacheReadInputMtok: datadog.PtrFloat64(0.5),
						CacheWriteMtok:     datadog.PtrFloat64(3.75),
						InputAudioMtok:     datadog.PtrFloat64(40),
						InputImageMtok:     datadog.PtrFloat64(5),
						MinInputTokens:     200000,
						NonCachedInputMtok: datadog.PtrFloat64(5),
						OutputAudioMtok:    datadog.PtrFloat64(80),
						OutputImageMtok:    datadog.PtrFloat64(40),
						OutputMtok:         datadog.PtrFloat64(22.5),
						StorageSearchKcall: datadog.PtrFloat64(2.5),
						WebSearchKcall:     datadog.PtrFloat64(10),
					},
				},
				InputAudioMtok:     *datadog.NewNullableFloat64(nil),
				InputImageMtok:     *datadog.NewNullableFloat64(nil),
				ModelId:            *datadog.NewNullableString(datadog.PtrString("gpt-4o")),
				ModelMatch:         *datadogV2.NewNullableLLMObsCustomPricingModelMatch(nil),
				Multiplier:         *datadog.NewNullableFloat64(nil),
				NonCachedInputMtok: *datadog.NewNullableFloat64(nil),
				OutputAudioMtok:    *datadog.NewNullableFloat64(nil),
				OutputImageMtok:    *datadog.NewNullableFloat64(nil),
				OutputMtok:         *datadog.NewNullableFloat64(datadog.PtrFloat64(3)),
				ProviderId:         *datadog.NewNullableString(datadog.PtrString("openai")),
				RuleType:           datadogV2.LLMOBSCUSTOMPRICINGRULEKIND_CUSTOM_CATALOG_RATES.Ptr(),
				ServiceTier:        datadogV2.LLMOBSCUSTOMPRICINGSERVICETIER_STANDARD.Ptr(),
				StorageSearchKcall: *datadog.NewNullableFloat64(nil),
				WebSearchKcall:     *datadog.NewNullableFloat64(nil),
			},
			Type: datadogV2.LLMOBSCUSTOMPRICINGRULETYPE_CUSTOM_PRICING_RULES,
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateLLMObsCustomPricingRule", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewAgentObservabilityApi(apiClient)
	resp, r, err := api.UpdateLLMObsCustomPricingRule(ctx, uuid.MustParse("9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `AgentObservabilityApi.UpdateLLMObsCustomPricingRule`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `AgentObservabilityApi.UpdateLLMObsCustomPricingRule`:\n%s\n", responseContent)
}
