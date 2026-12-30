// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentIntegrationConnectionType Type of the integration connection resource.
type SecurityAgentIntegrationConnectionType string

// List of SecurityAgentIntegrationConnectionType.
const (
	SECURITYAGENTINTEGRATIONCONNECTIONTYPE_INTEGRATION_CONNECTIONS SecurityAgentIntegrationConnectionType = "integration_connections"
)

var allowedSecurityAgentIntegrationConnectionTypeEnumValues = []SecurityAgentIntegrationConnectionType{
	SECURITYAGENTINTEGRATIONCONNECTIONTYPE_INTEGRATION_CONNECTIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentIntegrationConnectionType) GetAllowedValues() []SecurityAgentIntegrationConnectionType {
	return allowedSecurityAgentIntegrationConnectionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentIntegrationConnectionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentIntegrationConnectionType(value)
	return nil
}

// NewSecurityAgentIntegrationConnectionTypeFromValue returns a pointer to a valid SecurityAgentIntegrationConnectionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentIntegrationConnectionTypeFromValue(v string) (*SecurityAgentIntegrationConnectionType, error) {
	ev := SecurityAgentIntegrationConnectionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentIntegrationConnectionType: valid values are %v", v, allowedSecurityAgentIntegrationConnectionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentIntegrationConnectionType) IsValid() bool {
	for _, existing := range allowedSecurityAgentIntegrationConnectionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentIntegrationConnectionType value.
func (v SecurityAgentIntegrationConnectionType) Ptr() *SecurityAgentIntegrationConnectionType {
	return &v
}
