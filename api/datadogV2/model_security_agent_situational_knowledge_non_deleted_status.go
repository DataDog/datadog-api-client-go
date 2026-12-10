// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeNonDeletedStatus A status other than `deleted`. To save: a new entry must be `enabled` or `disabled`, and `pending_approval`
// is only accepted when updating an entry that is already pending.
type SecurityAgentSituationalKnowledgeNonDeletedStatus string

// List of SecurityAgentSituationalKnowledgeNonDeletedStatus.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_PENDING_APPROVAL SecurityAgentSituationalKnowledgeNonDeletedStatus = "pending_approval"
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_ENABLED          SecurityAgentSituationalKnowledgeNonDeletedStatus = "enabled"
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_DISABLED         SecurityAgentSituationalKnowledgeNonDeletedStatus = "disabled"
)

var allowedSecurityAgentSituationalKnowledgeNonDeletedStatusEnumValues = []SecurityAgentSituationalKnowledgeNonDeletedStatus{
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_PENDING_APPROVAL,
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_ENABLED,
	SECURITYAGENTSITUATIONALKNOWLEDGENONDELETEDSTATUS_DISABLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeNonDeletedStatus) GetAllowedValues() []SecurityAgentSituationalKnowledgeNonDeletedStatus {
	return allowedSecurityAgentSituationalKnowledgeNonDeletedStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeNonDeletedStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeNonDeletedStatus(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeNonDeletedStatusFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeNonDeletedStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeNonDeletedStatusFromValue(v string) (*SecurityAgentSituationalKnowledgeNonDeletedStatus, error) {
	ev := SecurityAgentSituationalKnowledgeNonDeletedStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeNonDeletedStatus: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeNonDeletedStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeNonDeletedStatus) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeNonDeletedStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeNonDeletedStatus value.
func (v SecurityAgentSituationalKnowledgeNonDeletedStatus) Ptr() *SecurityAgentSituationalKnowledgeNonDeletedStatus {
	return &v
}
