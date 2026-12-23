// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackLegacyValue Legacy feedback alias accepted when `verdict` is omitted.
// - `accurate`: Maps to `correct`.
// - `false_positive`: Maps to `incorrect`.
type DeploymentGateFeedbackLegacyValue string

// List of DeploymentGateFeedbackLegacyValue.
const (
	DEPLOYMENTGATEFEEDBACKLEGACYVALUE_ACCURATE       DeploymentGateFeedbackLegacyValue = "accurate"
	DEPLOYMENTGATEFEEDBACKLEGACYVALUE_FALSE_POSITIVE DeploymentGateFeedbackLegacyValue = "false_positive"
)

var allowedDeploymentGateFeedbackLegacyValueEnumValues = []DeploymentGateFeedbackLegacyValue{
	DEPLOYMENTGATEFEEDBACKLEGACYVALUE_ACCURATE,
	DEPLOYMENTGATEFEEDBACKLEGACYVALUE_FALSE_POSITIVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGateFeedbackLegacyValue) GetAllowedValues() []DeploymentGateFeedbackLegacyValue {
	return allowedDeploymentGateFeedbackLegacyValueEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGateFeedbackLegacyValue) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGateFeedbackLegacyValue(value)
	return nil
}

// NewDeploymentGateFeedbackLegacyValueFromValue returns a pointer to a valid DeploymentGateFeedbackLegacyValue
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGateFeedbackLegacyValueFromValue(v string) (*DeploymentGateFeedbackLegacyValue, error) {
	ev := DeploymentGateFeedbackLegacyValue(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGateFeedbackLegacyValue: valid values are %v", v, allowedDeploymentGateFeedbackLegacyValueEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGateFeedbackLegacyValue) IsValid() bool {
	for _, existing := range allowedDeploymentGateFeedbackLegacyValueEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGateFeedbackLegacyValue value.
func (v DeploymentGateFeedbackLegacyValue) Ptr() *DeploymentGateFeedbackLegacyValue {
	return &v
}
