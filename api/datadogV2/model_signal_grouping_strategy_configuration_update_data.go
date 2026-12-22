// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyConfigurationUpdateData A signal grouping strategy configuration update resource.
type SignalGroupingStrategyConfigurationUpdateData struct {
	// Values used to create or update a stored strategy configuration.
	Attributes SignalGroupingStrategyConfigurationUpdateAttributes `json:"attributes"`
	// The strategy identifier. It must match the identifier in the request path.
	Id string `json:"id"`
	// The signal grouping strategy configuration resource type.
	Type SignalGroupingStrategiesConfigurationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyConfigurationUpdateData instantiates a new SignalGroupingStrategyConfigurationUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyConfigurationUpdateData(attributes SignalGroupingStrategyConfigurationUpdateAttributes, id string, typeVar SignalGroupingStrategiesConfigurationType) *SignalGroupingStrategyConfigurationUpdateData {
	this := SignalGroupingStrategyConfigurationUpdateData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewSignalGroupingStrategyConfigurationUpdateDataWithDefaults instantiates a new SignalGroupingStrategyConfigurationUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyConfigurationUpdateDataWithDefaults() *SignalGroupingStrategyConfigurationUpdateData {
	this := SignalGroupingStrategyConfigurationUpdateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetAttributes() SignalGroupingStrategyConfigurationUpdateAttributes {
	if o == nil {
		var ret SignalGroupingStrategyConfigurationUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetAttributesOk() (*SignalGroupingStrategyConfigurationUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) SetAttributes(v SignalGroupingStrategyConfigurationUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetType() SignalGroupingStrategiesConfigurationType {
	if o == nil {
		var ret SignalGroupingStrategiesConfigurationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfigurationUpdateData) GetTypeOk() (*SignalGroupingStrategiesConfigurationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SignalGroupingStrategyConfigurationUpdateData) SetType(v SignalGroupingStrategiesConfigurationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyConfigurationUpdateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyConfigurationUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *SignalGroupingStrategyConfigurationUpdateAttributes `json:"attributes"`
		Id         *string                                              `json:"id"`
		Type       *SignalGroupingStrategiesConfigurationType           `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
