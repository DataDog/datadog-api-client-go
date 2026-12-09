// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeVersionType Resource type for a Bits Security Analyst global knowledge version.
type SecurityAgentGlobalKnowledgeVersionType string

// List of SecurityAgentGlobalKnowledgeVersionType.
const (
	SECURITYAGENTGLOBALKNOWLEDGEVERSIONTYPE_GLOBAL_KNOWLEDGE_VERSION SecurityAgentGlobalKnowledgeVersionType = "global_knowledge_version"
)

var allowedSecurityAgentGlobalKnowledgeVersionTypeEnumValues = []SecurityAgentGlobalKnowledgeVersionType{
	SECURITYAGENTGLOBALKNOWLEDGEVERSIONTYPE_GLOBAL_KNOWLEDGE_VERSION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGlobalKnowledgeVersionType) GetAllowedValues() []SecurityAgentGlobalKnowledgeVersionType {
	return allowedSecurityAgentGlobalKnowledgeVersionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGlobalKnowledgeVersionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGlobalKnowledgeVersionType(value)
	return nil
}

// NewSecurityAgentGlobalKnowledgeVersionTypeFromValue returns a pointer to a valid SecurityAgentGlobalKnowledgeVersionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGlobalKnowledgeVersionTypeFromValue(v string) (*SecurityAgentGlobalKnowledgeVersionType, error) {
	ev := SecurityAgentGlobalKnowledgeVersionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGlobalKnowledgeVersionType: valid values are %v", v, allowedSecurityAgentGlobalKnowledgeVersionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGlobalKnowledgeVersionType) IsValid() bool {
	for _, existing := range allowedSecurityAgentGlobalKnowledgeVersionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGlobalKnowledgeVersionType value.
func (v SecurityAgentGlobalKnowledgeVersionType) Ptr() *SecurityAgentGlobalKnowledgeVersionType {
	return &v
}
