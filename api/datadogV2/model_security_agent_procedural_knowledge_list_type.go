// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentProceduralKnowledgeListType Type of the procedural knowledge list resource.
type SecurityAgentProceduralKnowledgeListType string

// List of SecurityAgentProceduralKnowledgeListType.
const (
	SECURITYAGENTPROCEDURALKNOWLEDGELISTTYPE_BITS_AI_ANALYST_PROCEDURAL_KNOWLEDGE_LIST SecurityAgentProceduralKnowledgeListType = "bits-ai-analyst-procedural-knowledge-list"
)

var allowedSecurityAgentProceduralKnowledgeListTypeEnumValues = []SecurityAgentProceduralKnowledgeListType{
	SECURITYAGENTPROCEDURALKNOWLEDGELISTTYPE_BITS_AI_ANALYST_PROCEDURAL_KNOWLEDGE_LIST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentProceduralKnowledgeListType) GetAllowedValues() []SecurityAgentProceduralKnowledgeListType {
	return allowedSecurityAgentProceduralKnowledgeListTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentProceduralKnowledgeListType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentProceduralKnowledgeListType(value)
	return nil
}

// NewSecurityAgentProceduralKnowledgeListTypeFromValue returns a pointer to a valid SecurityAgentProceduralKnowledgeListType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentProceduralKnowledgeListTypeFromValue(v string) (*SecurityAgentProceduralKnowledgeListType, error) {
	ev := SecurityAgentProceduralKnowledgeListType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentProceduralKnowledgeListType: valid values are %v", v, allowedSecurityAgentProceduralKnowledgeListTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentProceduralKnowledgeListType) IsValid() bool {
	for _, existing := range allowedSecurityAgentProceduralKnowledgeListTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentProceduralKnowledgeListType value.
func (v SecurityAgentProceduralKnowledgeListType) Ptr() *SecurityAgentProceduralKnowledgeListType {
	return &v
}
