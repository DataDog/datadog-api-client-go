// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGuidanceVersionType Resource type for a Bits Security Analyst guidance version.
type SecurityAgentGuidanceVersionType string

// List of SecurityAgentGuidanceVersionType.
const (
	SECURITYAGENTGUIDANCEVERSIONTYPE_GUIDANCE_VERSION SecurityAgentGuidanceVersionType = "guidance_version"
)

var allowedSecurityAgentGuidanceVersionTypeEnumValues = []SecurityAgentGuidanceVersionType{
	SECURITYAGENTGUIDANCEVERSIONTYPE_GUIDANCE_VERSION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGuidanceVersionType) GetAllowedValues() []SecurityAgentGuidanceVersionType {
	return allowedSecurityAgentGuidanceVersionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGuidanceVersionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGuidanceVersionType(value)
	return nil
}

// NewSecurityAgentGuidanceVersionTypeFromValue returns a pointer to a valid SecurityAgentGuidanceVersionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGuidanceVersionTypeFromValue(v string) (*SecurityAgentGuidanceVersionType, error) {
	ev := SecurityAgentGuidanceVersionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGuidanceVersionType: valid values are %v", v, allowedSecurityAgentGuidanceVersionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGuidanceVersionType) IsValid() bool {
	for _, existing := range allowedSecurityAgentGuidanceVersionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGuidanceVersionType value.
func (v SecurityAgentGuidanceVersionType) Ptr() *SecurityAgentGuidanceVersionType {
	return &v
}
