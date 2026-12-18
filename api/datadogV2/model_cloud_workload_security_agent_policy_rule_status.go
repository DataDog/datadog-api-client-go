// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CloudWorkloadSecurityAgentPolicyRuleStatus The status of the rule in the policy. Setting `blocking`, or enabling a rule that has a `kill` or
// `network_filter` action,
// requires the `security_monitoring_cws_agent_rules_actions` permission.
type CloudWorkloadSecurityAgentPolicyRuleStatus string

// List of CloudWorkloadSecurityAgentPolicyRuleStatus.
const (
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_MONITORING CloudWorkloadSecurityAgentPolicyRuleStatus = "monitoring"
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_DISABLED   CloudWorkloadSecurityAgentPolicyRuleStatus = "disabled"
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_BLOCKING   CloudWorkloadSecurityAgentPolicyRuleStatus = "blocking"
)

var allowedCloudWorkloadSecurityAgentPolicyRuleStatusEnumValues = []CloudWorkloadSecurityAgentPolicyRuleStatus{
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_MONITORING,
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_DISABLED,
	CLOUDWORKLOADSECURITYAGENTPOLICYRULESTATUS_BLOCKING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CloudWorkloadSecurityAgentPolicyRuleStatus) GetAllowedValues() []CloudWorkloadSecurityAgentPolicyRuleStatus {
	return allowedCloudWorkloadSecurityAgentPolicyRuleStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CloudWorkloadSecurityAgentPolicyRuleStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CloudWorkloadSecurityAgentPolicyRuleStatus(value)
	return nil
}

// NewCloudWorkloadSecurityAgentPolicyRuleStatusFromValue returns a pointer to a valid CloudWorkloadSecurityAgentPolicyRuleStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCloudWorkloadSecurityAgentPolicyRuleStatusFromValue(v string) (*CloudWorkloadSecurityAgentPolicyRuleStatus, error) {
	ev := CloudWorkloadSecurityAgentPolicyRuleStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CloudWorkloadSecurityAgentPolicyRuleStatus: valid values are %v", v, allowedCloudWorkloadSecurityAgentPolicyRuleStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CloudWorkloadSecurityAgentPolicyRuleStatus) IsValid() bool {
	for _, existing := range allowedCloudWorkloadSecurityAgentPolicyRuleStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CloudWorkloadSecurityAgentPolicyRuleStatus value.
func (v CloudWorkloadSecurityAgentPolicyRuleStatus) Ptr() *CloudWorkloadSecurityAgentPolicyRuleStatus {
	return &v
}
