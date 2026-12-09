// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeVersionType Resource type for a Bits Security Analyst situational knowledge version.
type SecurityAgentSituationalKnowledgeVersionType string

// List of SecurityAgentSituationalKnowledgeVersionType.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGEVERSIONTYPE_SITUATIONAL_KNOWLEDGE_VERSION SecurityAgentSituationalKnowledgeVersionType = "situational_knowledge_version"
)

var allowedSecurityAgentSituationalKnowledgeVersionTypeEnumValues = []SecurityAgentSituationalKnowledgeVersionType{
	SECURITYAGENTSITUATIONALKNOWLEDGEVERSIONTYPE_SITUATIONAL_KNOWLEDGE_VERSION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeVersionType) GetAllowedValues() []SecurityAgentSituationalKnowledgeVersionType {
	return allowedSecurityAgentSituationalKnowledgeVersionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeVersionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeVersionType(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeVersionTypeFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeVersionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeVersionTypeFromValue(v string) (*SecurityAgentSituationalKnowledgeVersionType, error) {
	ev := SecurityAgentSituationalKnowledgeVersionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeVersionType: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeVersionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeVersionType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeVersionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeVersionType value.
func (v SecurityAgentSituationalKnowledgeVersionType) Ptr() *SecurityAgentSituationalKnowledgeVersionType {
	return &v
}
