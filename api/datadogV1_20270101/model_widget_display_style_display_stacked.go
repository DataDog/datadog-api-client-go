// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetDisplayStyleDisplayStacked Widget Display Style Display Stacked.
type WidgetDisplayStyleDisplayStacked struct {
	// Widget Display Style Display Stacked Legend.
	Legend *WidgetDisplayStyleDisplayStackedLegend `json:"legend,omitempty"`
	// Type discriminator.
	Type WidgetDisplayStyleDisplayStackedType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewWidgetDisplayStyleDisplayStacked instantiates a new WidgetDisplayStyleDisplayStacked object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewWidgetDisplayStyleDisplayStacked(typeVar WidgetDisplayStyleDisplayStackedType) *WidgetDisplayStyleDisplayStacked {
	this := WidgetDisplayStyleDisplayStacked{}
	this.Type = typeVar
	return &this
}

// NewWidgetDisplayStyleDisplayStackedWithDefaults instantiates a new WidgetDisplayStyleDisplayStacked object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewWidgetDisplayStyleDisplayStackedWithDefaults() *WidgetDisplayStyleDisplayStacked {
	this := WidgetDisplayStyleDisplayStacked{}
	return &this
}

// GetLegend returns the Legend field value if set, zero value otherwise.
func (o *WidgetDisplayStyleDisplayStacked) GetLegend() WidgetDisplayStyleDisplayStackedLegend {
	if o == nil || o.Legend == nil {
		var ret WidgetDisplayStyleDisplayStackedLegend
		return ret
	}
	return *o.Legend
}

// GetLegendOk returns a tuple with the Legend field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetDisplayStyleDisplayStacked) GetLegendOk() (*WidgetDisplayStyleDisplayStackedLegend, bool) {
	if o == nil || o.Legend == nil {
		return nil, false
	}
	return o.Legend, true
}

// HasLegend returns a boolean if a field has been set.
func (o *WidgetDisplayStyleDisplayStacked) HasLegend() bool {
	return o != nil && o.Legend != nil
}

// SetLegend gets a reference to the given WidgetDisplayStyleDisplayStackedLegend and assigns it to the Legend field.
func (o *WidgetDisplayStyleDisplayStacked) SetLegend(v WidgetDisplayStyleDisplayStackedLegend) {
	o.Legend = &v
}

// GetType returns the Type field value.
func (o *WidgetDisplayStyleDisplayStacked) GetType() WidgetDisplayStyleDisplayStackedType {
	if o == nil {
		var ret WidgetDisplayStyleDisplayStackedType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *WidgetDisplayStyleDisplayStacked) GetTypeOk() (*WidgetDisplayStyleDisplayStackedType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *WidgetDisplayStyleDisplayStacked) SetType(v WidgetDisplayStyleDisplayStackedType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o WidgetDisplayStyleDisplayStacked) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Legend != nil {
		toSerialize["legend"] = o.Legend
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *WidgetDisplayStyleDisplayStacked) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Legend *WidgetDisplayStyleDisplayStackedLegend `json:"legend,omitempty"`
		Type   *WidgetDisplayStyleDisplayStackedType   `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	if all.Legend != nil && !all.Legend.IsValid() {
		hasInvalidField = true
	} else {
		o.Legend = all.Legend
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
