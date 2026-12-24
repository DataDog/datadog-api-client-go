// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridGradientConfig - Continuous-gradient color configuration.
//
// `source: 'preset'` means "use the default colors and stop configuration
// of the named palette." `source: 'custom'` materializes the stops in the
// tile-def directly.
type HeatgridGradientConfig struct {
	HeatgridGradientConfigGradient_20270101  *HeatgridGradientConfigGradient
	HeatgridGradientConfigGradient2_20270101 *HeatgridGradientConfigGradient2

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// HeatgridGradientConfigGradient_20270101AsHeatgridGradientConfig is a convenience function that returns HeatgridGradientConfigGradient wrapped in HeatgridGradientConfig.
func HeatgridGradientConfigGradient_20270101AsHeatgridGradientConfig(v *HeatgridGradientConfigGradient) HeatgridGradientConfig {
	return HeatgridGradientConfig{HeatgridGradientConfigGradient_20270101: v}
}

// HeatgridGradientConfigGradient2_20270101AsHeatgridGradientConfig is a convenience function that returns HeatgridGradientConfigGradient2 wrapped in HeatgridGradientConfig.
func HeatgridGradientConfigGradient2_20270101AsHeatgridGradientConfig(v *HeatgridGradientConfigGradient2) HeatgridGradientConfig {
	return HeatgridGradientConfig{HeatgridGradientConfigGradient2_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *HeatgridGradientConfig) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into HeatgridGradientConfigGradient_20270101
	err = datadog.Unmarshal(data, &obj.HeatgridGradientConfigGradient_20270101)
	if err == nil {
		if obj.HeatgridGradientConfigGradient_20270101 != nil && obj.HeatgridGradientConfigGradient_20270101.UnparsedObject == nil {
			jsonHeatgridGradientConfigGradient_20270101, _ := datadog.Marshal(obj.HeatgridGradientConfigGradient_20270101)
			if string(jsonHeatgridGradientConfigGradient_20270101) == "{}" { // empty struct
				obj.HeatgridGradientConfigGradient_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatgridGradientConfigGradient_20270101 = nil
		}
	} else {
		obj.HeatgridGradientConfigGradient_20270101 = nil
	}

	// try to unmarshal data into HeatgridGradientConfigGradient2_20270101
	err = datadog.Unmarshal(data, &obj.HeatgridGradientConfigGradient2_20270101)
	if err == nil {
		if obj.HeatgridGradientConfigGradient2_20270101 != nil && obj.HeatgridGradientConfigGradient2_20270101.UnparsedObject == nil {
			jsonHeatgridGradientConfigGradient2_20270101, _ := datadog.Marshal(obj.HeatgridGradientConfigGradient2_20270101)
			if string(jsonHeatgridGradientConfigGradient2_20270101) == "{}" { // empty struct
				obj.HeatgridGradientConfigGradient2_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatgridGradientConfigGradient2_20270101 = nil
		}
	} else {
		obj.HeatgridGradientConfigGradient2_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.HeatgridGradientConfigGradient_20270101 = nil
		obj.HeatgridGradientConfigGradient2_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj HeatgridGradientConfig) MarshalJSON() ([]byte, error) {
	if obj.HeatgridGradientConfigGradient_20270101 != nil {
		return datadog.Marshal(&obj.HeatgridGradientConfigGradient_20270101)
	}

	if obj.HeatgridGradientConfigGradient2_20270101 != nil {
		return datadog.Marshal(&obj.HeatgridGradientConfigGradient2_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *HeatgridGradientConfig) GetActualInstance() interface{} {
	if obj.HeatgridGradientConfigGradient_20270101 != nil {
		return obj.HeatgridGradientConfigGradient_20270101
	}

	if obj.HeatgridGradientConfigGradient2_20270101 != nil {
		return obj.HeatgridGradientConfigGradient2_20270101
	}

	// all schemas are nil
	return nil
}
