// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapViewFocus Geomap View Focus.
type GeomapViewFocus struct {
	// Focus.
	Focus string `json:"focus"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewGeomapViewFocus instantiates a new GeomapViewFocus object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGeomapViewFocus(focus string) *GeomapViewFocus {
	this := GeomapViewFocus{}
	this.Focus = focus
	return &this
}

// NewGeomapViewFocusWithDefaults instantiates a new GeomapViewFocus object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGeomapViewFocusWithDefaults() *GeomapViewFocus {
	this := GeomapViewFocus{}
	return &this
}

// GetFocus returns the Focus field value.
func (o *GeomapViewFocus) GetFocus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Focus
}

// GetFocusOk returns a tuple with the Focus field value
// and a boolean to check if the value has been set.
func (o *GeomapViewFocus) GetFocusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Focus, true
}

// SetFocus sets field value.
func (o *GeomapViewFocus) SetFocus(v string) {
	o.Focus = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GeomapViewFocus) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["focus"] = o.Focus
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GeomapViewFocus) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Focus *string `json:"focus"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Focus == nil {
		return fmt.Errorf("required field focus missing")
	}
	o.Focus = *all.Focus

	return nil
}
