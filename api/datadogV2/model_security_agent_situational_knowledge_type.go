// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeType Type of the situational knowledge entry resource.
type SecurityAgentSituationalKnowledgeType string

// List of SecurityAgentSituationalKnowledgeType.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGETYPE_BITS_AI_ANALYST_SITUATIONAL_KNOWLEDGE SecurityAgentSituationalKnowledgeType = "bits-ai-analyst-situational-knowledge"
)

var allowedSecurityAgentSituationalKnowledgeTypeEnumValues = []SecurityAgentSituationalKnowledgeType{
	SECURITYAGENTSITUATIONALKNOWLEDGETYPE_BITS_AI_ANALYST_SITUATIONAL_KNOWLEDGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeType) GetAllowedValues() []SecurityAgentSituationalKnowledgeType {
	return allowedSecurityAgentSituationalKnowledgeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeType(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeTypeFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeTypeFromValue(v string) (*SecurityAgentSituationalKnowledgeType, error) {
	ev := SecurityAgentSituationalKnowledgeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeType: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeType value.
func (v SecurityAgentSituationalKnowledgeType) Ptr() *SecurityAgentSituationalKnowledgeType {
	return &v
}
