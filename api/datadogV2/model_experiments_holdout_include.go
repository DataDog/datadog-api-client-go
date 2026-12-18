// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutInclude Related configuration to include in the holdout response.
type ExperimentsHoldoutInclude string

// List of ExperimentsHoldoutInclude.
const (
	EXPERIMENTSHOLDOUTINCLUDE_CONFIGURATION ExperimentsHoldoutInclude = "configuration"
)

var allowedExperimentsHoldoutIncludeEnumValues = []ExperimentsHoldoutInclude{
	EXPERIMENTSHOLDOUTINCLUDE_CONFIGURATION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ExperimentsHoldoutInclude) GetAllowedValues() []ExperimentsHoldoutInclude {
	return allowedExperimentsHoldoutIncludeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ExperimentsHoldoutInclude) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ExperimentsHoldoutInclude(value)
	return nil
}

// NewExperimentsHoldoutIncludeFromValue returns a pointer to a valid ExperimentsHoldoutInclude
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewExperimentsHoldoutIncludeFromValue(v string) (*ExperimentsHoldoutInclude, error) {
	ev := ExperimentsHoldoutInclude(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ExperimentsHoldoutInclude: valid values are %v", v, allowedExperimentsHoldoutIncludeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ExperimentsHoldoutInclude) IsValid() bool {
	for _, existing := range allowedExperimentsHoldoutIncludeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ExperimentsHoldoutInclude value.
func (v ExperimentsHoldoutInclude) Ptr() *ExperimentsHoldoutInclude {
	return &v
}
