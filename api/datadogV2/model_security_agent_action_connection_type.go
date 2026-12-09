// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentActionConnectionType Resource type for an external tool action connection binding.
type SecurityAgentActionConnectionType string

// List of SecurityAgentActionConnectionType.
const (
	SECURITYAGENTACTIONCONNECTIONTYPE_ACTION_CONNECTION_BINDING SecurityAgentActionConnectionType = "action_connection_binding"
)

var allowedSecurityAgentActionConnectionTypeEnumValues = []SecurityAgentActionConnectionType{
	SECURITYAGENTACTIONCONNECTIONTYPE_ACTION_CONNECTION_BINDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentActionConnectionType) GetAllowedValues() []SecurityAgentActionConnectionType {
	return allowedSecurityAgentActionConnectionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentActionConnectionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentActionConnectionType(value)
	return nil
}

// NewSecurityAgentActionConnectionTypeFromValue returns a pointer to a valid SecurityAgentActionConnectionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentActionConnectionTypeFromValue(v string) (*SecurityAgentActionConnectionType, error) {
	ev := SecurityAgentActionConnectionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentActionConnectionType: valid values are %v", v, allowedSecurityAgentActionConnectionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentActionConnectionType) IsValid() bool {
	for _, existing := range allowedSecurityAgentActionConnectionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentActionConnectionType value.
func (v SecurityAgentActionConnectionType) Ptr() *SecurityAgentActionConnectionType {
	return &v
}
