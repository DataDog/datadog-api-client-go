// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutFilterType Coverage type for a `MANAGED` holdout.
type ExperimentsHoldoutFilterType string

// List of ExperimentsHoldoutFilterType.
const (
	EXPERIMENTSHOLDOUTFILTERTYPE_GLOBAL    ExperimentsHoldoutFilterType = "GLOBAL"
	EXPERIMENTSHOLDOUTFILTERTYPE_SELECTIVE ExperimentsHoldoutFilterType = "SELECTIVE"
)

var allowedExperimentsHoldoutFilterTypeEnumValues = []ExperimentsHoldoutFilterType{
	EXPERIMENTSHOLDOUTFILTERTYPE_GLOBAL,
	EXPERIMENTSHOLDOUTFILTERTYPE_SELECTIVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutFilterType) GetAllowedValues() []ExperimentsHoldoutFilterType {
	return allowedExperimentsHoldoutFilterTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutFilterType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutFilterType(value)
	return nil
}

// NewExperimentsHoldoutFilterTypeFromValue returns a pointer to a valid ExperimentsHoldoutFilterType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutFilterTypeFromValue(v string) (*ExperimentsHoldoutFilterType, error) {
	ev := ExperimentsHoldoutFilterType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutFilterType: valid values are %v", v, allowedExperimentsHoldoutFilterTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutFilterType) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutFilterTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutFilterType value.
func (v ExperimentsHoldoutFilterType) Ptr() *ExperimentsHoldoutFilterType {
	return &v
}
