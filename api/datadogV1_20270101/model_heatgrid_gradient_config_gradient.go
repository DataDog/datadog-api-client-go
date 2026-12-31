// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridGradientConfigGradient Heatgrid Gradient Config Gradient.
type HeatgridGradientConfigGradient struct {
	// Gradient color mode discriminator for heatgrids.
	Mode HeatgridGradientMode `json:"mode"`
	// Custom color source discriminator for heatgrids.
	Source HeatgridColorSourceCustom `json:"source"`
	// Stops.
	Stops []HeatgridStop `json:"stops"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewHeatgridGradientConfigGradient instantiates a new HeatgridGradientConfigGradient object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHeatgridGradientConfigGradient(mode HeatgridGradientMode, source HeatgridColorSourceCustom, stops []HeatgridStop) *HeatgridGradientConfigGradient {
	this := HeatgridGradientConfigGradient{}
	this.Mode = mode
	this.Source = source
	this.Stops = stops
	return &this
}

// NewHeatgridGradientConfigGradientWithDefaults instantiates a new HeatgridGradientConfigGradient object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHeatgridGradientConfigGradientWithDefaults() *HeatgridGradientConfigGradient {
	this := HeatgridGradientConfigGradient{}
	return &this
}

// GetMode returns the Mode field value.
func (o *HeatgridGradientConfigGradient) GetMode() HeatgridGradientMode {
	if o == nil {
		var ret HeatgridGradientMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *HeatgridGradientConfigGradient) GetModeOk() (*HeatgridGradientMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *HeatgridGradientConfigGradient) SetMode(v HeatgridGradientMode) {
	o.Mode = v
}

// GetSource returns the Source field value.
func (o *HeatgridGradientConfigGradient) GetSource() HeatgridColorSourceCustom {
	if o == nil {
		var ret HeatgridColorSourceCustom
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *HeatgridGradientConfigGradient) GetSourceOk() (*HeatgridColorSourceCustom, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *HeatgridGradientConfigGradient) SetSource(v HeatgridColorSourceCustom) {
	o.Source = v
}

// GetStops returns the Stops field value.
func (o *HeatgridGradientConfigGradient) GetStops() []HeatgridStop {
	if o == nil {
		var ret []HeatgridStop
		return ret
	}
	return o.Stops
}

// GetStopsOk returns a tuple with the Stops field value
// and a boolean to check if the value has been set.
func (o *HeatgridGradientConfigGradient) GetStopsOk() (*[]HeatgridStop, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stops, true
}

// SetStops sets field value.
func (o *HeatgridGradientConfigGradient) SetStops(v []HeatgridStop) {
	o.Stops = v
}

// MarshalJSON serializes the struct using spec logic.
func (o HeatgridGradientConfigGradient) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["mode"] = o.Mode
	toSerialize["source"] = o.Source
	toSerialize["stops"] = o.Stops
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HeatgridGradientConfigGradient) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mode   *HeatgridGradientMode      `json:"mode"`
		Source *HeatgridColorSourceCustom `json:"source"`
		Stops  *[]HeatgridStop            `json:"stops"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}
	if all.Stops == nil {
		return fmt.Errorf("required field stops missing")
	}

	hasInvalidField := false
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}
	o.Stops = *all.Stops

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
