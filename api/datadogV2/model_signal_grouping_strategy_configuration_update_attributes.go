// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyConfigurationUpdateAttributes Values used to create or update a stored strategy configuration.
type SignalGroupingStrategyConfigurationUpdateAttributes struct {
	// An object in a strategy configuration or configuration schema.
	Values map[string]interface{} `json:"values"`
	// The current stored configuration version. Omit it to create the configuration, and send it to update the configuration. The API returns a 409 `version_conflict` error if it is omitted while a configuration exists, or if it does not match the stored version.
	Version *int64 `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyConfigurationUpdateAttributes instantiates a new SignalGroupingStrategyConfigurationUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyConfigurationUpdateAttributes(values map[string]interface{}) *SignalGroupingStrategyConfigurationUpdateAttributes {
	this := SignalGroupingStrategyConfigurationUpdateAttributes{}
	this.Values = values
	return &this
}

// NewSignalGroupingStrategyConfigurationUpdateAttributesWithDefaults instantiates a new SignalGroupingStrategyConfigurationUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyConfigurationUpdateAttributesWithDefaults() *SignalGroupingStrategyConfigurationUpdateAttributes {
	this := SignalGroupingStrategyConfigurationUpdateAttributes{}
	return &this
}

// GetValues returns the Values field value.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) GetValues() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Values
}

// GetValuesOk returns a tuple with the Values field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) GetValuesOk() (*map[string]interface{}, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Values, true
}

// SetValues sets field value.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) SetValues(v map[string]interface{}) {
	o.Values = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) GetVersion() int64 {
	if o == nil || o.Version == nil {
		var ret int64
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) GetVersionOk() (*int64, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given int64 and assigns it to the Version field.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) SetVersion(v int64) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyConfigurationUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["values"] = o.Values
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyConfigurationUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Values  *map[string]interface{} `json:"values"`
		Version *int64                  `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Values == nil {
		return fmt.Errorf("required field values missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"values", "version"})
	} else {
		return err
	}
	o.Values = *all.Values
	o.Version = all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
