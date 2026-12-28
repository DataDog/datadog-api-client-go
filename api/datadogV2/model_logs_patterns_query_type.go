// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternsQueryType Type of the logs patterns query resource.
type LogsPatternsQueryType string

// List of LogsPatternsQueryType.
const (
	LOGSPATTERNSQUERYTYPE_LOGS_PATTERNS_QUERY LogsPatternsQueryType = "logs_patterns_query"
)

var allowedLogsPatternsQueryTypeEnumValues = []LogsPatternsQueryType{
	LOGSPATTERNSQUERYTYPE_LOGS_PATTERNS_QUERY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LogsPatternsQueryType) GetAllowedValues() []LogsPatternsQueryType {
	return allowedLogsPatternsQueryTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LogsPatternsQueryType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LogsPatternsQueryType(value)
	return nil
}

// NewLogsPatternsQueryTypeFromValue returns a pointer to a valid LogsPatternsQueryType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLogsPatternsQueryTypeFromValue(v string) (*LogsPatternsQueryType, error) {
	ev := LogsPatternsQueryType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LogsPatternsQueryType: valid values are %v", v, allowedLogsPatternsQueryTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LogsPatternsQueryType) IsValid() bool {
	for _, existing := range allowedLogsPatternsQueryTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LogsPatternsQueryType value.
func (v LogsPatternsQueryType) Ptr() *LogsPatternsQueryType {
	return &v
}
