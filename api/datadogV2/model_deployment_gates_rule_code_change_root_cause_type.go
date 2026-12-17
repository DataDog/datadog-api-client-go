// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleCodeChangeRootCauseType The type identifier for a code change root cause.
type DeploymentGatesRuleCodeChangeRootCauseType string

// List of DeploymentGatesRuleCodeChangeRootCauseType.
const (
	DEPLOYMENTGATESRULECODECHANGEROOTCAUSETYPE_CODE_CHANGE DeploymentGatesRuleCodeChangeRootCauseType = "code_change"
)

var allowedDeploymentGatesRuleCodeChangeRootCauseTypeEnumValues = []DeploymentGatesRuleCodeChangeRootCauseType{
	DEPLOYMENTGATESRULECODECHANGEROOTCAUSETYPE_CODE_CHANGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGatesRuleCodeChangeRootCauseType) GetAllowedValues() []DeploymentGatesRuleCodeChangeRootCauseType {
	return allowedDeploymentGatesRuleCodeChangeRootCauseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGatesRuleCodeChangeRootCauseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGatesRuleCodeChangeRootCauseType(value)
	return nil
}

// NewDeploymentGatesRuleCodeChangeRootCauseTypeFromValue returns a pointer to a valid DeploymentGatesRuleCodeChangeRootCauseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGatesRuleCodeChangeRootCauseTypeFromValue(v string) (*DeploymentGatesRuleCodeChangeRootCauseType, error) {
	ev := DeploymentGatesRuleCodeChangeRootCauseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGatesRuleCodeChangeRootCauseType: valid values are %v", v, allowedDeploymentGatesRuleCodeChangeRootCauseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGatesRuleCodeChangeRootCauseType) IsValid() bool {
	for _, existing := range allowedDeploymentGatesRuleCodeChangeRootCauseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGatesRuleCodeChangeRootCauseType value.
func (v DeploymentGatesRuleCodeChangeRootCauseType) Ptr() *DeploymentGatesRuleCodeChangeRootCauseType {
	return &v
}
