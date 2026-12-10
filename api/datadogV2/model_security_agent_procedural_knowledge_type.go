// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentProceduralKnowledgeType Type of the procedural knowledge entry resource.
type SecurityAgentProceduralKnowledgeType string

// List of SecurityAgentProceduralKnowledgeType.
const (
	SECURITYAGENTPROCEDURALKNOWLEDGETYPE_BITS_AI_ANALYST_PROCEDURAL_KNOWLEDGE SecurityAgentProceduralKnowledgeType = "bits-ai-analyst-procedural-knowledge"
)

var allowedSecurityAgentProceduralKnowledgeTypeEnumValues = []SecurityAgentProceduralKnowledgeType{
	SECURITYAGENTPROCEDURALKNOWLEDGETYPE_BITS_AI_ANALYST_PROCEDURAL_KNOWLEDGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentProceduralKnowledgeType) GetAllowedValues() []SecurityAgentProceduralKnowledgeType {
	return allowedSecurityAgentProceduralKnowledgeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentProceduralKnowledgeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentProceduralKnowledgeType(value)
	return nil
}

// NewSecurityAgentProceduralKnowledgeTypeFromValue returns a pointer to a valid SecurityAgentProceduralKnowledgeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentProceduralKnowledgeTypeFromValue(v string) (*SecurityAgentProceduralKnowledgeType, error) {
	ev := SecurityAgentProceduralKnowledgeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentProceduralKnowledgeType: valid values are %v", v, allowedSecurityAgentProceduralKnowledgeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentProceduralKnowledgeType) IsValid() bool {
	for _, existing := range allowedSecurityAgentProceduralKnowledgeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentProceduralKnowledgeType value.
func (v SecurityAgentProceduralKnowledgeType) Ptr() *SecurityAgentProceduralKnowledgeType {
	return &v
}
