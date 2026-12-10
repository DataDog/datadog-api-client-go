// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionBatchRequestType The batch hygiene action request resource type. The value is always `batch_rule_hygiene_action_request`.
type SecurityMonitoringRuleHygieneActionBatchRequestType string

// List of SecurityMonitoringRuleHygieneActionBatchRequestType.
const (
	SECURITYMONITORINGRULEHYGIENEACTIONBATCHREQUESTTYPE_BATCH_RULE_HYGIENE_ACTION_REQUEST SecurityMonitoringRuleHygieneActionBatchRequestType = "batch_rule_hygiene_action_request"
)

var allowedSecurityMonitoringRuleHygieneActionBatchRequestTypeEnumValues = []SecurityMonitoringRuleHygieneActionBatchRequestType{
	SECURITYMONITORINGRULEHYGIENEACTIONBATCHREQUESTTYPE_BATCH_RULE_HYGIENE_ACTION_REQUEST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityMonitoringRuleHygieneActionBatchRequestType) GetAllowedValues() []SecurityMonitoringRuleHygieneActionBatchRequestType {
	return allowedSecurityMonitoringRuleHygieneActionBatchRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityMonitoringRuleHygieneActionBatchRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityMonitoringRuleHygieneActionBatchRequestType(value)
	return nil
}

// NewSecurityMonitoringRuleHygieneActionBatchRequestTypeFromValue returns a pointer to a valid SecurityMonitoringRuleHygieneActionBatchRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityMonitoringRuleHygieneActionBatchRequestTypeFromValue(v string) (*SecurityMonitoringRuleHygieneActionBatchRequestType, error) {
	ev := SecurityMonitoringRuleHygieneActionBatchRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityMonitoringRuleHygieneActionBatchRequestType: valid values are %v", v, allowedSecurityMonitoringRuleHygieneActionBatchRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityMonitoringRuleHygieneActionBatchRequestType) IsValid() bool {
	for _, existing := range allowedSecurityMonitoringRuleHygieneActionBatchRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityMonitoringRuleHygieneActionBatchRequestType value.
func (v SecurityMonitoringRuleHygieneActionBatchRequestType) Ptr() *SecurityMonitoringRuleHygieneActionBatchRequestType {
	return &v
}
