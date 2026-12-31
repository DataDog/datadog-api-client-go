// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridDiscreteConfigDiscrete2 Heatgrid Discrete Config Discrete2.
type HeatgridDiscreteConfigDiscrete2 struct {
	// Discrete color mode discriminator for heatgrids.
	Mode HeatgridDiscreteMode `json:"mode"`
	// Heatgrid Preset Name.
	PresetName HeatgridPresetName `json:"preset_name"`
	// Preset color source discriminator for heatgrids.
	Source HeatgridColorSourcePreset `json:"source"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewHeatgridDiscreteConfigDiscrete2 instantiates a new HeatgridDiscreteConfigDiscrete2 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHeatgridDiscreteConfigDiscrete2(mode HeatgridDiscreteMode, presetName HeatgridPresetName, source HeatgridColorSourcePreset) *HeatgridDiscreteConfigDiscrete2 {
	this := HeatgridDiscreteConfigDiscrete2{}
	this.Mode = mode
	this.PresetName = presetName
	this.Source = source
	return &this
}

// NewHeatgridDiscreteConfigDiscrete2WithDefaults instantiates a new HeatgridDiscreteConfigDiscrete2 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHeatgridDiscreteConfigDiscrete2WithDefaults() *HeatgridDiscreteConfigDiscrete2 {
	this := HeatgridDiscreteConfigDiscrete2{}
	return &this
}

// GetMode returns the Mode field value.
func (o *HeatgridDiscreteConfigDiscrete2) GetMode() HeatgridDiscreteMode {
	if o == nil {
		var ret HeatgridDiscreteMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete2) GetModeOk() (*HeatgridDiscreteMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *HeatgridDiscreteConfigDiscrete2) SetMode(v HeatgridDiscreteMode) {
	o.Mode = v
}

// GetPresetName returns the PresetName field value.
func (o *HeatgridDiscreteConfigDiscrete2) GetPresetName() HeatgridPresetName {
	if o == nil {
		var ret HeatgridPresetName
		return ret
	}
	return o.PresetName
}

// GetPresetNameOk returns a tuple with the PresetName field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete2) GetPresetNameOk() (*HeatgridPresetName, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PresetName, true
}

// SetPresetName sets field value.
func (o *HeatgridDiscreteConfigDiscrete2) SetPresetName(v HeatgridPresetName) {
	o.PresetName = v
}

// GetSource returns the Source field value.
func (o *HeatgridDiscreteConfigDiscrete2) GetSource() HeatgridColorSourcePreset {
	if o == nil {
		var ret HeatgridColorSourcePreset
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete2) GetSourceOk() (*HeatgridColorSourcePreset, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *HeatgridDiscreteConfigDiscrete2) SetSource(v HeatgridColorSourcePreset) {
	o.Source = v
}

// MarshalJSON serializes the struct using spec logic.
func (o HeatgridDiscreteConfigDiscrete2) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["mode"] = o.Mode
	toSerialize["preset_name"] = o.PresetName
	toSerialize["source"] = o.Source
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HeatgridDiscreteConfigDiscrete2) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mode       *HeatgridDiscreteMode      `json:"mode"`
		PresetName *HeatgridPresetName        `json:"preset_name"`
		Source     *HeatgridColorSourcePreset `json:"source"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.PresetName == nil {
		return fmt.Errorf("required field preset_name missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}

	hasInvalidField := false
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	if !all.PresetName.IsValid() {
		hasInvalidField = true
	} else {
		o.PresetName = *all.PresetName
	}
	if !all.Source.IsValid() {
		hasInvalidField = true
	} else {
		o.Source = *all.Source
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
