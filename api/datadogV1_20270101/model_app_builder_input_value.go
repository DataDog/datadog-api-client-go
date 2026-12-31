// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AppBuilderInputValue App Builder Input Value.
type AppBuilderInputValue struct {
	// Name.
	Name string `json:"name"`
	// Static value passed to the App Builder input (string, number, or boolean).
	Value AppBuilderInputValueValue `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAppBuilderInputValue instantiates a new AppBuilderInputValue object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAppBuilderInputValue(name string, value AppBuilderInputValueValue) *AppBuilderInputValue {
	this := AppBuilderInputValue{}
	this.Name = name
	this.Value = value
	return &this
}

// NewAppBuilderInputValueWithDefaults instantiates a new AppBuilderInputValue object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAppBuilderInputValueWithDefaults() *AppBuilderInputValue {
	this := AppBuilderInputValue{}
	return &this
}

// GetName returns the Name field value.
func (o *AppBuilderInputValue) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AppBuilderInputValue) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AppBuilderInputValue) SetName(v string) {
	o.Name = v
}

// GetValue returns the Value field value.
func (o *AppBuilderInputValue) GetValue() AppBuilderInputValueValue {
	if o == nil {
		var ret AppBuilderInputValueValue
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *AppBuilderInputValue) GetValueOk() (*AppBuilderInputValueValue, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *AppBuilderInputValue) SetValue(v AppBuilderInputValueValue) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AppBuilderInputValue) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["value"] = o.Value
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AppBuilderInputValue) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name  *string                    `json:"name"`
		Value *AppBuilderInputValueValue `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	o.Name = *all.Name
	o.Value = *all.Value

	return nil
}
