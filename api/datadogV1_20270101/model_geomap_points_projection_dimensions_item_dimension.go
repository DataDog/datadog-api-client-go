// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapPointsProjectionDimensionsItemDimension Geomap Points Projection Dimensions Item Dimension.
type GeomapPointsProjectionDimensionsItemDimension string

// List of GeomapPointsProjectionDimensionsItemDimension.
const (
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_COLOR     GeomapPointsProjectionDimensionsItemDimension = "color"
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_LATITUDE  GeomapPointsProjectionDimensionsItemDimension = "latitude"
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_LONGITUDE GeomapPointsProjectionDimensionsItemDimension = "longitude"
)

var allowedGeomapPointsProjectionDimensionsItemDimensionEnumValues = []GeomapPointsProjectionDimensionsItemDimension{
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_COLOR,
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_LATITUDE,
	GEOMAPPOINTSPROJECTIONDIMENSIONSITEMDIMENSION_LONGITUDE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GeomapPointsProjectionDimensionsItemDimension) GetAllowedValues() []GeomapPointsProjectionDimensionsItemDimension {
	return allowedGeomapPointsProjectionDimensionsItemDimensionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GeomapPointsProjectionDimensionsItemDimension) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GeomapPointsProjectionDimensionsItemDimension(value)
	return nil
}

// NewGeomapPointsProjectionDimensionsItemDimensionFromValue returns a pointer to a valid GeomapPointsProjectionDimensionsItemDimension
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGeomapPointsProjectionDimensionsItemDimensionFromValue(v string) (*GeomapPointsProjectionDimensionsItemDimension, error) {
	ev := GeomapPointsProjectionDimensionsItemDimension(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GeomapPointsProjectionDimensionsItemDimension: valid values are %v", v, allowedGeomapPointsProjectionDimensionsItemDimensionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GeomapPointsProjectionDimensionsItemDimension) IsValid() bool {
	for _, existing := range allowedGeomapPointsProjectionDimensionsItemDimensionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GeomapPointsProjectionDimensionsItemDimension value.
func (v GeomapPointsProjectionDimensionsItemDimension) Ptr() *GeomapPointsProjectionDimensionsItemDimension {
	return &v
}
