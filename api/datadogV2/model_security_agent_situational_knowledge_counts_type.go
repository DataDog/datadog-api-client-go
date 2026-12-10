// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCountsType Type of the situational knowledge counts resource.
type SecurityAgentSituationalKnowledgeCountsType string

// List of SecurityAgentSituationalKnowledgeCountsType.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGECOUNTSTYPE_BITS_AI_ANALYST_SITUATIONAL_KNOWLEDGE_COUNTS SecurityAgentSituationalKnowledgeCountsType = "bits-ai-analyst-situational-knowledge-counts"
)

var allowedSecurityAgentSituationalKnowledgeCountsTypeEnumValues = []SecurityAgentSituationalKnowledgeCountsType{
	SECURITYAGENTSITUATIONALKNOWLEDGECOUNTSTYPE_BITS_AI_ANALYST_SITUATIONAL_KNOWLEDGE_COUNTS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeCountsType) GetAllowedValues() []SecurityAgentSituationalKnowledgeCountsType {
	return allowedSecurityAgentSituationalKnowledgeCountsTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeCountsType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeCountsType(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeCountsTypeFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeCountsType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeCountsTypeFromValue(v string) (*SecurityAgentSituationalKnowledgeCountsType, error) {
	ev := SecurityAgentSituationalKnowledgeCountsType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeCountsType: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeCountsTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeCountsType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeCountsTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeCountsType value.
func (v SecurityAgentSituationalKnowledgeCountsType) Ptr() *SecurityAgentSituationalKnowledgeCountsType {
	return &v
}
