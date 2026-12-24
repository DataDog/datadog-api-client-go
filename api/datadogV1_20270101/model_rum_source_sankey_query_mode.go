// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumSourceSankeyQueryMode Display or operating mode.
type RumSourceSankeyQueryMode string

// List of RumSourceSankeyQueryMode.
const (
	RUMSOURCESANKEYQUERYMODE_SOURCE RumSourceSankeyQueryMode = "source"
)

var allowedRumSourceSankeyQueryModeEnumValues = []RumSourceSankeyQueryMode{
	RUMSOURCESANKEYQUERYMODE_SOURCE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RumSourceSankeyQueryMode) GetAllowedValues() []RumSourceSankeyQueryMode {
	return allowedRumSourceSankeyQueryModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RumSourceSankeyQueryMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RumSourceSankeyQueryMode(value)
	return nil
}

// NewRumSourceSankeyQueryModeFromValue returns a pointer to a valid RumSourceSankeyQueryMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRumSourceSankeyQueryModeFromValue(v string) (*RumSourceSankeyQueryMode, error) {
	ev := RumSourceSankeyQueryMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RumSourceSankeyQueryMode: valid values are %v", v, allowedRumSourceSankeyQueryModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RumSourceSankeyQueryMode) IsValid() bool {
	for _, existing := range allowedRumSourceSankeyQueryModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RumSourceSankeyQueryMode value.
func (v RumSourceSankeyQueryMode) Ptr() *RumSourceSankeyQueryMode {
	return &v
}
