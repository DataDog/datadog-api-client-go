// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackDataType JSON:API type for deployment gate evaluation feedback.
type DeploymentGateFeedbackDataType string

// List of DeploymentGateFeedbackDataType.
const (
	DEPLOYMENTGATEFEEDBACKDATATYPE_DEPLOYMENT_GATE_FEEDBACK DeploymentGateFeedbackDataType = "deployment_gate_feedback"
)

var allowedDeploymentGateFeedbackDataTypeEnumValues = []DeploymentGateFeedbackDataType{
	DEPLOYMENTGATEFEEDBACKDATATYPE_DEPLOYMENT_GATE_FEEDBACK,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGateFeedbackDataType) GetAllowedValues() []DeploymentGateFeedbackDataType {
	return allowedDeploymentGateFeedbackDataTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGateFeedbackDataType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGateFeedbackDataType(value)
	return nil
}

// NewDeploymentGateFeedbackDataTypeFromValue returns a pointer to a valid DeploymentGateFeedbackDataType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGateFeedbackDataTypeFromValue(v string) (*DeploymentGateFeedbackDataType, error) {
	ev := DeploymentGateFeedbackDataType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGateFeedbackDataType: valid values are %v", v, allowedDeploymentGateFeedbackDataTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGateFeedbackDataType) IsValid() bool {
	for _, existing := range allowedDeploymentGateFeedbackDataTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGateFeedbackDataType value.
func (v DeploymentGateFeedbackDataType) Ptr() *DeploymentGateFeedbackDataType {
	return &v
}
