// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeAuthorType Who saved this version: `bits` when Bits Security Analyst wrote the entry and no person has changed it since,
// otherwise `user`.
type SecurityAgentSituationalKnowledgeAuthorType string

// List of SecurityAgentSituationalKnowledgeAuthorType.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGEAUTHORTYPE_USER SecurityAgentSituationalKnowledgeAuthorType = "user"
	SECURITYAGENTSITUATIONALKNOWLEDGEAUTHORTYPE_BITS SecurityAgentSituationalKnowledgeAuthorType = "bits"
)

var allowedSecurityAgentSituationalKnowledgeAuthorTypeEnumValues = []SecurityAgentSituationalKnowledgeAuthorType{
	SECURITYAGENTSITUATIONALKNOWLEDGEAUTHORTYPE_USER,
	SECURITYAGENTSITUATIONALKNOWLEDGEAUTHORTYPE_BITS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeAuthorType) GetAllowedValues() []SecurityAgentSituationalKnowledgeAuthorType {
	return allowedSecurityAgentSituationalKnowledgeAuthorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeAuthorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeAuthorType(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeAuthorTypeFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeAuthorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeAuthorTypeFromValue(v string) (*SecurityAgentSituationalKnowledgeAuthorType, error) {
	ev := SecurityAgentSituationalKnowledgeAuthorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeAuthorType: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeAuthorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeAuthorType) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeAuthorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeAuthorType value.
func (v SecurityAgentSituationalKnowledgeAuthorType) Ptr() *SecurityAgentSituationalKnowledgeAuthorType {
	return &v
}
