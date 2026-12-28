// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes Fields of a metric SQL model property value.
type ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes struct {
	// Number of times the value appeared in the last value discovery.
	Count int64 `json:"count"`
	// Read-only. The value part of the breakout column name
	// `aggregation_<AGGREGATION_SUFFIX>_<PROPERTY_SUFFIX>_<VALUE_SUFFIX>`.
	PipelineColumnSuffix string `json:"pipeline_column_suffix"`
	// The property value.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsMetricSQLModelPropertyValueV2DTODataAttributes instantiates a new ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsMetricSQLModelPropertyValueV2DTODataAttributes(count int64, pipelineColumnSuffix string, value string) *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes {
	this := ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes{}
	this.Count = count
	this.PipelineColumnSuffix = pipelineColumnSuffix
	this.Value = value
	return &this
}

// NewExperimentsMetricSQLModelPropertyValueV2DTODataAttributesWithDefaults instantiates a new ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsMetricSQLModelPropertyValueV2DTODataAttributesWithDefaults() *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes {
	this := ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes{}
	return &this
}

// GetCount returns the Count field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) SetCount(v int64) {
	o.Count = v
}

// GetPipelineColumnSuffix returns the PipelineColumnSuffix field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetPipelineColumnSuffix() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.PipelineColumnSuffix
}

// GetPipelineColumnSuffixOk returns a tuple with the PipelineColumnSuffix field value
// and a boolean to check if the value has been set.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetPipelineColumnSuffixOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PipelineColumnSuffix, true
}

// SetPipelineColumnSuffix sets field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) SetPipelineColumnSuffix(v string) {
	o.PipelineColumnSuffix = v
}

// GetValue returns the Value field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["pipeline_column_suffix"] = o.PipelineColumnSuffix
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsMetricSQLModelPropertyValueV2DTODataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count                *int64  `json:"count"`
		PipelineColumnSuffix *string `json:"pipeline_column_suffix"`
		Value                *string `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.PipelineColumnSuffix == nil {
		return fmt.Errorf("required field pipeline_column_suffix missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "pipeline_column_suffix", "value"})
	} else {
		return err
	}
	o.Count = *all.Count
	o.PipelineColumnSuffix = *all.PipelineColumnSuffix
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
