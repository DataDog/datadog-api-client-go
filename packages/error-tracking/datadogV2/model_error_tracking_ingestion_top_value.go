// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingIngestionTopValue Top value contributing to tracked or skipped errors.
type ErrorTrackingIngestionTopValue struct {
	// Number of errors matching this value.
	Count int64 `json:"count"`
	// Event search query that finds the errors matching this value on the source.
	Query string `json:"query"`
	// Value of the breakdown field.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingIngestionTopValue instantiates a new ErrorTrackingIngestionTopValue object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingIngestionTopValue(count int64, query string, value string) *ErrorTrackingIngestionTopValue {
	this := ErrorTrackingIngestionTopValue{}
	this.Count = count
	this.Query = query
	this.Value = value
	return &this
}

// NewErrorTrackingIngestionTopValueWithDefaults instantiates a new ErrorTrackingIngestionTopValue object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingIngestionTopValueWithDefaults() *ErrorTrackingIngestionTopValue {
	this := ErrorTrackingIngestionTopValue{}
	return &this
}

// GetCount returns the Count field value.
func (o *ErrorTrackingIngestionTopValue) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionTopValue) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *ErrorTrackingIngestionTopValue) SetCount(v int64) {
	o.Count = v
}

// GetQuery returns the Query field value.
func (o *ErrorTrackingIngestionTopValue) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionTopValue) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *ErrorTrackingIngestionTopValue) SetQuery(v string) {
	o.Query = v
}

// GetValue returns the Value field value.
func (o *ErrorTrackingIngestionTopValue) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionTopValue) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *ErrorTrackingIngestionTopValue) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingIngestionTopValue) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["query"] = o.Query
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingIngestionTopValue) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count *int64  `json:"count"`
		Query *string `json:"query"`
		Value *string `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "query", "value"})
	} else {
		return err
	}
	o.Count = *all.Count
	o.Query = *all.Query
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
