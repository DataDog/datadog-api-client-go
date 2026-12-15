// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContentCustomAttributeUpdate The content of a `CUSTOM_ATTRIBUTE_UPDATED` timeline cell.
type TimelineCellContentCustomAttributeUpdate struct {
	// The value of the custom attribute after the change.
	Current interface{} `json:"current,omitempty"`
	// The display name of the custom attribute that changed.
	DisplayName string `json:"display_name"`
	// Whether the custom attribute holds multiple values.
	IsMulti *bool `json:"is_multi,omitempty"`
	// The value of the custom attribute before the change.
	Previous interface{} `json:"previous,omitempty"`
	// The type of the custom attribute, for example `TEXT`, `NUMBER`, `SELECT`, `USER`, `URL` or `DATE`.
	Type *string `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentCustomAttributeUpdate instantiates a new TimelineCellContentCustomAttributeUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentCustomAttributeUpdate(displayName string) *TimelineCellContentCustomAttributeUpdate {
	this := TimelineCellContentCustomAttributeUpdate{}
	this.DisplayName = displayName
	return &this
}

// NewTimelineCellContentCustomAttributeUpdateWithDefaults instantiates a new TimelineCellContentCustomAttributeUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentCustomAttributeUpdateWithDefaults() *TimelineCellContentCustomAttributeUpdate {
	this := TimelineCellContentCustomAttributeUpdate{}
	return &this
}

// GetCurrent returns the Current field value if set, zero value otherwise.
func (o *TimelineCellContentCustomAttributeUpdate) GetCurrent() interface{} {
	if o == nil || o.Current == nil {
		var ret interface{}
		return ret
	}
	return o.Current
}

// GetCurrentOk returns a tuple with the Current field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCustomAttributeUpdate) GetCurrentOk() (*interface{}, bool) {
	if o == nil || o.Current == nil {
		return nil, false
	}
	return &o.Current, true
}

// HasCurrent returns a boolean if a field has been set.
func (o *TimelineCellContentCustomAttributeUpdate) HasCurrent() bool {
	return o != nil && o.Current != nil
}

// SetCurrent gets a reference to the given interface{} and assigns it to the Current field.
func (o *TimelineCellContentCustomAttributeUpdate) SetCurrent(v interface{}) {
	o.Current = v
}

// GetDisplayName returns the DisplayName field value.
func (o *TimelineCellContentCustomAttributeUpdate) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCustomAttributeUpdate) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *TimelineCellContentCustomAttributeUpdate) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetIsMulti returns the IsMulti field value if set, zero value otherwise.
func (o *TimelineCellContentCustomAttributeUpdate) GetIsMulti() bool {
	if o == nil || o.IsMulti == nil {
		var ret bool
		return ret
	}
	return *o.IsMulti
}

// GetIsMultiOk returns a tuple with the IsMulti field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCustomAttributeUpdate) GetIsMultiOk() (*bool, bool) {
	if o == nil || o.IsMulti == nil {
		return nil, false
	}
	return o.IsMulti, true
}

// HasIsMulti returns a boolean if a field has been set.
func (o *TimelineCellContentCustomAttributeUpdate) HasIsMulti() bool {
	return o != nil && o.IsMulti != nil
}

// SetIsMulti gets a reference to the given bool and assigns it to the IsMulti field.
func (o *TimelineCellContentCustomAttributeUpdate) SetIsMulti(v bool) {
	o.IsMulti = &v
}

// GetPrevious returns the Previous field value if set, zero value otherwise.
func (o *TimelineCellContentCustomAttributeUpdate) GetPrevious() interface{} {
	if o == nil || o.Previous == nil {
		var ret interface{}
		return ret
	}
	return o.Previous
}

// GetPreviousOk returns a tuple with the Previous field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCustomAttributeUpdate) GetPreviousOk() (*interface{}, bool) {
	if o == nil || o.Previous == nil {
		return nil, false
	}
	return &o.Previous, true
}

// HasPrevious returns a boolean if a field has been set.
func (o *TimelineCellContentCustomAttributeUpdate) HasPrevious() bool {
	return o != nil && o.Previous != nil
}

// SetPrevious gets a reference to the given interface{} and assigns it to the Previous field.
func (o *TimelineCellContentCustomAttributeUpdate) SetPrevious(v interface{}) {
	o.Previous = v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *TimelineCellContentCustomAttributeUpdate) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TimelineCellContentCustomAttributeUpdate) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *TimelineCellContentCustomAttributeUpdate) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *TimelineCellContentCustomAttributeUpdate) SetType(v string) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentCustomAttributeUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Current != nil {
		toSerialize["current"] = o.Current
	}
	toSerialize["display_name"] = o.DisplayName
	if o.IsMulti != nil {
		toSerialize["is_multi"] = o.IsMulti
	}
	if o.Previous != nil {
		toSerialize["previous"] = o.Previous
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentCustomAttributeUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Current     interface{} `json:"current,omitempty"`
		DisplayName *string     `json:"display_name"`
		IsMulti     *bool       `json:"is_multi,omitempty"`
		Previous    interface{} `json:"previous,omitempty"`
		Type        *string     `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field display_name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"current", "display_name", "is_multi", "previous", "type"})
	} else {
		return err
	}
	o.Current = all.Current
	o.DisplayName = *all.DisplayName
	o.IsMulti = all.IsMulti
	o.Previous = all.Previous
	o.Type = all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
