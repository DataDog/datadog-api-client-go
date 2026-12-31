// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// PointPlotProjectionDimensionsItemDimension Point Plot Projection Dimensions Item Dimension.
type PointPlotProjectionDimensionsItemDimension string

// List of PointPlotProjectionDimensionsItemDimension.
const (
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_GROUP  PointPlotProjectionDimensionsItemDimension = "group"
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_TIME   PointPlotProjectionDimensionsItemDimension = "time"
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_Y      PointPlotProjectionDimensionsItemDimension = "y"
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_RADIUS PointPlotProjectionDimensionsItemDimension = "radius"
)

var allowedPointPlotProjectionDimensionsItemDimensionEnumValues = []PointPlotProjectionDimensionsItemDimension{
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_GROUP,
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_TIME,
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_Y,
	POINTPLOTPROJECTIONDIMENSIONSITEMDIMENSION_RADIUS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *PointPlotProjectionDimensionsItemDimension) GetAllowedValues() []PointPlotProjectionDimensionsItemDimension {
	return allowedPointPlotProjectionDimensionsItemDimensionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *PointPlotProjectionDimensionsItemDimension) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = PointPlotProjectionDimensionsItemDimension(value)
	return nil
}

// NewPointPlotProjectionDimensionsItemDimensionFromValue returns a pointer to a valid PointPlotProjectionDimensionsItemDimension
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewPointPlotProjectionDimensionsItemDimensionFromValue(v string) (*PointPlotProjectionDimensionsItemDimension, error) {
	ev := PointPlotProjectionDimensionsItemDimension(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for PointPlotProjectionDimensionsItemDimension: valid values are %v", v, allowedPointPlotProjectionDimensionsItemDimensionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v PointPlotProjectionDimensionsItemDimension) IsValid() bool {
	for _, existing := range allowedPointPlotProjectionDimensionsItemDimensionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PointPlotProjectionDimensionsItemDimension value.
func (v PointPlotProjectionDimensionsItemDimension) Ptr() *PointPlotProjectionDimensionsItemDimension {
	return &v
}
