// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesColumns Aligned timestamp and value columns.
type RUMTimeseriesColumns struct {
	// Sorted Unix nanosecond timestamps encoded as decimal strings. Duplicate timestamps are retained.
	Timestamps []string `json:"timestamps"`
	// Value columns keyed by signal dimension. Every column has the same length as the timestamp array.
	Values map[string][]float64 `json:"values"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMTimeseriesColumns instantiates a new RUMTimeseriesColumns object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMTimeseriesColumns(timestamps []string, values map[string][]float64) *RUMTimeseriesColumns {
	this := RUMTimeseriesColumns{}
	this.Timestamps = timestamps
	this.Values = values
	return &this
}

// NewRUMTimeseriesColumnsWithDefaults instantiates a new RUMTimeseriesColumns object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMTimeseriesColumnsWithDefaults() *RUMTimeseriesColumns {
	this := RUMTimeseriesColumns{}
	return &this
}

// GetTimestamps returns the Timestamps field value.
func (o *RUMTimeseriesColumns) GetTimestamps() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Timestamps
}

// GetTimestampsOk returns a tuple with the Timestamps field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesColumns) GetTimestampsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Timestamps, true
}

// SetTimestamps sets field value.
func (o *RUMTimeseriesColumns) SetTimestamps(v []string) {
	o.Timestamps = v
}

// GetValues returns the Values field value.
func (o *RUMTimeseriesColumns) GetValues() map[string][]float64 {
	if o == nil {
		var ret map[string][]float64
		return ret
	}
	return o.Values
}

// GetValuesOk returns a tuple with the Values field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesColumns) GetValuesOk() (*map[string][]float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Values, true
}

// SetValues sets field value.
func (o *RUMTimeseriesColumns) SetValues(v map[string][]float64) {
	o.Values = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMTimeseriesColumns) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["timestamps"] = o.Timestamps
	toSerialize["values"] = o.Values

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMTimeseriesColumns) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Timestamps *[]string             `json:"timestamps"`
		Values     *map[string][]float64 `json:"values"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Timestamps == nil {
		return fmt.Errorf("required field timestamps missing")
	}
	if all.Values == nil {
		return fmt.Errorf("required field values missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"timestamps", "values"})
	} else {
		return err
	}
	o.Timestamps = *all.Timestamps
	o.Values = *all.Values

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
