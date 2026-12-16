// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGatesRuleRecommendationAction The suggested follow-up action.
// - `rollback`: Roll the deployment back.
// - `roll_forward`: Keep the deployment and ship a fix forward.
// - `none`: No appropriate follow-up could be identified.
type DeploymentGatesRuleRecommendationAction string

// List of DeploymentGatesRuleRecommendationAction.
const (
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_ROLLBACK     DeploymentGatesRuleRecommendationAction = "rollback"
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_ROLL_FORWARD DeploymentGatesRuleRecommendationAction = "roll_forward"
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_NONE         DeploymentGatesRuleRecommendationAction = "none"
)

var allowedDeploymentGatesRuleRecommendationActionEnumValues = []DeploymentGatesRuleRecommendationAction{
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_ROLLBACK,
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_ROLL_FORWARD,
	DEPLOYMENTGATESRULERECOMMENDATIONACTION_NONE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGatesRuleRecommendationAction) GetAllowedValues() []DeploymentGatesRuleRecommendationAction {
	return allowedDeploymentGatesRuleRecommendationActionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGatesRuleRecommendationAction) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGatesRuleRecommendationAction(value)
	return nil
}

// NewDeploymentGatesRuleRecommendationActionFromValue returns a pointer to a valid DeploymentGatesRuleRecommendationAction
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGatesRuleRecommendationActionFromValue(v string) (*DeploymentGatesRuleRecommendationAction, error) {
	ev := DeploymentGatesRuleRecommendationAction(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGatesRuleRecommendationAction: valid values are %v", v, allowedDeploymentGatesRuleRecommendationActionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGatesRuleRecommendationAction) IsValid() bool {
	for _, existing := range allowedDeploymentGatesRuleRecommendationActionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGatesRuleRecommendationAction value.
func (v DeploymentGatesRuleRecommendationAction) Ptr() *DeploymentGatesRuleRecommendationAction {
	return &v
}
