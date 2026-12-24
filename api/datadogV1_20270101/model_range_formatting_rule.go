// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RangeFormattingRule A rule that formats values according to where they fall on a range or scale
//
// For example, can be used to implement a color scale whose shade is based on the data value's position along the scale
type RangeFormattingRule struct {
	// Max.
	Max *float64 `json:"max,omitempty"`
	// Min.
	Min *float64 `json:"min,omitempty"`
	// Range Palette.
	Palette RangePalette `json:"palette"`
	// Whether to reverse the color palette scale, making high values get mapped to the low end of the scale
	Reverse *bool `json:"reverse,omitempty"`
	// Scale Type.
	Scale *ScaleType `json:"scale,omitempty"`
	// Type discriminator.
	Type RangeFormattingRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewRangeFormattingRule instantiates a new RangeFormattingRule object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRangeFormattingRule(palette RangePalette, typeVar RangeFormattingRuleType) *RangeFormattingRule {
	this := RangeFormattingRule{}
	this.Palette = palette
	this.Type = typeVar
	return &this
}

// NewRangeFormattingRuleWithDefaults instantiates a new RangeFormattingRule object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRangeFormattingRuleWithDefaults() *RangeFormattingRule {
	this := RangeFormattingRule{}
	return &this
}

// GetMax returns the Max field value if set, zero value otherwise.
func (o *RangeFormattingRule) GetMax() float64 {
	if o == nil || o.Max == nil {
		var ret float64
		return ret
	}
	return *o.Max
}

// GetMaxOk returns a tuple with the Max field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetMaxOk() (*float64, bool) {
	if o == nil || o.Max == nil {
		return nil, false
	}
	return o.Max, true
}

// HasMax returns a boolean if a field has been set.
func (o *RangeFormattingRule) HasMax() bool {
	return o != nil && o.Max != nil
}

// SetMax gets a reference to the given float64 and assigns it to the Max field.
func (o *RangeFormattingRule) SetMax(v float64) {
	o.Max = &v
}

// GetMin returns the Min field value if set, zero value otherwise.
func (o *RangeFormattingRule) GetMin() float64 {
	if o == nil || o.Min == nil {
		var ret float64
		return ret
	}
	return *o.Min
}

// GetMinOk returns a tuple with the Min field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetMinOk() (*float64, bool) {
	if o == nil || o.Min == nil {
		return nil, false
	}
	return o.Min, true
}

// HasMin returns a boolean if a field has been set.
func (o *RangeFormattingRule) HasMin() bool {
	return o != nil && o.Min != nil
}

// SetMin gets a reference to the given float64 and assigns it to the Min field.
func (o *RangeFormattingRule) SetMin(v float64) {
	o.Min = &v
}

// GetPalette returns the Palette field value.
func (o *RangeFormattingRule) GetPalette() RangePalette {
	if o == nil {
		var ret RangePalette
		return ret
	}
	return o.Palette
}

// GetPaletteOk returns a tuple with the Palette field value
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetPaletteOk() (*RangePalette, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Palette, true
}

// SetPalette sets field value.
func (o *RangeFormattingRule) SetPalette(v RangePalette) {
	o.Palette = v
}

// GetReverse returns the Reverse field value if set, zero value otherwise.
func (o *RangeFormattingRule) GetReverse() bool {
	if o == nil || o.Reverse == nil {
		var ret bool
		return ret
	}
	return *o.Reverse
}

// GetReverseOk returns a tuple with the Reverse field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetReverseOk() (*bool, bool) {
	if o == nil || o.Reverse == nil {
		return nil, false
	}
	return o.Reverse, true
}

// HasReverse returns a boolean if a field has been set.
func (o *RangeFormattingRule) HasReverse() bool {
	return o != nil && o.Reverse != nil
}

// SetReverse gets a reference to the given bool and assigns it to the Reverse field.
func (o *RangeFormattingRule) SetReverse(v bool) {
	o.Reverse = &v
}

// GetScale returns the Scale field value if set, zero value otherwise.
func (o *RangeFormattingRule) GetScale() ScaleType {
	if o == nil || o.Scale == nil {
		var ret ScaleType
		return ret
	}
	return *o.Scale
}

// GetScaleOk returns a tuple with the Scale field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetScaleOk() (*ScaleType, bool) {
	if o == nil || o.Scale == nil {
		return nil, false
	}
	return o.Scale, true
}

// HasScale returns a boolean if a field has been set.
func (o *RangeFormattingRule) HasScale() bool {
	return o != nil && o.Scale != nil
}

// SetScale gets a reference to the given ScaleType and assigns it to the Scale field.
func (o *RangeFormattingRule) SetScale(v ScaleType) {
	o.Scale = &v
}

// GetType returns the Type field value.
func (o *RangeFormattingRule) GetType() RangeFormattingRuleType {
	if o == nil {
		var ret RangeFormattingRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RangeFormattingRule) GetTypeOk() (*RangeFormattingRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RangeFormattingRule) SetType(v RangeFormattingRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RangeFormattingRule) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Max != nil {
		toSerialize["max"] = o.Max
	}
	if o.Min != nil {
		toSerialize["min"] = o.Min
	}
	toSerialize["palette"] = o.Palette
	if o.Reverse != nil {
		toSerialize["reverse"] = o.Reverse
	}
	if o.Scale != nil {
		toSerialize["scale"] = o.Scale
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RangeFormattingRule) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Max     *float64                 `json:"max,omitempty"`
		Min     *float64                 `json:"min,omitempty"`
		Palette *RangePalette            `json:"palette"`
		Reverse *bool                    `json:"reverse,omitempty"`
		Scale   *ScaleType               `json:"scale,omitempty"`
		Type    *RangeFormattingRuleType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Palette == nil {
		return fmt.Errorf("required field palette missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Max = all.Max
	o.Min = all.Min
	if !all.Palette.IsValid() {
		hasInvalidField = true
	} else {
		o.Palette = *all.Palette
	}
	o.Reverse = all.Reverse
	if all.Scale != nil && !all.Scale.IsValid() {
		hasInvalidField = true
	} else {
		o.Scale = all.Scale
	}
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
