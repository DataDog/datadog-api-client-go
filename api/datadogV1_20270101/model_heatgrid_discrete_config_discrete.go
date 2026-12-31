// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatgridDiscreteConfigDiscrete Heatgrid Discrete Config Discrete.
type HeatgridDiscreteConfigDiscrete struct {
	// Bins.
	Bins []HeatgridBin `json:"bins"`
	// Discrete color mode discriminator for heatgrids.
	Mode HeatgridDiscreteMode `json:"mode"`
	// Custom color source discriminator for heatgrids.
	Source HeatgridColorSourceCustom `json:"source"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewHeatgridDiscreteConfigDiscrete instantiates a new HeatgridDiscreteConfigDiscrete object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHeatgridDiscreteConfigDiscrete(bins []HeatgridBin, mode HeatgridDiscreteMode, source HeatgridColorSourceCustom) *HeatgridDiscreteConfigDiscrete {
	this := HeatgridDiscreteConfigDiscrete{}
	this.Bins = bins
	this.Mode = mode
	this.Source = source
	return &this
}

// NewHeatgridDiscreteConfigDiscreteWithDefaults instantiates a new HeatgridDiscreteConfigDiscrete object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHeatgridDiscreteConfigDiscreteWithDefaults() *HeatgridDiscreteConfigDiscrete {
	this := HeatgridDiscreteConfigDiscrete{}
	return &this
}

// GetBins returns the Bins field value.
func (o *HeatgridDiscreteConfigDiscrete) GetBins() []HeatgridBin {
	if o == nil {
		var ret []HeatgridBin
		return ret
	}
	return o.Bins
}

// GetBinsOk returns a tuple with the Bins field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete) GetBinsOk() (*[]HeatgridBin, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Bins, true
}

// SetBins sets field value.
func (o *HeatgridDiscreteConfigDiscrete) SetBins(v []HeatgridBin) {
	o.Bins = v
}

// GetMode returns the Mode field value.
func (o *HeatgridDiscreteConfigDiscrete) GetMode() HeatgridDiscreteMode {
	if o == nil {
		var ret HeatgridDiscreteMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete) GetModeOk() (*HeatgridDiscreteMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *HeatgridDiscreteConfigDiscrete) SetMode(v HeatgridDiscreteMode) {
	o.Mode = v
}

// GetSource returns the Source field value.
func (o *HeatgridDiscreteConfigDiscrete) GetSource() HeatgridColorSourceCustom {
	if o == nil {
		var ret HeatgridColorSourceCustom
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *HeatgridDiscreteConfigDiscrete) GetSourceOk() (*HeatgridColorSourceCustom, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *HeatgridDiscreteConfigDiscrete) SetSource(v HeatgridColorSourceCustom) {
	o.Source = v
}

// MarshalJSON serializes the struct using spec logic.
func (o HeatgridDiscreteConfigDiscrete) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["bins"] = o.Bins
	toSerialize["mode"] = o.Mode
	toSerialize["source"] = o.Source
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HeatgridDiscreteConfigDiscrete) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Bins   *[]HeatgridBin             `json:"bins"`
		Mode   *HeatgridDiscreteMode      `json:"mode"`
		Source *HeatgridColorSourceCustom `json:"source"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Bins == nil {
		return fmt.Errorf("required field bins missing")
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
	}

	hasInvalidField := false
	o.Bins = *all.Bins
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

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
