// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyQuerySort Sorting configuration for the results.
type NetworkSankeyQuerySort struct {
	// Field.
	Field string `json:"field"`
	// Network Sankey Query Sort Order.
	Order NetworkSankeyQuerySortOrder `json:"order"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewNetworkSankeyQuerySort instantiates a new NetworkSankeyQuerySort object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewNetworkSankeyQuerySort(field string, order NetworkSankeyQuerySortOrder) *NetworkSankeyQuerySort {
	this := NetworkSankeyQuerySort{}
	this.Field = field
	this.Order = order
	return &this
}

// NewNetworkSankeyQuerySortWithDefaults instantiates a new NetworkSankeyQuerySort object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewNetworkSankeyQuerySortWithDefaults() *NetworkSankeyQuerySort {
	this := NetworkSankeyQuerySort{}
	return &this
}

// GetField returns the Field field value.
func (o *NetworkSankeyQuerySort) GetField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuerySort) GetFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *NetworkSankeyQuerySort) SetField(v string) {
	o.Field = v
}

// GetOrder returns the Order field value.
func (o *NetworkSankeyQuerySort) GetOrder() NetworkSankeyQuerySortOrder {
	if o == nil {
		var ret NetworkSankeyQuerySortOrder
		return ret
	}
	return o.Order
}

// GetOrderOk returns a tuple with the Order field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuerySort) GetOrderOk() (*NetworkSankeyQuerySortOrder, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Order, true
}

// SetOrder sets field value.
func (o *NetworkSankeyQuerySort) SetOrder(v NetworkSankeyQuerySortOrder) {
	o.Order = v
}

// MarshalJSON serializes the struct using spec logic.
func (o NetworkSankeyQuerySort) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["order"] = o.Order
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *NetworkSankeyQuerySort) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field *string                      `json:"field"`
		Order *NetworkSankeyQuerySortOrder `json:"order"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.Order == nil {
		return fmt.Errorf("required field order missing")
	}

	hasInvalidField := false
	o.Field = *all.Field
	if !all.Order.IsValid() {
		hasInvalidField = true
	} else {
		o.Order = *all.Order
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
