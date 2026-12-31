// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FlatSortByValue Flat Sort By Value.
type FlatSortByValue struct {
	// Heat Grid Sort Aggregation.
	Aggregation HeatGridSortAggregation `json:"aggregation"`
	// Query Sort Order.
	Order QuerySortOrder `json:"order"`
	// Flat Sort By Value Property.
	Property FlatSortByValueProperty `json:"property"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFlatSortByValue instantiates a new FlatSortByValue object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFlatSortByValue(aggregation HeatGridSortAggregation, order QuerySortOrder, property FlatSortByValueProperty) *FlatSortByValue {
	this := FlatSortByValue{}
	this.Aggregation = aggregation
	this.Order = order
	this.Property = property
	return &this
}

// NewFlatSortByValueWithDefaults instantiates a new FlatSortByValue object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFlatSortByValueWithDefaults() *FlatSortByValue {
	this := FlatSortByValue{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *FlatSortByValue) GetAggregation() HeatGridSortAggregation {
	if o == nil {
		var ret HeatGridSortAggregation
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *FlatSortByValue) GetAggregationOk() (*HeatGridSortAggregation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *FlatSortByValue) SetAggregation(v HeatGridSortAggregation) {
	o.Aggregation = v
}

// GetOrder returns the Order field value.
func (o *FlatSortByValue) GetOrder() QuerySortOrder {
	if o == nil {
		var ret QuerySortOrder
		return ret
	}
	return o.Order
}

// GetOrderOk returns a tuple with the Order field value
// and a boolean to check if the value has been set.
func (o *FlatSortByValue) GetOrderOk() (*QuerySortOrder, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Order, true
}

// SetOrder sets field value.
func (o *FlatSortByValue) SetOrder(v QuerySortOrder) {
	o.Order = v
}

// GetProperty returns the Property field value.
func (o *FlatSortByValue) GetProperty() FlatSortByValueProperty {
	if o == nil {
		var ret FlatSortByValueProperty
		return ret
	}
	return o.Property
}

// GetPropertyOk returns a tuple with the Property field value
// and a boolean to check if the value has been set.
func (o *FlatSortByValue) GetPropertyOk() (*FlatSortByValueProperty, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Property, true
}

// SetProperty sets field value.
func (o *FlatSortByValue) SetProperty(v FlatSortByValueProperty) {
	o.Property = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FlatSortByValue) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	toSerialize["order"] = o.Order
	toSerialize["property"] = o.Property
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FlatSortByValue) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *HeatGridSortAggregation `json:"aggregation"`
		Order       *QuerySortOrder          `json:"order"`
		Property    *FlatSortByValueProperty `json:"property"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregation == nil {
		return fmt.Errorf("required field aggregation missing")
	}
	if all.Order == nil {
		return fmt.Errorf("required field order missing")
	}
	if all.Property == nil {
		return fmt.Errorf("required field property missing")
	}

	hasInvalidField := false
	if !all.Aggregation.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregation = *all.Aggregation
	}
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
