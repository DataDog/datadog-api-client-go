// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ErrorTrackingIngestionTop Top breakdown of where errors come from.
type ErrorTrackingIngestionTop struct {
	// Event field used for the breakdown.
	Field string `json:"field"`
	// Top values for the breakdown field.
	Values []ErrorTrackingIngestionTopValue `json:"values"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewErrorTrackingIngestionTop instantiates a new ErrorTrackingIngestionTop object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewErrorTrackingIngestionTop(field string, values []ErrorTrackingIngestionTopValue) *ErrorTrackingIngestionTop {
	this := ErrorTrackingIngestionTop{}
	this.Field = field
	this.Values = values
	return &this
}

// NewErrorTrackingIngestionTopWithDefaults instantiates a new ErrorTrackingIngestionTop object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewErrorTrackingIngestionTopWithDefaults() *ErrorTrackingIngestionTop {
	this := ErrorTrackingIngestionTop{}
	return &this
}

// GetField returns the Field field value.
func (o *ErrorTrackingIngestionTop) GetField() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionTop) GetFieldOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *ErrorTrackingIngestionTop) SetField(v string) {
	o.Field = v
}

// GetValues returns the Values field value.
func (o *ErrorTrackingIngestionTop) GetValues() []ErrorTrackingIngestionTopValue {
	if o == nil {
		var ret []ErrorTrackingIngestionTopValue
		return ret
	}
	return o.Values
}

// GetValuesOk returns a tuple with the Values field value
// and a boolean to check if the value has been set.
func (o *ErrorTrackingIngestionTop) GetValuesOk() (*[]ErrorTrackingIngestionTopValue, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Values, true
}

// SetValues sets field value.
func (o *ErrorTrackingIngestionTop) SetValues(v []ErrorTrackingIngestionTopValue) {
	o.Values = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ErrorTrackingIngestionTop) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["values"] = o.Values

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ErrorTrackingIngestionTop) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field  *string                           `json:"field"`
		Values *[]ErrorTrackingIngestionTopValue `json:"values"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.Values == nil {
		return fmt.Errorf("required field values missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "values"})
	} else {
		return err
	}
	o.Field = *all.Field
	o.Values = *all.Values

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
