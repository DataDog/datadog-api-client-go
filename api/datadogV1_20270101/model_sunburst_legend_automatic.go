// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SunburstLegendAutomatic Sunburst Legend Automatic.
type SunburstLegendAutomatic struct {
	// Hide percent.
	HidePercent *bool `json:"hide_percent,omitempty"`
	// Hide value.
	HideValue *bool `json:"hide_value,omitempty"`
	// Automatic legend type discriminator.
	Type WidgetLegendTypeAutomatic `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewSunburstLegendAutomatic instantiates a new SunburstLegendAutomatic object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSunburstLegendAutomatic(typeVar WidgetLegendTypeAutomatic) *SunburstLegendAutomatic {
	this := SunburstLegendAutomatic{}
	this.Type = typeVar
	return &this
}

// NewSunburstLegendAutomaticWithDefaults instantiates a new SunburstLegendAutomatic object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSunburstLegendAutomaticWithDefaults() *SunburstLegendAutomatic {
	this := SunburstLegendAutomatic{}
	return &this
}

// GetHidePercent returns the HidePercent field value if set, zero value otherwise.
func (o *SunburstLegendAutomatic) GetHidePercent() bool {
	if o == nil || o.HidePercent == nil {
		var ret bool
		return ret
	}
	return *o.HidePercent
}

// GetHidePercentOk returns a tuple with the HidePercent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SunburstLegendAutomatic) GetHidePercentOk() (*bool, bool) {
	if o == nil || o.HidePercent == nil {
		return nil, false
	}
	return o.HidePercent, true
}

// HasHidePercent returns a boolean if a field has been set.
func (o *SunburstLegendAutomatic) HasHidePercent() bool {
	return o != nil && o.HidePercent != nil
}

// SetHidePercent gets a reference to the given bool and assigns it to the HidePercent field.
func (o *SunburstLegendAutomatic) SetHidePercent(v bool) {
	o.HidePercent = &v
}

// GetHideValue returns the HideValue field value if set, zero value otherwise.
func (o *SunburstLegendAutomatic) GetHideValue() bool {
	if o == nil || o.HideValue == nil {
		var ret bool
		return ret
	}
	return *o.HideValue
}

// GetHideValueOk returns a tuple with the HideValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SunburstLegendAutomatic) GetHideValueOk() (*bool, bool) {
	if o == nil || o.HideValue == nil {
		return nil, false
	}
	return o.HideValue, true
}

// HasHideValue returns a boolean if a field has been set.
func (o *SunburstLegendAutomatic) HasHideValue() bool {
	return o != nil && o.HideValue != nil
}

// SetHideValue gets a reference to the given bool and assigns it to the HideValue field.
func (o *SunburstLegendAutomatic) SetHideValue(v bool) {
	o.HideValue = &v
}

// GetType returns the Type field value.
func (o *SunburstLegendAutomatic) GetType() WidgetLegendTypeAutomatic {
	if o == nil {
		var ret WidgetLegendTypeAutomatic
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SunburstLegendAutomatic) GetTypeOk() (*WidgetLegendTypeAutomatic, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SunburstLegendAutomatic) SetType(v WidgetLegendTypeAutomatic) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SunburstLegendAutomatic) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.HidePercent != nil {
		toSerialize["hide_percent"] = o.HidePercent
	}
	if o.HideValue != nil {
		toSerialize["hide_value"] = o.HideValue
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SunburstLegendAutomatic) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		HidePercent *bool                      `json:"hide_percent,omitempty"`
		HideValue   *bool                      `json:"hide_value,omitempty"`
		Type        *WidgetLegendTypeAutomatic `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.HidePercent = all.HidePercent
	o.HideValue = all.HideValue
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
