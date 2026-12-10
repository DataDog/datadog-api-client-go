// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeGroupBy A field to group entry counts by.
type SecurityAgentSituationalKnowledgeGroupBy string

// List of SecurityAgentSituationalKnowledgeGroupBy.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_STATUS      SecurityAgentSituationalKnowledgeGroupBy = "status"
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_EXPIRED     SecurityAgentSituationalKnowledgeGroupBy = "expired"
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_AUTHOR_UUID SecurityAgentSituationalKnowledgeGroupBy = "author_uuid"
)

var allowedSecurityAgentSituationalKnowledgeGroupByEnumValues = []SecurityAgentSituationalKnowledgeGroupBy{
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_STATUS,
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_EXPIRED,
	SECURITYAGENTSITUATIONALKNOWLEDGEGROUPBY_AUTHOR_UUID,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeGroupBy) GetAllowedValues() []SecurityAgentSituationalKnowledgeGroupBy {
	return allowedSecurityAgentSituationalKnowledgeGroupByEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeGroupBy) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeGroupBy(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeGroupByFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeGroupBy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeGroupByFromValue(v string) (*SecurityAgentSituationalKnowledgeGroupBy, error) {
	ev := SecurityAgentSituationalKnowledgeGroupBy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeGroupBy: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeGroupByEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeGroupBy) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeGroupByEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeGroupBy value.
func (v SecurityAgentSituationalKnowledgeGroupBy) Ptr() *SecurityAgentSituationalKnowledgeGroupBy {
	return &v
}
