// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMGeoIPProcessingType The resource type. The value must be `rum_geoip_processing`.
type RUMGeoIPProcessingType string

// List of RUMGeoIPProcessingType.
const (
	RUMGEOIPPROCESSINGTYPE_RUM_GEOIP_PROCESSING RUMGeoIPProcessingType = "rum_geoip_processing"
)

var allowedRUMGeoIPProcessingTypeEnumValues = []RUMGeoIPProcessingType{
	RUMGEOIPPROCESSINGTYPE_RUM_GEOIP_PROCESSING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RUMGeoIPProcessingType) GetAllowedValues() []RUMGeoIPProcessingType {
	return allowedRUMGeoIPProcessingTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RUMGeoIPProcessingType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RUMGeoIPProcessingType(value)
	return nil
}

// NewRUMGeoIPProcessingTypeFromValue returns a pointer to a valid RUMGeoIPProcessingType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRUMGeoIPProcessingTypeFromValue(v string) (*RUMGeoIPProcessingType, error) {
	ev := RUMGeoIPProcessingType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RUMGeoIPProcessingType: valid values are %v", v, allowedRUMGeoIPProcessingTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RUMGeoIPProcessingType) IsValid() bool {
	for _, existing := range allowedRUMGeoIPProcessingTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RUMGeoIPProcessingType value.
func (v RUMGeoIPProcessingType) Ptr() *RUMGeoIPProcessingType {
	return &v
}
