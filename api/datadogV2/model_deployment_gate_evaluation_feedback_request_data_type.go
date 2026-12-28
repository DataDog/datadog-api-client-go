// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateEvaluationFeedbackRequestDataType JSON:API type for creating deployment gate evaluation feedback.
type DeploymentGateEvaluationFeedbackRequestDataType string

// List of DeploymentGateEvaluationFeedbackRequestDataType.
const (
	DEPLOYMENTGATEEVALUATIONFEEDBACKREQUESTDATATYPE_GATE_EVALUATION_FEEDBACK DeploymentGateEvaluationFeedbackRequestDataType = "gate_evaluation_feedback"
)

var allowedDeploymentGateEvaluationFeedbackRequestDataTypeEnumValues = []DeploymentGateEvaluationFeedbackRequestDataType{
	DEPLOYMENTGATEEVALUATIONFEEDBACKREQUESTDATATYPE_GATE_EVALUATION_FEEDBACK,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGateEvaluationFeedbackRequestDataType) GetAllowedValues() []DeploymentGateEvaluationFeedbackRequestDataType {
	return allowedDeploymentGateEvaluationFeedbackRequestDataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGateEvaluationFeedbackRequestDataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGateEvaluationFeedbackRequestDataType(value)
	return nil
}

// NewDeploymentGateEvaluationFeedbackRequestDataTypeFromValue returns a pointer to a valid DeploymentGateEvaluationFeedbackRequestDataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGateEvaluationFeedbackRequestDataTypeFromValue(v string) (*DeploymentGateEvaluationFeedbackRequestDataType, error) {
	ev := DeploymentGateEvaluationFeedbackRequestDataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGateEvaluationFeedbackRequestDataType: valid values are %v", v, allowedDeploymentGateEvaluationFeedbackRequestDataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGateEvaluationFeedbackRequestDataType) IsValid() bool {
	for _, existing := range allowedDeploymentGateEvaluationFeedbackRequestDataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGateEvaluationFeedbackRequestDataType value.
func (v DeploymentGateEvaluationFeedbackRequestDataType) Ptr() *DeploymentGateEvaluationFeedbackRequestDataType {
	return &v
}
