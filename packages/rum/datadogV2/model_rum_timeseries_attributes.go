// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesAttributes Samples for the requested session timeseries.
type RUMTimeseriesAttributes struct {
	// Aligned timestamp and value columns.
	Data RUMTimeseriesColumns `json:"data"`
	// Requested timeseries name.
	Name string `json:"name"`
	// Stored timeseries schema (`object-v2`).
	Schema string `json:"schema"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMTimeseriesAttributes instantiates a new RUMTimeseriesAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMTimeseriesAttributes(data RUMTimeseriesColumns, name string, schema string) *RUMTimeseriesAttributes {
	this := RUMTimeseriesAttributes{}
	this.Data = data
	this.Name = name
	this.Schema = schema
	return &this
}

// NewRUMTimeseriesAttributesWithDefaults instantiates a new RUMTimeseriesAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMTimeseriesAttributesWithDefaults() *RUMTimeseriesAttributes {
	this := RUMTimeseriesAttributes{}
	return &this
}

// GetData returns the Data field value.
func (o *RUMTimeseriesAttributes) GetData() RUMTimeseriesColumns {
	if o == nil {
		var ret RUMTimeseriesColumns
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAttributes) GetDataOk() (*RUMTimeseriesColumns, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *RUMTimeseriesAttributes) SetData(v RUMTimeseriesColumns) {
	o.Data = v
}

// GetName returns the Name field value.
func (o *RUMTimeseriesAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *RUMTimeseriesAttributes) SetName(v string) {
	o.Name = v
}

// GetSchema returns the Schema field value.
func (o *RUMTimeseriesAttributes) GetSchema() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Schema
}

// GetSchemaOk returns a tuple with the Schema field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAttributes) GetSchemaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schema, true
}

// SetSchema sets field value.
func (o *RUMTimeseriesAttributes) SetSchema(v string) {
	o.Schema = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMTimeseriesAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	toSerialize["name"] = o.Name
	toSerialize["schema"] = o.Schema

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMTimeseriesAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data   *RUMTimeseriesColumns `json:"data"`
		Name   *string               `json:"name"`
		Schema *string               `json:"schema"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Schema == nil {
		return fmt.Errorf("required field schema missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "name", "schema"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = *all.Data
	o.Name = *all.Name
	o.Schema = *all.Schema

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
