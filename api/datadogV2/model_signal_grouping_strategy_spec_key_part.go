// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategySpecKeyPart A value extracted from security signals to group them.
type SignalGroupingStrategySpecKeyPart struct {
	// The key part name used in `condition`. Use up to 32 letters, digits, and underscores, starting with a letter or an underscore. Names are case-insensitive and cannot be `and`, `or`, or `not`.
	Name string `json:"name"`
	// Security signal attributes checked, in order, to resolve the value. Each one is an attribute path you can query, such as `@usr.id` or `host`.
	SourceAttributes []string `json:"source_attributes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategySpecKeyPart instantiates a new SignalGroupingStrategySpecKeyPart object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategySpecKeyPart(name string, sourceAttributes []string) *SignalGroupingStrategySpecKeyPart {
	this := SignalGroupingStrategySpecKeyPart{}
	this.Name = name
	this.SourceAttributes = sourceAttributes
	return &this
}

// NewSignalGroupingStrategySpecKeyPartWithDefaults instantiates a new SignalGroupingStrategySpecKeyPart object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategySpecKeyPartWithDefaults() *SignalGroupingStrategySpecKeyPart {
	this := SignalGroupingStrategySpecKeyPart{}
	return &this
}

// GetName returns the Name field value.
func (o *SignalGroupingStrategySpecKeyPart) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpecKeyPart) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SignalGroupingStrategySpecKeyPart) SetName(v string) {
	o.Name = v
}

// GetSourceAttributes returns the SourceAttributes field value.
func (o *SignalGroupingStrategySpecKeyPart) GetSourceAttributes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.SourceAttributes
}

// GetSourceAttributesOk returns a tuple with the SourceAttributes field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpecKeyPart) GetSourceAttributesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceAttributes, true
}

// SetSourceAttributes sets field value.
func (o *SignalGroupingStrategySpecKeyPart) SetSourceAttributes(v []string) {
	o.SourceAttributes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategySpecKeyPart) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["name"] = o.Name
	toSerialize["source_attributes"] = o.SourceAttributes

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategySpecKeyPart) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Name             *string   `json:"name"`
		SourceAttributes *[]string `json:"source_attributes"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.SourceAttributes == nil {
		return fmt.Errorf("required field source_attributes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"name", "source_attributes"})
	} else {
		return err
	}
	o.Name = *all.Name
	o.SourceAttributes = *all.SourceAttributes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
