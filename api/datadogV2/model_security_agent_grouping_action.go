// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGroupingAction Action taken when a signal matches a grouping strategy.
type SecurityAgentGroupingAction string

// List of SecurityAgentGroupingAction.
const (
	SECURITYAGENTGROUPINGACTION_DEDUPE SecurityAgentGroupingAction = "dedupe"
)

var allowedSecurityAgentGroupingActionEnumValues = []SecurityAgentGroupingAction{
	SECURITYAGENTGROUPINGACTION_DEDUPE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGroupingAction) GetAllowedValues() []SecurityAgentGroupingAction {
	return allowedSecurityAgentGroupingActionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGroupingAction) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGroupingAction(value)
	return nil
}

// NewSecurityAgentGroupingActionFromValue returns a pointer to a valid SecurityAgentGroupingAction
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGroupingActionFromValue(v string) (*SecurityAgentGroupingAction, error) {
	ev := SecurityAgentGroupingAction(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGroupingAction: valid values are %v", v, allowedSecurityAgentGroupingActionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGroupingAction) IsValid() bool {
	for _, existing := range allowedSecurityAgentGroupingActionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGroupingAction value.
func (v SecurityAgentGroupingAction) Ptr() *SecurityAgentGroupingAction {
	return &v
}
