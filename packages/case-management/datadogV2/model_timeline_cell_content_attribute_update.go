// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContentAttributeUpdate The content of an `ATTRIBUTE_UPDATE` timeline cell.
type TimelineCellContentAttributeUpdate struct {
	// The fields that changed.
	Attributes []TimelineCellContentAttributeChange `json:"attributes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewTimelineCellContentAttributeUpdate instantiates a new TimelineCellContentAttributeUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTimelineCellContentAttributeUpdate(attributes []TimelineCellContentAttributeChange) *TimelineCellContentAttributeUpdate {
	this := TimelineCellContentAttributeUpdate{}
	this.Attributes = attributes
	return &this
}

// NewTimelineCellContentAttributeUpdateWithDefaults instantiates a new TimelineCellContentAttributeUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTimelineCellContentAttributeUpdateWithDefaults() *TimelineCellContentAttributeUpdate {
	this := TimelineCellContentAttributeUpdate{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *TimelineCellContentAttributeUpdate) GetAttributes() []TimelineCellContentAttributeChange {
	if o == nil {
		var ret []TimelineCellContentAttributeChange
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *TimelineCellContentAttributeUpdate) GetAttributesOk() (*[]TimelineCellContentAttributeChange, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *TimelineCellContentAttributeUpdate) SetAttributes(v []TimelineCellContentAttributeChange) {
	o.Attributes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TimelineCellContentAttributeUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TimelineCellContentAttributeUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *[]TimelineCellContentAttributeChange `json:"attributes"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes"})
	} else {
		return err
	}
	o.Attributes = *all.Attributes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
