// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayDeletionReviewAttributes Selected resource and effects.
type AiGatewayDeletionReviewAttributes struct {
	// All visible dependent changes.
	Effects []AiGatewayDeletionEffect `json:"effects"`
	// Name of the selected provider or route.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAiGatewayDeletionReviewAttributes instantiates a new AiGatewayDeletionReviewAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAiGatewayDeletionReviewAttributes(effects []AiGatewayDeletionEffect, name string) *AiGatewayDeletionReviewAttributes {
	this := AiGatewayDeletionReviewAttributes{}
	this.Effects = effects
	this.Name = name
	return &this
}

// NewAiGatewayDeletionReviewAttributesWithDefaults instantiates a new AiGatewayDeletionReviewAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAiGatewayDeletionReviewAttributesWithDefaults() *AiGatewayDeletionReviewAttributes {
	this := AiGatewayDeletionReviewAttributes{}
	return &this
}

// GetEffects returns the Effects field value.
func (o *AiGatewayDeletionReviewAttributes) GetEffects() []AiGatewayDeletionEffect {
	if o == nil {
		var ret []AiGatewayDeletionEffect
		return ret
	}
	return o.Effects
}

// GetEffectsOk returns a tuple with the Effects field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionReviewAttributes) GetEffectsOk() (*[]AiGatewayDeletionEffect, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Effects, true
}

// SetEffects sets field value.
func (o *AiGatewayDeletionReviewAttributes) SetEffects(v []AiGatewayDeletionEffect) {
	o.Effects = v
}

// GetName returns the Name field value.
func (o *AiGatewayDeletionReviewAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AiGatewayDeletionReviewAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AiGatewayDeletionReviewAttributes) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AiGatewayDeletionReviewAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["effects"] = o.Effects
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AiGatewayDeletionReviewAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Effects *[]AiGatewayDeletionEffect `json:"effects"`
		Name    *string                    `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Effects == nil {
		return fmt.Errorf("required field effects missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"effects", "name"})
	} else {
		return err
	}
	o.Effects = *all.Effects
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
