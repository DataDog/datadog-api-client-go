// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DeploymentGateFeedbackNotificationKind Notification context associated with the feedback.
// - `blocking`: A blocking gate evaluation failure.
// - `dry_run`: A gate evaluated in dry-run mode.
// - `shadow`: A shadow rule evaluation.
// - `dry_run_rule_failure`: A dry-run rule failure on an evaluation where the gate itself did not fail.
type DeploymentGateFeedbackNotificationKind string

// List of DeploymentGateFeedbackNotificationKind.
const (
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_BLOCKING             DeploymentGateFeedbackNotificationKind = "blocking"
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_DRY_RUN              DeploymentGateFeedbackNotificationKind = "dry_run"
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_SHADOW               DeploymentGateFeedbackNotificationKind = "shadow"
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_DRY_RUN_RULE_FAILURE DeploymentGateFeedbackNotificationKind = "dry_run_rule_failure"
)

var allowedDeploymentGateFeedbackNotificationKindEnumValues = []DeploymentGateFeedbackNotificationKind{
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_BLOCKING,
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_DRY_RUN,
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_SHADOW,
	DEPLOYMENTGATEFEEDBACKNOTIFICATIONKIND_DRY_RUN_RULE_FAILURE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DeploymentGateFeedbackNotificationKind) GetAllowedValues() []DeploymentGateFeedbackNotificationKind {
	return allowedDeploymentGateFeedbackNotificationKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DeploymentGateFeedbackNotificationKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DeploymentGateFeedbackNotificationKind(value)
	return nil
}

// NewDeploymentGateFeedbackNotificationKindFromValue returns a pointer to a valid DeploymentGateFeedbackNotificationKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDeploymentGateFeedbackNotificationKindFromValue(v string) (*DeploymentGateFeedbackNotificationKind, error) {
	ev := DeploymentGateFeedbackNotificationKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DeploymentGateFeedbackNotificationKind: valid values are %v", v, allowedDeploymentGateFeedbackNotificationKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DeploymentGateFeedbackNotificationKind) IsValid() bool {
	for _, existing := range allowedDeploymentGateFeedbackNotificationKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DeploymentGateFeedbackNotificationKind value.
func (v DeploymentGateFeedbackNotificationKind) Ptr() *DeploymentGateFeedbackNotificationKind {
	return &v
}
