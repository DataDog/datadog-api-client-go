// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// PatternListStreamDataSource Data source for pattern-clustered list stream queries.
type PatternListStreamDataSource string

// List of PatternListStreamDataSource.
const (
	PATTERNLISTSTREAMDATASOURCE_EVENT_PATTERN_STREAM            PatternListStreamDataSource = "event_pattern_stream"
	PATTERNLISTSTREAMDATASOURCE_SECURITY_RUNTIME_PATTERN_STREAM PatternListStreamDataSource = "security_runtime_pattern_stream"
)

var allowedPatternListStreamDataSourceEnumValues = []PatternListStreamDataSource{
	PATTERNLISTSTREAMDATASOURCE_EVENT_PATTERN_STREAM,
	PATTERNLISTSTREAMDATASOURCE_SECURITY_RUNTIME_PATTERN_STREAM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *PatternListStreamDataSource) GetAllowedValues() []PatternListStreamDataSource {
	return allowedPatternListStreamDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *PatternListStreamDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = PatternListStreamDataSource(value)
	return nil
}

// NewPatternListStreamDataSourceFromValue returns a pointer to a valid PatternListStreamDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewPatternListStreamDataSourceFromValue(v string) (*PatternListStreamDataSource, error) {
	ev := PatternListStreamDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for PatternListStreamDataSource: valid values are %v", v, allowedPatternListStreamDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v PatternListStreamDataSource) IsValid() bool {
	for _, existing := range allowedPatternListStreamDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PatternListStreamDataSource value.
func (v PatternListStreamDataSource) Ptr() *PatternListStreamDataSource {
	return &v
}
