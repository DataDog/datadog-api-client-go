// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGlobalKnowledgeType Type of the global knowledge resource.
type SecurityAgentGlobalKnowledgeType string

// List of SecurityAgentGlobalKnowledgeType.
const (
	SECURITYAGENTGLOBALKNOWLEDGETYPE_BITS_AI_ANALYST_GLOBAL_KNOWLEDGE SecurityAgentGlobalKnowledgeType = "bits-ai-analyst-global-knowledge"
)

var allowedSecurityAgentGlobalKnowledgeTypeEnumValues = []SecurityAgentGlobalKnowledgeType{
	SECURITYAGENTGLOBALKNOWLEDGETYPE_BITS_AI_ANALYST_GLOBAL_KNOWLEDGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentGlobalKnowledgeType) GetAllowedValues() []SecurityAgentGlobalKnowledgeType {
	return allowedSecurityAgentGlobalKnowledgeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentGlobalKnowledgeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentGlobalKnowledgeType(value)
	return nil
}

// NewSecurityAgentGlobalKnowledgeTypeFromValue returns a pointer to a valid SecurityAgentGlobalKnowledgeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentGlobalKnowledgeTypeFromValue(v string) (*SecurityAgentGlobalKnowledgeType, error) {
	ev := SecurityAgentGlobalKnowledgeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentGlobalKnowledgeType: valid values are %v", v, allowedSecurityAgentGlobalKnowledgeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentGlobalKnowledgeType) IsValid() bool {
	for _, existing := range allowedSecurityAgentGlobalKnowledgeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentGlobalKnowledgeType value.
func (v SecurityAgentGlobalKnowledgeType) Ptr() *SecurityAgentGlobalKnowledgeType {
	return &v
}
