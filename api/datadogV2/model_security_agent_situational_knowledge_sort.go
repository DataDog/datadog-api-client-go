// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeSort A sort field, prefixed with `-` for descending.
type SecurityAgentSituationalKnowledgeSort string

// List of SecurityAgentSituationalKnowledgeSort.
const (
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_MODIFIED_AT_ASCENDING      SecurityAgentSituationalKnowledgeSort = "modified_at"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_MODIFIED_AT_DESCENDING     SecurityAgentSituationalKnowledgeSort = "-modified_at"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_EXPIRATION_TIME_ASCENDING  SecurityAgentSituationalKnowledgeSort = "expiration_time"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_EXPIRATION_TIME_DESCENDING SecurityAgentSituationalKnowledgeSort = "-expiration_time"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_STATUS_ASCENDING           SecurityAgentSituationalKnowledgeSort = "status"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_STATUS_DESCENDING          SecurityAgentSituationalKnowledgeSort = "-status"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_AUTHOR_UUID_ASCENDING      SecurityAgentSituationalKnowledgeSort = "author_uuid"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_AUTHOR_UUID_DESCENDING     SecurityAgentSituationalKnowledgeSort = "-author_uuid"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_TITLE_ASCENDING            SecurityAgentSituationalKnowledgeSort = "title"
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_TITLE_DESCENDING           SecurityAgentSituationalKnowledgeSort = "-title"
)

var allowedSecurityAgentSituationalKnowledgeSortEnumValues = []SecurityAgentSituationalKnowledgeSort{
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_MODIFIED_AT_ASCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_MODIFIED_AT_DESCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_EXPIRATION_TIME_ASCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_EXPIRATION_TIME_DESCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_STATUS_ASCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_STATUS_DESCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_AUTHOR_UUID_ASCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_AUTHOR_UUID_DESCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_TITLE_ASCENDING,
	SECURITYAGENTSITUATIONALKNOWLEDGESORT_TITLE_DESCENDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SecurityAgentSituationalKnowledgeSort) GetAllowedValues() []SecurityAgentSituationalKnowledgeSort {
	return allowedSecurityAgentSituationalKnowledgeSortEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SecurityAgentSituationalKnowledgeSort) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SecurityAgentSituationalKnowledgeSort(value)
	return nil
}

// NewSecurityAgentSituationalKnowledgeSortFromValue returns a pointer to a valid SecurityAgentSituationalKnowledgeSort
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSecurityAgentSituationalKnowledgeSortFromValue(v string) (*SecurityAgentSituationalKnowledgeSort, error) {
	ev := SecurityAgentSituationalKnowledgeSort(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SecurityAgentSituationalKnowledgeSort: valid values are %v", v, allowedSecurityAgentSituationalKnowledgeSortEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SecurityAgentSituationalKnowledgeSort) IsValid() bool {
	for _, existing := range allowedSecurityAgentSituationalKnowledgeSortEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SecurityAgentSituationalKnowledgeSort value.
func (v SecurityAgentSituationalKnowledgeSort) Ptr() *SecurityAgentSituationalKnowledgeSort {
	return &v
}
