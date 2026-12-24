// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CustomTopologyMapInlineStringColumnKind String column kind discriminator for custom topology map columns.
type CustomTopologyMapInlineStringColumnKind string

// List of CustomTopologyMapInlineStringColumnKind.
const (
	CUSTOMTOPOLOGYMAPINLINESTRINGCOLUMNKIND_STRING CustomTopologyMapInlineStringColumnKind = "string"
)

var allowedCustomTopologyMapInlineStringColumnKindEnumValues = []CustomTopologyMapInlineStringColumnKind{
	CUSTOMTOPOLOGYMAPINLINESTRINGCOLUMNKIND_STRING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CustomTopologyMapInlineStringColumnKind) GetAllowedValues() []CustomTopologyMapInlineStringColumnKind {
	return allowedCustomTopologyMapInlineStringColumnKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CustomTopologyMapInlineStringColumnKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CustomTopologyMapInlineStringColumnKind(value)
	return nil
}

// NewCustomTopologyMapInlineStringColumnKindFromValue returns a pointer to a valid CustomTopologyMapInlineStringColumnKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCustomTopologyMapInlineStringColumnKindFromValue(v string) (*CustomTopologyMapInlineStringColumnKind, error) {
	ev := CustomTopologyMapInlineStringColumnKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CustomTopologyMapInlineStringColumnKind: valid values are %v", v, allowedCustomTopologyMapInlineStringColumnKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CustomTopologyMapInlineStringColumnKind) IsValid() bool {
	for _, existing := range allowedCustomTopologyMapInlineStringColumnKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CustomTopologyMapInlineStringColumnKind value.
func (v CustomTopologyMapInlineStringColumnKind) Ptr() *CustomTopologyMapInlineStringColumnKind {
	return &v
}
