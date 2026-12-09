// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceStatus Status of a guidance entry (`enabled` or `disabled`).
type SecurityAgentGuidanceStatus string

// List of SecurityAgentGuidanceStatus.
const (
	SECURITYAGENTGUIDANCESTATUS_ENABLED  SecurityAgentGuidanceStatus = "enabled"
	SECURITYAGENTGUIDANCESTATUS_DISABLED SecurityAgentGuidanceStatus = "disabled"
)

var allowedSecurityAgentGuidanceStatusEnumValues = []SecurityAgentGuidanceStatus{
	SECURITYAGENTGUIDANCESTATUS_ENABLED,
	SECURITYAGENTGUIDANCESTATUS_DISABLED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGuidanceStatus) GetAllowedValues() []SecurityAgentGuidanceStatus {
	return allowedSecurityAgentGuidanceStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGuidanceStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGuidanceStatus(value)
	return nil
}

// NewSecurityAgentGuidanceStatusFromValue returns a pointer to a valid SecurityAgentGuidanceStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGuidanceStatusFromValue(v string) (*SecurityAgentGuidanceStatus, error) {
	ev := SecurityAgentGuidanceStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGuidanceStatus: valid values are %v", v, allowedSecurityAgentGuidanceStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGuidanceStatus) IsValid() bool {
	for _, existing := range allowedSecurityAgentGuidanceStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGuidanceStatus value.
func (v SecurityAgentGuidanceStatus) Ptr() *SecurityAgentGuidanceStatus {
	return &v
}
