// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceType Resource type for Bits Security Analyst guidance.
type SecurityAgentGuidanceType string

// List of SecurityAgentGuidanceType.
const (
	SECURITYAGENTGUIDANCETYPE_GUIDANCE SecurityAgentGuidanceType = "guidance"
)

var allowedSecurityAgentGuidanceTypeEnumValues = []SecurityAgentGuidanceType{
	SECURITYAGENTGUIDANCETYPE_GUIDANCE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGuidanceType) GetAllowedValues() []SecurityAgentGuidanceType {
	return allowedSecurityAgentGuidanceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGuidanceType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGuidanceType(value)
	return nil
}

// NewSecurityAgentGuidanceTypeFromValue returns a pointer to a valid SecurityAgentGuidanceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGuidanceTypeFromValue(v string) (*SecurityAgentGuidanceType, error) {
	ev := SecurityAgentGuidanceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGuidanceType: valid values are %v", v, allowedSecurityAgentGuidanceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGuidanceType) IsValid() bool {
	for _, existing := range allowedSecurityAgentGuidanceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGuidanceType value.
func (v SecurityAgentGuidanceType) Ptr() *SecurityAgentGuidanceType {
	return &v
}
