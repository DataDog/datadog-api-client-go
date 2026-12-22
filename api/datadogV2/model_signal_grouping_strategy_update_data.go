// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyUpdateData A signal grouping strategy update resource.
type SignalGroupingStrategyUpdateData struct {
	// The attributes of a user-defined strategy to update. At least one of `name`, `description` or `spec` is required. `spec` replaces the stored spec as a whole. The API rejects explicit `null` values for `strategy_type`, `name`, `description`, `spec`, `spec.related` and `spec.related.lookback`. `definition` is read-only, and sending it returns a 400 `invalid_field` error.
	Attributes SignalGroupingStrategyUpdateAttributes `json:"attributes"`
	// The strategy identifier. It must match the identifier in the request path.
	Id string `json:"id"`
	// The signal grouping strategy resource type.
	Type SignalGroupingStrategiesType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyUpdateData instantiates a new SignalGroupingStrategyUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyUpdateData(attributes SignalGroupingStrategyUpdateAttributes, id string, typeVar SignalGroupingStrategiesType) *SignalGroupingStrategyUpdateData {
	this := SignalGroupingStrategyUpdateData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewSignalGroupingStrategyUpdateDataWithDefaults instantiates a new SignalGroupingStrategyUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyUpdateDataWithDefaults() *SignalGroupingStrategyUpdateData {
	this := SignalGroupingStrategyUpdateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *SignalGroupingStrategyUpdateData) GetAttributes() SignalGroupingStrategyUpdateAttributes {
	if o == nil {
		var ret SignalGroupingStrategyUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateData) GetAttributesOk() (*SignalGroupingStrategyUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *SignalGroupingStrategyUpdateData) SetAttributes(v SignalGroupingStrategyUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *SignalGroupingStrategyUpdateData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *SignalGroupingStrategyUpdateData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *SignalGroupingStrategyUpdateData) GetType() SignalGroupingStrategiesType {
	if o == nil {
		var ret SignalGroupingStrategiesType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateData) GetTypeOk() (*SignalGroupingStrategiesType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SignalGroupingStrategyUpdateData) SetType(v SignalGroupingStrategiesType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyUpdateData) MarshalJSON() ([]byte, error) {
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
func (o *SignalGroupingStrategyUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *SignalGroupingStrategyUpdateAttributes `json:"attributes"`
		Id         *string                                 `json:"id"`
		Type       *SignalGroupingStrategiesType           `json:"type"`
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
