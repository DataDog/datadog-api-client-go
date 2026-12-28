// Create deployment gate evaluation feedback returns "Created" response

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
	body := datadogV2.CreateDeploymentGateEvaluationFeedbackRequest{
		Data: datadogV2.CreateDeploymentGateEvaluationFeedbackData{
			Id:   datadog.PtrString("9f3c7e12-4a8b-4d6e-91c2-3b5a7d9e0f12"),
			Type: datadogV2.DEPLOYMENTGATEEVALUATIONFEEDBACKREQUESTDATATYPE_GATE_EVALUATION_FEEDBACK,
			Attributes: datadogV2.CreateDeploymentGateEvaluationFeedbackAttributes{
				CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes: &datadogV2.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes{
					Verdict:          datadogV2.DEPLOYMENTGATEFEEDBACKVERDICT_INCORRECT,
					RuleEvaluationId: datadog.PtrUUID(uuid.MustParse("2c9c8b63-6a3f-4c66-8e3b-7d8a0f9b2e02")),
					Comment:          datadog.PtrString("Monitor fired due to a planned load test rather than a deployment regression."),
					NotificationKind: datadogV2.DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_BLOCKING.Ptr(),
				}},
		},
	}
	ctx := datadog.NewDefaultContext(context.Background())
	ctx = context.WithValue(ctx, datadog.ContextAccessToken, os.Getenv("DD_BEARER_TOKEN"))
	configuration := datadog.NewConfiguration()
	configuration.SetUnstableOperationEnabled("v2.CreateDeploymentGateEvaluationFeedback", true)
	apiClient := datadog.NewAPIClient(configuration)
	api := datadogV2.NewDeploymentGatesApi(apiClient)
	resp, r, err := api.CreateDeploymentGateEvaluationFeedback(ctx, uuid.MustParse("7853af70-e6bf-49d8-a6cc-1b9b50ef0537"), body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `DeploymentGatesApi.CreateDeploymentGateEvaluationFeedback`: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}

	responseContent, _ := json.MarshalIndent(resp, "", "  ")
	fmt.Fprintf(os.Stdout, "Response from `DeploymentGatesApi.CreateDeploymentGateEvaluationFeedback`:\n%s\n", responseContent)
}
