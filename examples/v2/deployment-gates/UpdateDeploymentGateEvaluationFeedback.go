// Update deployment gate evaluation feedback returns "OK" response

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
	body := datadogV2.UpdateDeploymentGateEvaluationFeedbackRequest{
		Data: datadogV2.UpdateDeploymentGateEvaluationFeedbackData{
			Id:   uuid.MustParse("4e1eac85-8c51-4e88-a05d-9fac2b1d4a04"),
			Type: datadogV2.DEPLOYMENTGATEFEEDBACKDATATYPE_DEPLOYMENT_GATE_FEEDBACK,
			Attributes: datadogV2.UpdateDeploymentGateEvaluationFeedbackAttributes{
				Verdict:  datadogV2.DEPLOYMENTGATEFEEDBACKVERDICT_INCORRECT.Ptr(),
				Feedback: datadogV2.DEPLOYMENTGATEFEEDBACKLEGACYVALUE_FALSE_POSITIVE.Ptr(),
				Comment:  *datadog.NewNullableString(datadog.PtrString("Confirmed as a real regression after checking error logs.")),
			},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.UpdateDeploymentGateEvaluationFeedback", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewDeploymentGatesApi(apiClient)
	resp, r, err := api.UpdateDeploymentGateEvaluationFeedback(ctx, uuid.MustParse("7853af70-e6bf-49d8-a6cc-1b9b50ef0537"), uuid.MustParse("4e1eac85-8c51-4e88-a05d-9fac2b1d4a04"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeploymentGatesApi.UpdateDeploymentGateEvaluationFeedback`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `DeploymentGatesApi.UpdateDeploymentGateEvaluationFeedback`:\n%s\n", responseContent)
}
