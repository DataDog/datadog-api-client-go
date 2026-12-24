// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetTimeVariant3 Widget Time Variant3.
type WidgetTimeVariant3 struct {
	// Hide incomplete cost data.
	HideIncompleteCostData *bool `json:"hide_incomplete_cost_data,omitempty"`
	// Offset.
	Offset float64 `json:"offset"`
	// Calendar-aligned time span type discriminator.
	Type WidgetCalendarAlignedSpanType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewWidgetTimeVariant3 instantiates a new WidgetTimeVariant3 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewWidgetTimeVariant3(offset float64, typeVar WidgetCalendarAlignedSpanType) *WidgetTimeVariant3 {
	this := WidgetTimeVariant3{}
	this.Offset = offset
	this.Type = typeVar
	return &this
}

// NewWidgetTimeVariant3WithDefaults instantiates a new WidgetTimeVariant3 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewWidgetTimeVariant3WithDefaults() *WidgetTimeVariant3 {
	this := WidgetTimeVariant3{}
	return &this
}

// GetHideIncompleteCostData returns the HideIncompleteCostData field value if set, zero value otherwise.
func (o *WidgetTimeVariant3) GetHideIncompleteCostData() bool {
	if o == nil || o.HideIncompleteCostData == nil {
		var ret bool
		return ret
	}
	return *o.HideIncompleteCostData
}

// GetHideIncompleteCostDataOk returns a tuple with the HideIncompleteCostData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetTimeVariant3) GetHideIncompleteCostDataOk() (*bool, bool) {
	if o == nil || o.HideIncompleteCostData == nil {
		return nil, false
	}
	return o.HideIncompleteCostData, true
}

// HasHideIncompleteCostData returns a boolean if a field has been set.
func (o *WidgetTimeVariant3) HasHideIncompleteCostData() bool {
	return o != nil && o.HideIncompleteCostData != nil
}

// SetHideIncompleteCostData gets a reference to the given bool and assigns it to the HideIncompleteCostData field.
func (o *WidgetTimeVariant3) SetHideIncompleteCostData(v bool) {
	o.HideIncompleteCostData = &v
}

// GetOffset returns the Offset field value.
func (o *WidgetTimeVariant3) GetOffset() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Offset
}

// GetOffsetOk returns a tuple with the Offset field value
// and a boolean to check if the value has been set.
func (o *WidgetTimeVariant3) GetOffsetOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Offset, true
}

// SetOffset sets field value.
func (o *WidgetTimeVariant3) SetOffset(v float64) {
	o.Offset = v
}

// GetType returns the Type field value.
func (o *WidgetTimeVariant3) GetType() WidgetCalendarAlignedSpanType {
	if o == nil {
		var ret WidgetCalendarAlignedSpanType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *WidgetTimeVariant3) GetTypeOk() (*WidgetCalendarAlignedSpanType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *WidgetTimeVariant3) SetType(v WidgetCalendarAlignedSpanType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o WidgetTimeVariant3) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.HideIncompleteCostData != nil {
		toSerialize["hide_incomplete_cost_data"] = o.HideIncompleteCostData
	}
	toSerialize["offset"] = o.Offset
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *WidgetTimeVariant3) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		HideIncompleteCostData *bool                          `json:"hide_incomplete_cost_data,omitempty"`
		Offset                 *float64                       `json:"offset"`
		Type                   *WidgetCalendarAlignedSpanType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Offset == nil {
		return fmt.Errorf("required field offset missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.HideIncompleteCostData = all.HideIncompleteCostData
	o.Offset = *all.Offset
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
