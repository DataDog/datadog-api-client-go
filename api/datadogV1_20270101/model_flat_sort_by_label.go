// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FlatSortByLabel Flat Sort By Label.
type FlatSortByLabel struct {
	// Query Sort Order.
	Order QuerySortOrder `json:"order"`
	// Flat Sort By Label Property.
	Property FlatSortByLabelProperty `json:"property"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFlatSortByLabel instantiates a new FlatSortByLabel object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFlatSortByLabel(order QuerySortOrder, property FlatSortByLabelProperty) *FlatSortByLabel {
	this := FlatSortByLabel{}
	this.Order = order
	this.Property = property
	return &this
}

// NewFlatSortByLabelWithDefaults instantiates a new FlatSortByLabel object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFlatSortByLabelWithDefaults() *FlatSortByLabel {
	this := FlatSortByLabel{}
	return &this
}

// GetOrder returns the Order field value.
func (o *FlatSortByLabel) GetOrder() QuerySortOrder {
	if o == nil {
		var ret QuerySortOrder
		return ret
	}
	return o.Order
}

// GetOrderOk returns a tuple with the Order field value
// and a boolean to check if the value has been set.
func (o *FlatSortByLabel) GetOrderOk() (*QuerySortOrder, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Order, true
}

// SetOrder sets field value.
func (o *FlatSortByLabel) SetOrder(v QuerySortOrder) {
	o.Order = v
}

// GetProperty returns the Property field value.
func (o *FlatSortByLabel) GetProperty() FlatSortByLabelProperty {
	if o == nil {
		var ret FlatSortByLabelProperty
		return ret
	}
	return o.Property
}

// GetPropertyOk returns a tuple with the Property field value
// and a boolean to check if the value has been set.
func (o *FlatSortByLabel) GetPropertyOk() (*FlatSortByLabelProperty, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Property, true
}

// SetProperty sets field value.
func (o *FlatSortByLabel) SetProperty(v FlatSortByLabelProperty) {
	o.Property = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FlatSortByLabel) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["order"] = o.Order
	toSerialize["property"] = o.Property
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FlatSortByLabel) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Order    *QuerySortOrder          `json:"order"`
		Property *FlatSortByLabelProperty `json:"property"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Order == nil {
		return fmt.Errorf("required field order missing")
	}
	if all.Property == nil {
		return fmt.Errorf("required field property missing")
	}

	hasInvalidField := false
	if !all.Order.IsValid() {
		hasInvalidField = true
	} else {
		o.Order = *all.Order
	}
	if !all.Property.IsValid() {
		hasInvalidField = true
	} else {
		o.Property = *all.Property
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
