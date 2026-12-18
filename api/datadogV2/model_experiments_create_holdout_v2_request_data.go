// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsCreateHoldoutV2RequestData Holdout creation resource object.
type ExperimentsCreateHoldoutV2RequestData struct {
	// Attributes for creating a holdout. `uses_datadog_feature_flags` defaults to `true` when omitted.
	Attributes ExperimentsCreateHoldoutV2RequestDataAttributes `json:"attributes"`
	// Holdouts resource type.
	Type ExperimentsHoldoutV2DTODataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsCreateHoldoutV2RequestData instantiates a new ExperimentsCreateHoldoutV2RequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsCreateHoldoutV2RequestData(attributes ExperimentsCreateHoldoutV2RequestDataAttributes, typeVar ExperimentsHoldoutV2DTODataType) *ExperimentsCreateHoldoutV2RequestData {
	this := ExperimentsCreateHoldoutV2RequestData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewExperimentsCreateHoldoutV2RequestDataWithDefaults instantiates a new ExperimentsCreateHoldoutV2RequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsCreateHoldoutV2RequestDataWithDefaults() *ExperimentsCreateHoldoutV2RequestData {
	this := ExperimentsCreateHoldoutV2RequestData{}
	var typeVar ExperimentsHoldoutV2DTODataType = EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *ExperimentsCreateHoldoutV2RequestData) GetAttributes() ExperimentsCreateHoldoutV2RequestDataAttributes {
	if o == nil {
		var ret ExperimentsCreateHoldoutV2RequestDataAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateHoldoutV2RequestData) GetAttributesOk() (*ExperimentsCreateHoldoutV2RequestDataAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *ExperimentsCreateHoldoutV2RequestData) SetAttributes(v ExperimentsCreateHoldoutV2RequestDataAttributes) {
	o.Attributes = v
}

// GetType returns the Type field value.
func (o *ExperimentsCreateHoldoutV2RequestData) GetType() ExperimentsHoldoutV2DTODataType {
	if o == nil {
		var ret ExperimentsHoldoutV2DTODataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateHoldoutV2RequestData) GetTypeOk() (*ExperimentsHoldoutV2DTODataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ExperimentsCreateHoldoutV2RequestData) SetType(v ExperimentsHoldoutV2DTODataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsCreateHoldoutV2RequestData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsCreateHoldoutV2RequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *ExperimentsCreateHoldoutV2RequestDataAttributes `json:"attributes"`
		Type       *ExperimentsHoldoutV2DTODataType                 `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Attributes = *all.Attributes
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
