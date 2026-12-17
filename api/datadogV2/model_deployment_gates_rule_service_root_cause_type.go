// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleServiceRootCauseType The type identifier for a service root cause.
type DeploymentGatesRuleServiceRootCauseType string

// List of DeploymentGatesRuleServiceRootCauseType.
const (
	DEPLOYMENTGATESRULESERVICEROOTCAUSETYPE_SERVICE DeploymentGatesRuleServiceRootCauseType = "service"
)

var allowedDeploymentGatesRuleServiceRootCauseTypeEnumValues = []DeploymentGatesRuleServiceRootCauseType{
	DEPLOYMENTGATESRULESERVICEROOTCAUSETYPE_SERVICE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGatesRuleServiceRootCauseType) GetAllowedValues() []DeploymentGatesRuleServiceRootCauseType {
	return allowedDeploymentGatesRuleServiceRootCauseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGatesRuleServiceRootCauseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGatesRuleServiceRootCauseType(value)
	return nil
}

// NewDeploymentGatesRuleServiceRootCauseTypeFromValue returns a pointer to a valid DeploymentGatesRuleServiceRootCauseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGatesRuleServiceRootCauseTypeFromValue(v string) (*DeploymentGatesRuleServiceRootCauseType, error) {
	ev := DeploymentGatesRuleServiceRootCauseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGatesRuleServiceRootCauseType: valid values are %v", v, allowedDeploymentGatesRuleServiceRootCauseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGatesRuleServiceRootCauseType) IsValid() bool {
	for _, existing := range allowedDeploymentGatesRuleServiceRootCauseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGatesRuleServiceRootCauseType value.
func (v DeploymentGatesRuleServiceRootCauseType) Ptr() *DeploymentGatesRuleServiceRootCauseType {
	return &v
}
