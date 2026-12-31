// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQueryCountingMethod Between Mode Query Counting Method.
type BetweenModeQueryCountingMethod string

// List of BetweenModeQueryCountingMethod.
const (
	BETWEENMODEQUERYCOUNTINGMETHOD_UNIQUES BetweenModeQueryCountingMethod = "uniques"
	BETWEENMODEQUERYCOUNTINGMETHOD_TOTALS  BetweenModeQueryCountingMethod = "totals"
)

var allowedBetweenModeQueryCountingMethodEnumValues = []BetweenModeQueryCountingMethod{
	BETWEENMODEQUERYCOUNTINGMETHOD_UNIQUES,
	BETWEENMODEQUERYCOUNTINGMETHOD_TOTALS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BetweenModeQueryCountingMethod) GetAllowedValues() []BetweenModeQueryCountingMethod {
	return allowedBetweenModeQueryCountingMethodEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BetweenModeQueryCountingMethod) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BetweenModeQueryCountingMethod(value)
	return nil
}

// NewBetweenModeQueryCountingMethodFromValue returns a pointer to a valid BetweenModeQueryCountingMethod
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBetweenModeQueryCountingMethodFromValue(v string) (*BetweenModeQueryCountingMethod, error) {
	ev := BetweenModeQueryCountingMethod(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BetweenModeQueryCountingMethod: valid values are %v", v, allowedBetweenModeQueryCountingMethodEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BetweenModeQueryCountingMethod) IsValid() bool {
	for _, existing := range allowedBetweenModeQueryCountingMethodEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BetweenModeQueryCountingMethod value.
func (v BetweenModeQueryCountingMethod) Ptr() *BetweenModeQueryCountingMethod {
	return &v
}
