// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumTargetSankeyQueryMode Display or operating mode.
type RumTargetSankeyQueryMode string

// List of RumTargetSankeyQueryMode.
const (
	RUMTARGETSANKEYQUERYMODE_TARGET RumTargetSankeyQueryMode = "target"
)

var allowedRumTargetSankeyQueryModeEnumValues = []RumTargetSankeyQueryMode{
	RUMTARGETSANKEYQUERYMODE_TARGET,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RumTargetSankeyQueryMode) GetAllowedValues() []RumTargetSankeyQueryMode {
	return allowedRumTargetSankeyQueryModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RumTargetSankeyQueryMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RumTargetSankeyQueryMode(value)
	return nil
}

// NewRumTargetSankeyQueryModeFromValue returns a pointer to a valid RumTargetSankeyQueryMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRumTargetSankeyQueryModeFromValue(v string) (*RumTargetSankeyQueryMode, error) {
	ev := RumTargetSankeyQueryMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RumTargetSankeyQueryMode: valid values are %v", v, allowedRumTargetSankeyQueryModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RumTargetSankeyQueryMode) IsValid() bool {
	for _, existing := range allowedRumTargetSankeyQueryModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RumTargetSankeyQueryMode value.
func (v RumTargetSankeyQueryMode) Ptr() *RumTargetSankeyQueryMode {
	return &v
}
