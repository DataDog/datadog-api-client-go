// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCreateStatus Initial status of a new situational knowledge entry, `enabled` (active during investigations) or `disabled` (paused).
type SecurityAgentSituationalKnowledgeCreateStatus string

// List of SecurityAgentSituationalKnowledgeCreateStatus.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_ENABLED  SecurityAgentSituationalKnowledgeCreateStatus = "enabled"
	SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_DISABLED SecurityAgentSituationalKnowledgeCreateStatus = "disabled"
)

var allowedSecurityAgentSituationalKnowledgeCreateStatusEnumValues = []SecurityAgentSituationalKnowledgeCreateStatus{
	SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_ENABLED,
	SECURITYAGENTSITUATIONALKNOWLEDGECREATESTATUS_DISABLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeCreateStatus) GetAllowedValues() []SecurityAgentSituationalKnowledgeCreateStatus {
	return allowedSecurityAgentSituationalKnowledgeCreateStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeCreateStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeCreateStatus(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeCreateStatusFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeCreateStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeCreateStatusFromValue(v string) (*SecurityAgentSituationalKnowledgeCreateStatus, error) {
	ev := SecurityAgentSituationalKnowledgeCreateStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeCreateStatus: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeCreateStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeCreateStatus) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeCreateStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeCreateStatus value.
func (v SecurityAgentSituationalKnowledgeCreateStatus) Ptr() *SecurityAgentSituationalKnowledgeCreateStatus {
	return &v
}
