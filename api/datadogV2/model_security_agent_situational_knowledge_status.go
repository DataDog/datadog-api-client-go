// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeStatus The status of an entry. Bits Security Analyst reads `enabled` entries only. `pending_approval` marks an entry
// Bits Security Analyst suggested, which waits for review. `deleted` is only returned by the delete endpoint.
type SecurityAgentSituationalKnowledgeStatus string

// List of SecurityAgentSituationalKnowledgeStatus.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_PENDING_APPROVAL SecurityAgentSituationalKnowledgeStatus = "pending_approval"
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED          SecurityAgentSituationalKnowledgeStatus = "enabled"
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_DISABLED         SecurityAgentSituationalKnowledgeStatus = "disabled"
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_DELETED          SecurityAgentSituationalKnowledgeStatus = "deleted"
)

var allowedSecurityAgentSituationalKnowledgeStatusEnumValues = []SecurityAgentSituationalKnowledgeStatus{
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_PENDING_APPROVAL,
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_ENABLED,
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_DISABLED,
	SECURITYAGENTSITUATIONALKNOWLEDGESTATUS_DELETED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeStatus) GetAllowedValues() []SecurityAgentSituationalKnowledgeStatus {
	return allowedSecurityAgentSituationalKnowledgeStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeStatus(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeStatusFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeStatusFromValue(v string) (*SecurityAgentSituationalKnowledgeStatus, error) {
	ev := SecurityAgentSituationalKnowledgeStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeStatus: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeStatus) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeStatus value.
func (v SecurityAgentSituationalKnowledgeStatus) Ptr() *SecurityAgentSituationalKnowledgeStatus {
	return &v
}
