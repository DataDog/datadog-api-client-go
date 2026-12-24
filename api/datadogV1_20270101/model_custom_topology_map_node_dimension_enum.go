// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CustomTopologyMapNodeDimensionEnum Custom Topology Map Node Dimension Enum.
type CustomTopologyMapNodeDimensionEnum string

// List of CustomTopologyMapNodeDimensionEnum.
const (
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_ID       CustomTopologyMapNodeDimensionEnum = "id"
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_TITLE    CustomTopologyMapNodeDimensionEnum = "title"
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_SUBTITLE CustomTopologyMapNodeDimensionEnum = "subtitle"
)

var allowedCustomTopologyMapNodeDimensionEnumEnumValues = []CustomTopologyMapNodeDimensionEnum{
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_ID,
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_TITLE,
	CUSTOMTOPOLOGYMAPNODEDIMENSIONENUM_SUBTITLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CustomTopologyMapNodeDimensionEnum) GetAllowedValues() []CustomTopologyMapNodeDimensionEnum {
	return allowedCustomTopologyMapNodeDimensionEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CustomTopologyMapNodeDimensionEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CustomTopologyMapNodeDimensionEnum(value)
	return nil
}

// NewCustomTopologyMapNodeDimensionEnumFromValue returns a pointer to a valid CustomTopologyMapNodeDimensionEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCustomTopologyMapNodeDimensionEnumFromValue(v string) (*CustomTopologyMapNodeDimensionEnum, error) {
	ev := CustomTopologyMapNodeDimensionEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CustomTopologyMapNodeDimensionEnum: valid values are %v", v, allowedCustomTopologyMapNodeDimensionEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CustomTopologyMapNodeDimensionEnum) IsValid() bool {
	for _, existing := range allowedCustomTopologyMapNodeDimensionEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CustomTopologyMapNodeDimensionEnum value.
func (v CustomTopologyMapNodeDimensionEnum) Ptr() *CustomTopologyMapNodeDimensionEnum {
	return &v
}
