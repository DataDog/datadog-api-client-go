// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentRuleActivationsBulkUpdateType Resource type for bulk updating Bits Security Analyst detection rule activations.
type SecurityAgentRuleActivationsBulkUpdateType string

// List of SecurityAgentRuleActivationsBulkUpdateType.
const (
	SECURITYAGENTRULEACTIVATIONSBULKUPDATETYPE_RULE_ACTIVATIONS_BULK_UPDATE SecurityAgentRuleActivationsBulkUpdateType = "rule_activations_bulk_update"
)

var allowedSecurityAgentRuleActivationsBulkUpdateTypeEnumValues = []SecurityAgentRuleActivationsBulkUpdateType{
	SECURITYAGENTRULEACTIVATIONSBULKUPDATETYPE_RULE_ACTIVATIONS_BULK_UPDATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentRuleActivationsBulkUpdateType) GetAllowedValues() []SecurityAgentRuleActivationsBulkUpdateType {
	return allowedSecurityAgentRuleActivationsBulkUpdateTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentRuleActivationsBulkUpdateType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentRuleActivationsBulkUpdateType(value)
	return nil
}

// NewSecurityAgentRuleActivationsBulkUpdateTypeFromValue returns a pointer to a valid SecurityAgentRuleActivationsBulkUpdateType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentRuleActivationsBulkUpdateTypeFromValue(v string) (*SecurityAgentRuleActivationsBulkUpdateType, error) {
	ev := SecurityAgentRuleActivationsBulkUpdateType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentRuleActivationsBulkUpdateType: valid values are %v", v, allowedSecurityAgentRuleActivationsBulkUpdateTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentRuleActivationsBulkUpdateType) IsValid() bool {
	for _, existing := range allowedSecurityAgentRuleActivationsBulkUpdateTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentRuleActivationsBulkUpdateType value.
func (v SecurityAgentRuleActivationsBulkUpdateType) Ptr() *SecurityAgentRuleActivationsBulkUpdateType {
	return &v
}
