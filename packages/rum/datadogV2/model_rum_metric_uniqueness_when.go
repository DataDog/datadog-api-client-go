// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMMetricUniquenessWhen When to count updatable events. `match` when the event is first seen, or `end` when the event is complete. Sessions and views are updated over time, and each one is counted once.
type RUMMetricUniquenessWhen string

// List of RUMMetricUniquenessWhen.
const (
	RUMMETRICUNIQUENESSWHEN_WHEN_MATCH RUMMetricUniquenessWhen = "match"
	RUMMETRICUNIQUENESSWHEN_WHEN_END   RUMMetricUniquenessWhen = "end"
)

var allowedRUMMetricUniquenessWhenEnumValues = []RUMMetricUniquenessWhen{
	RUMMETRICUNIQUENESSWHEN_WHEN_MATCH,
	RUMMETRICUNIQUENESSWHEN_WHEN_END,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMMetricUniquenessWhen) GetAllowedValues() []RUMMetricUniquenessWhen {
	return allowedRUMMetricUniquenessWhenEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMMetricUniquenessWhen) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMMetricUniquenessWhen(value)
	return nil
}

// NewRUMMetricUniquenessWhenFromValue returns a pointer to a valid RUMMetricUniquenessWhen
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMMetricUniquenessWhenFromValue(v string) (*RUMMetricUniquenessWhen, error) {
	ev := RUMMetricUniquenessWhen(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMMetricUniquenessWhen: valid values are %v", v, allowedRUMMetricUniquenessWhenEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMMetricUniquenessWhen) IsValid() bool {
	for _, existing := range allowedRUMMetricUniquenessWhenEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMMetricUniquenessWhen value.
func (v RUMMetricUniquenessWhen) Ptr() *RUMMetricUniquenessWhen {
	return &v
}
