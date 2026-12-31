// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScatterplotProjectionDimensionsItemDimensionGroup Scatterplot Projection Dimensions Item Dimension Group.
type ScatterplotProjectionDimensionsItemDimensionGroup string

// List of ScatterplotProjectionDimensionsItemDimensionGroup.
const (
	SCATTERPLOTPROJECTIONDIMENSIONSITEMDIMENSIONGROUP_GROUP ScatterplotProjectionDimensionsItemDimensionGroup = "group"
)

var allowedScatterplotProjectionDimensionsItemDimensionGroupEnumValues = []ScatterplotProjectionDimensionsItemDimensionGroup{
	SCATTERPLOTPROJECTIONDIMENSIONSITEMDIMENSIONGROUP_GROUP,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ScatterplotProjectionDimensionsItemDimensionGroup) GetAllowedValues() []ScatterplotProjectionDimensionsItemDimensionGroup {
	return allowedScatterplotProjectionDimensionsItemDimensionGroupEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ScatterplotProjectionDimensionsItemDimensionGroup) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ScatterplotProjectionDimensionsItemDimensionGroup(value)
	return nil
}

// NewScatterplotProjectionDimensionsItemDimensionGroupFromValue returns a pointer to a valid ScatterplotProjectionDimensionsItemDimensionGroup
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewScatterplotProjectionDimensionsItemDimensionGroupFromValue(v string) (*ScatterplotProjectionDimensionsItemDimensionGroup, error) {
	ev := ScatterplotProjectionDimensionsItemDimensionGroup(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ScatterplotProjectionDimensionsItemDimensionGroup: valid values are %v", v, allowedScatterplotProjectionDimensionsItemDimensionGroupEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ScatterplotProjectionDimensionsItemDimensionGroup) IsValid() bool {
	for _, existing := range allowedScatterplotProjectionDimensionsItemDimensionGroupEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ScatterplotProjectionDimensionsItemDimensionGroup value.
func (v ScatterplotProjectionDimensionsItemDimensionGroup) Ptr() *ScatterplotProjectionDimensionsItemDimensionGroup {
	return &v
}
