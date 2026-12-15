// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContentAttributeChange A change to one field of a work item.
type TimelineCellContentAttributeChange struct {
	// The value of the field after the change.
	Current interface{} `json:"current,omitempty"`
	// The name of the field that changed.
	Field *string `json:"field,omitempty"`
	// The value of the field before the change.
	Previous interface{} `json:"previous,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentAttributeChange instantiates a new TimelineCellContentAttributeChange object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentAttributeChange() *TimelineCellContentAttributeChange {
	this := TimelineCellContentAttributeChange{}
	return &this
}

// NewTimelineCellContentAttributeChangeWithDefaults instantiates a new TimelineCellContentAttributeChange object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentAttributeChangeWithDefaults() *TimelineCellContentAttributeChange {
	this := TimelineCellContentAttributeChange{}
	return &this
}

// GetCurrent returns the Current field value if set, zero value otherwise.
func (o *TimelineCellContentAttributeChange) GetCurrent() interface{} {
	if o == nil || o.Current == nil {
		var ret interface{}
		return ret
	}
	return o.Current
}

// GetCurrentOk returns a tuple with the Current field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentAttributeChange) GetCurrentOk() (*interface{}, bool) {
	if o == nil || o.Current == nil {
		return nil, false
	}
	return &o.Current, true
}

// HasCurrent returns a boolean if a field has been set.
func (o *TimelineCellContentAttributeChange) HasCurrent() bool {
	return o != nil && o.Current != nil
}

// SetCurrent gets a reference to the given interface{} and assigns it to the Current field.
func (o *TimelineCellContentAttributeChange) SetCurrent(v interface{}) {
	o.Current = v
}

// GetField returns the Field field value if set, zero value otherwise.
func (o *TimelineCellContentAttributeChange) GetField() string {
	if o == nil || o.Field == nil {
		var ret string
		return ret
	}
	return *o.Field
}

// GetFieldOk returns a tuple with the Field field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentAttributeChange) GetFieldOk() (*string, bool) {
	if o == nil || o.Field == nil {
		return nil, false
	}
	return o.Field, true
}

// HasField returns a boolean if a field has been set.
func (o *TimelineCellContentAttributeChange) HasField() bool {
	return o != nil && o.Field != nil
}

// SetField gets a reference to the given string and assigns it to the Field field.
func (o *TimelineCellContentAttributeChange) SetField(v string) {
	o.Field = &v
}

// GetPrevious returns the Previous field value if set, zero value otherwise.
func (o *TimelineCellContentAttributeChange) GetPrevious() interface{} {
	if o == nil || o.Previous == nil {
		var ret interface{}
		return ret
	}
	return o.Previous
}

// GetPreviousOk returns a tuple with the Previous field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentAttributeChange) GetPreviousOk() (*interface{}, bool) {
	if o == nil || o.Previous == nil {
		return nil, false
	}
	return &o.Previous, true
}

// HasPrevious returns a boolean if a field has been set.
func (o *TimelineCellContentAttributeChange) HasPrevious() bool {
	return o != nil && o.Previous != nil
}

// SetPrevious gets a reference to the given interface{} and assigns it to the Previous field.
func (o *TimelineCellContentAttributeChange) SetPrevious(v interface{}) {
	o.Previous = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentAttributeChange) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Current != nil {
		toSerialize["current"] = o.Current
	}
	if o.Field != nil {
		toSerialize["field"] = o.Field
	}
	if o.Previous != nil {
		toSerialize["previous"] = o.Previous
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentAttributeChange) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Current  interface{} `json:"current,omitempty"`
		Field    *string     `json:"field,omitempty"`
		Previous interface{} `json:"previous,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"current", "field", "previous"})
	} else {
		return err
	}
	o.Current = all.Current
	o.Field = all.Field
	o.Previous = all.Previous

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
