// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TagsExecution Used in legacy event management queries (legacy datadog events product).
// Controls whether search is based on AND or OR
type TagsExecution string

// List of TagsExecution.
const (
	TAGSEXECUTION_AND TagsExecution = "and"
	TAGSEXECUTION_OR  TagsExecution = "or"
)

var allowedTagsExecutionEnumValues = []TagsExecution{
	TAGSEXECUTION_AND,
	TAGSEXECUTION_OR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TagsExecution) GetAllowedValues() []TagsExecution {
	return allowedTagsExecutionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TagsExecution) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TagsExecution(value)
	return nil
}

// NewTagsExecutionFromValue returns a pointer to a valid TagsExecution
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTagsExecutionFromValue(v string) (*TagsExecution, error) {
	ev := TagsExecution(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TagsExecution: valid values are %v", v, allowedTagsExecutionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TagsExecution) IsValid() bool {
	for _, existing := range allowedTagsExecutionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TagsExecution value.
func (v TagsExecution) Ptr() *TagsExecution {
	return &v
}
