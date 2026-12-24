// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapViewCustomExtent Geomap View Custom Extent.
type GeomapViewCustomExtent struct {
	// Custom extent.
	CustomExtent []float64 `json:"custom_extent"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewGeomapViewCustomExtent instantiates a new GeomapViewCustomExtent object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGeomapViewCustomExtent(customExtent []float64) *GeomapViewCustomExtent {
	this := GeomapViewCustomExtent{}
	this.CustomExtent = customExtent
	return &this
}

// NewGeomapViewCustomExtentWithDefaults instantiates a new GeomapViewCustomExtent object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGeomapViewCustomExtentWithDefaults() *GeomapViewCustomExtent {
	this := GeomapViewCustomExtent{}
	return &this
}

// GetCustomExtent returns the CustomExtent field value.
func (o *GeomapViewCustomExtent) GetCustomExtent() []float64 {
	if o == nil {
		var ret []float64
		return ret
	}
	return o.CustomExtent
}

// GetCustomExtentOk returns a tuple with the CustomExtent field value
// and a boolean to check if the value has been set.
func (o *GeomapViewCustomExtent) GetCustomExtentOk() (*[]float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CustomExtent, true
}

// SetCustomExtent sets field value.
func (o *GeomapViewCustomExtent) SetCustomExtent(v []float64) {
	o.CustomExtent = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GeomapViewCustomExtent) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["custom_extent"] = o.CustomExtent
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GeomapViewCustomExtent) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CustomExtent *[]float64 `json:"custom_extent"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CustomExtent == nil {
		return fmt.Errorf("required field custom_extent missing")
	}
	o.CustomExtent = *all.CustomExtent

	return nil
}
