// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleInfraRootCauseType The type identifier for an infrastructure root cause.
type DeploymentGatesRuleInfraRootCauseType string

// List of DeploymentGatesRuleInfraRootCauseType.
const (
	DEPLOYMENTGATESRULEINFRAROOTCAUSETYPE_INFRA DeploymentGatesRuleInfraRootCauseType = "infra"
)

var allowedDeploymentGatesRuleInfraRootCauseTypeEnumValues = []DeploymentGatesRuleInfraRootCauseType{
	DEPLOYMENTGATESRULEINFRAROOTCAUSETYPE_INFRA,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGatesRuleInfraRootCauseType) GetAllowedValues() []DeploymentGatesRuleInfraRootCauseType {
	return allowedDeploymentGatesRuleInfraRootCauseTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGatesRuleInfraRootCauseType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGatesRuleInfraRootCauseType(value)
	return nil
}

// NewDeploymentGatesRuleInfraRootCauseTypeFromValue returns a pointer to a valid DeploymentGatesRuleInfraRootCauseType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGatesRuleInfraRootCauseTypeFromValue(v string) (*DeploymentGatesRuleInfraRootCauseType, error) {
	ev := DeploymentGatesRuleInfraRootCauseType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGatesRuleInfraRootCauseType: valid values are %v", v, allowedDeploymentGatesRuleInfraRootCauseTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGatesRuleInfraRootCauseType) IsValid() bool {
	for _, existing := range allowedDeploymentGatesRuleInfraRootCauseTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGatesRuleInfraRootCauseType value.
func (v DeploymentGatesRuleInfraRootCauseType) Ptr() *DeploymentGatesRuleInfraRootCauseType {
	return &v
}
