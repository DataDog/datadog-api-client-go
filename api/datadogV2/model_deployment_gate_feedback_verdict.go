// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackVerdict User verdict on whether the gate or rule evaluation outcome was correct.
// - `correct`: The evaluation outcome was accurate.
// - `incorrect`: The evaluation outcome was wrong (for example, a false positive or false negative).
type DeploymentGateFeedbackVerdict string

// List of DeploymentGateFeedbackVerdict.
const (
	DEPLOYMENTGATEFEEDBACKVERDICT_CORRECT   DeploymentGateFeedbackVerdict = "correct"
	DEPLOYMENTGATEFEEDBACKVERDICT_INCORRECT DeploymentGateFeedbackVerdict = "incorrect"
)

var allowedDeploymentGateFeedbackVerdictEnumValues = []DeploymentGateFeedbackVerdict{
	DEPLOYMENTGATEFEEDBACKVERDICT_CORRECT,
	DEPLOYMENTGATEFEEDBACKVERDICT_INCORRECT,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGateFeedbackVerdict) GetAllowedValues() []DeploymentGateFeedbackVerdict {
	return allowedDeploymentGateFeedbackVerdictEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGateFeedbackVerdict) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGateFeedbackVerdict(value)
	return nil
}

// NewDeploymentGateFeedbackVerdictFromValue returns a pointer to a valid DeploymentGateFeedbackVerdict
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGateFeedbackVerdictFromValue(v string) (*DeploymentGateFeedbackVerdict, error) {
	ev := DeploymentGateFeedbackVerdict(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGateFeedbackVerdict: valid values are %v", v, allowedDeploymentGateFeedbackVerdictEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGateFeedbackVerdict) IsValid() bool {
	for _, existing := range allowedDeploymentGateFeedbackVerdictEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGateFeedbackVerdict value.
func (v DeploymentGateFeedbackVerdict) Ptr() *DeploymentGateFeedbackVerdict {
	return &v
}
