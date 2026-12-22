// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyKeyPart A value extracted from the triggering security signal for the query template.
type SignalGroupingStrategyKeyPart struct {
	// The variable name used in the strategy query template.
	Name string `json:"name"`
	// Security signal attributes checked to resolve the variable.
	SourceAttributes []string `json:"source_attributes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyKeyPart instantiates a new SignalGroupingStrategyKeyPart object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyKeyPart(name string, sourceAttributes []string) *SignalGroupingStrategyKeyPart {
	this := SignalGroupingStrategyKeyPart{}
	this.Name = name
	this.SourceAttributes = sourceAttributes
	return &this
}

// NewSignalGroupingStrategyKeyPartWithDefaults instantiates a new SignalGroupingStrategyKeyPart object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyKeyPartWithDefaults() *SignalGroupingStrategyKeyPart {
	this := SignalGroupingStrategyKeyPart{}
	return &this
}

// GetName returns the Name field value.
func (o *SignalGroupingStrategyKeyPart) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyKeyPart) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SignalGroupingStrategyKeyPart) SetName(v string) {
	o.Name = v
}

// GetSourceAttributes returns the SourceAttributes field value.
func (o *SignalGroupingStrategyKeyPart) GetSourceAttributes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.SourceAttributes
}

// GetSourceAttributesOk returns a tuple with the SourceAttributes field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyKeyPart) GetSourceAttributesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SourceAttributes, true
}

// SetSourceAttributes sets field value.
func (o *SignalGroupingStrategyKeyPart) SetSourceAttributes(v []string) {
	o.SourceAttributes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyKeyPart) MarshalJSON() ([]byte, error) {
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
func (o *SignalGroupingStrategyKeyPart) UnmarshalJSON(bytes []byte) (err error) {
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
