// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorsAttributes Attributes describing what contributes to an entity's risk score.
type EntityRiskContributorsAttributes struct {
	// Cloud SIEM-specific scoring data for the entity.
	Custom EntityRiskContributorsCustom `json:"custom"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskContributorsAttributes instantiates a new EntityRiskContributorsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskContributorsAttributes(custom EntityRiskContributorsCustom) *EntityRiskContributorsAttributes {
	this := EntityRiskContributorsAttributes{}
	this.Custom = custom
	return &this
}

// NewEntityRiskContributorsAttributesWithDefaults instantiates a new EntityRiskContributorsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskContributorsAttributesWithDefaults() *EntityRiskContributorsAttributes {
	this := EntityRiskContributorsAttributes{}
	return &this
}

// GetCustom returns the Custom field value.
func (o *EntityRiskContributorsAttributes) GetCustom() EntityRiskContributorsCustom {
	if o == nil {
		var ret EntityRiskContributorsCustom
		return ret
	}
	return o.Custom
}

// GetCustomOk returns a tuple with the Custom field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorsAttributes) GetCustomOk() (*EntityRiskContributorsCustom, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Custom, true
}

// SetCustom sets field value.
func (o *EntityRiskContributorsAttributes) SetCustom(v EntityRiskContributorsCustom) {
	o.Custom = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskContributorsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["custom"] = o.Custom

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskContributorsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Custom *EntityRiskContributorsCustom `json:"custom"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Custom == nil {
		return fmt.Errorf("required field custom missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"custom"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Custom.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Custom = *all.Custom

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
