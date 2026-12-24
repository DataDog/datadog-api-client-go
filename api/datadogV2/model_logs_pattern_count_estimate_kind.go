// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LogsPatternCountEstimateKind How to read an estimated count: `exact` when the count is exact, `approximate` when it
// is about `value`, and `less_than` when it is below `value`.
type LogsPatternCountEstimateKind string

// List of LogsPatternCountEstimateKind.
const (
	LOGSPATTERNCOUNTESTIMATEKIND_EXACT       LogsPatternCountEstimateKind = "exact"
	LOGSPATTERNCOUNTESTIMATEKIND_APPROXIMATE LogsPatternCountEstimateKind = "approximate"
	LOGSPATTERNCOUNTESTIMATEKIND_LESS_THAN   LogsPatternCountEstimateKind = "less_than"
)

var allowedLogsPatternCountEstimateKindEnumValues = []LogsPatternCountEstimateKind{
	LOGSPATTERNCOUNTESTIMATEKIND_EXACT,
	LOGSPATTERNCOUNTESTIMATEKIND_APPROXIMATE,
	LOGSPATTERNCOUNTESTIMATEKIND_LESS_THAN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LogsPatternCountEstimateKind) GetAllowedValues() []LogsPatternCountEstimateKind {
	return allowedLogsPatternCountEstimateKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LogsPatternCountEstimateKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LogsPatternCountEstimateKind(value)
	return nil
}

// NewLogsPatternCountEstimateKindFromValue returns a pointer to a valid LogsPatternCountEstimateKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLogsPatternCountEstimateKindFromValue(v string) (*LogsPatternCountEstimateKind, error) {
	ev := LogsPatternCountEstimateKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LogsPatternCountEstimateKind: valid values are %v", v, allowedLogsPatternCountEstimateKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LogsPatternCountEstimateKind) IsValid() bool {
	for _, existing := range allowedLogsPatternCountEstimateKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LogsPatternCountEstimateKind value.
func (v LogsPatternCountEstimateKind) Ptr() *LogsPatternCountEstimateKind {
	return &v
}
