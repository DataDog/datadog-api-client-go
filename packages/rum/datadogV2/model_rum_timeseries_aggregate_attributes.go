// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RUMTimeseriesAggregateAttributes Aggregations for the requested session timeseries.
type RUMTimeseriesAggregateAttributes struct {
	// Aggregation results keyed by value column name.
	Aggregations map[string]map[string]float64 `json:"aggregations"`
	// Number of timestamps included in the aggregation window.
	Count int64 `json:"count"`
	// Requested timeseries name.
	Name string `json:"name"`
	// Stored timeseries schema (`object-v2`).
	Schema string `json:"schema"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRUMTimeseriesAggregateAttributes instantiates a new RUMTimeseriesAggregateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRUMTimeseriesAggregateAttributes(aggregations map[string]map[string]float64, count int64, name string, schema string) *RUMTimeseriesAggregateAttributes {
	this := RUMTimeseriesAggregateAttributes{}
	this.Aggregations = aggregations
	this.Count = count
	this.Name = name
	this.Schema = schema
	return &this
}

// NewRUMTimeseriesAggregateAttributesWithDefaults instantiates a new RUMTimeseriesAggregateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRUMTimeseriesAggregateAttributesWithDefaults() *RUMTimeseriesAggregateAttributes {
	this := RUMTimeseriesAggregateAttributes{}
	return &this
}

// GetAggregations returns the Aggregations field value.
func (o *RUMTimeseriesAggregateAttributes) GetAggregations() map[string]map[string]float64 {
	if o == nil {
		var ret map[string]map[string]float64
		return ret
	}
	return o.Aggregations
}

// GetAggregationsOk returns a tuple with the Aggregations field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAggregateAttributes) GetAggregationsOk() (*map[string]map[string]float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregations, true
}

// SetAggregations sets field value.
func (o *RUMTimeseriesAggregateAttributes) SetAggregations(v map[string]map[string]float64) {
	o.Aggregations = v
}

// GetCount returns the Count field value.
func (o *RUMTimeseriesAggregateAttributes) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAggregateAttributes) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *RUMTimeseriesAggregateAttributes) SetCount(v int64) {
	o.Count = v
}

// GetName returns the Name field value.
func (o *RUMTimeseriesAggregateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAggregateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *RUMTimeseriesAggregateAttributes) SetName(v string) {
	o.Name = v
}

// GetSchema returns the Schema field value.
func (o *RUMTimeseriesAggregateAttributes) GetSchema() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Schema
}

// GetSchemaOk returns a tuple with the Schema field value
// and a boolean to check if the value has been set.
func (o *RUMTimeseriesAggregateAttributes) GetSchemaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Schema, true
}

// SetSchema sets field value.
func (o *RUMTimeseriesAggregateAttributes) SetSchema(v string) {
	o.Schema = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RUMTimeseriesAggregateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregations"] = o.Aggregations
	toSerialize["count"] = o.Count
	toSerialize["name"] = o.Name
	toSerialize["schema"] = o.Schema

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RUMTimeseriesAggregateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregations *map[string]map[string]float64 `json:"aggregations"`
		Count        *int64                         `json:"count"`
		Name         *string                        `json:"name"`
		Schema       *string                        `json:"schema"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregations == nil {
		return fmt.Errorf("required field aggregations missing")
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Schema == nil {
		return fmt.Errorf("required field schema missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregations", "count", "name", "schema"})
	} else {
		return err
	}
	o.Aggregations = *all.Aggregations
	o.Count = *all.Count
	o.Name = *all.Name
	o.Schema = *all.Schema

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
