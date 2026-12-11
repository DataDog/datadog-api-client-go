// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ClaudeComplianceIntegrationAccountBearerTokenAuthType The authentication method type.
type ClaudeComplianceIntegrationAccountBearerTokenAuthType string

// List of ClaudeComplianceIntegrationAccountBearerTokenAuthType.
const (
	CLAUDECOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN ClaudeComplianceIntegrationAccountBearerTokenAuthType = "bearer_token"
)

var allowedClaudeComplianceIntegrationAccountBearerTokenAuthTypeEnumValues = []ClaudeComplianceIntegrationAccountBearerTokenAuthType{
	CLAUDECOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ClaudeComplianceIntegrationAccountBearerTokenAuthType) GetAllowedValues() []ClaudeComplianceIntegrationAccountBearerTokenAuthType {
	return allowedClaudeComplianceIntegrationAccountBearerTokenAuthTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ClaudeComplianceIntegrationAccountBearerTokenAuthType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ClaudeComplianceIntegrationAccountBearerTokenAuthType(value)
	return nil
}

// NewClaudeComplianceIntegrationAccountBearerTokenAuthTypeFromValue returns a pointer to a valid ClaudeComplianceIntegrationAccountBearerTokenAuthType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewClaudeComplianceIntegrationAccountBearerTokenAuthTypeFromValue(v string) (*ClaudeComplianceIntegrationAccountBearerTokenAuthType, error) {
	ev := ClaudeComplianceIntegrationAccountBearerTokenAuthType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ClaudeComplianceIntegrationAccountBearerTokenAuthType: valid values are %v", v, allowedClaudeComplianceIntegrationAccountBearerTokenAuthTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ClaudeComplianceIntegrationAccountBearerTokenAuthType) IsValid() bool {
	for _, existing := range allowedClaudeComplianceIntegrationAccountBearerTokenAuthTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ClaudeComplianceIntegrationAccountBearerTokenAuthType value.
func (v ClaudeComplianceIntegrationAccountBearerTokenAuthType) Ptr() *ClaudeComplianceIntegrationAccountBearerTokenAuthType {
	return &v
}
