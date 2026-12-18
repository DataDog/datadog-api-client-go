// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutV2DTOData Holdout resource object.
type ExperimentsHoldoutV2DTOData struct {
	// Attributes of a holdout record.
	Attributes *ExperimentsHoldoutV2DTODataAttributes `json:"attributes,omitempty"`
	// UUID of the holdout.
	Id uuid.UUID `json:"id"`
	// Holdouts resource type.
	Type ExperimentsHoldoutV2DTODataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutV2DTOData instantiates a new ExperimentsHoldoutV2DTOData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutV2DTOData(id uuid.UUID, typeVar ExperimentsHoldoutV2DTODataType) *ExperimentsHoldoutV2DTOData {
	this := ExperimentsHoldoutV2DTOData{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewExperimentsHoldoutV2DTODataWithDefaults instantiates a new ExperimentsHoldoutV2DTOData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutV2DTODataWithDefaults() *ExperimentsHoldoutV2DTOData {
	this := ExperimentsHoldoutV2DTOData{}
	var typeVar ExperimentsHoldoutV2DTODataType = EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTOData) GetAttributes() ExperimentsHoldoutV2DTODataAttributes {
	if o == nil || o.Attributes == nil {
		var ret ExperimentsHoldoutV2DTODataAttributes
		return ret
	}
	return *o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTOData) GetAttributesOk() (*ExperimentsHoldoutV2DTODataAttributes, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTOData) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given ExperimentsHoldoutV2DTODataAttributes and assigns it to the Attributes field.
func (o *ExperimentsHoldoutV2DTOData) SetAttributes(v ExperimentsHoldoutV2DTODataAttributes) {
	o.Attributes = &v
}

// GetId returns the Id field value.
func (o *ExperimentsHoldoutV2DTOData) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTOData) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ExperimentsHoldoutV2DTOData) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *ExperimentsHoldoutV2DTOData) GetType() ExperimentsHoldoutV2DTODataType {
	if o == nil {
		var ret ExperimentsHoldoutV2DTODataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTOData) GetTypeOk() (*ExperimentsHoldoutV2DTODataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ExperimentsHoldoutV2DTOData) SetType(v ExperimentsHoldoutV2DTODataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutV2DTOData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Attributes != nil {
		toSerialize["attributes"] = o.Attributes
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutV2DTOData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *ExperimentsHoldoutV2DTODataAttributes `json:"attributes,omitempty"`
		Id         *uuid.UUID                             `json:"id"`
		Type       *ExperimentsHoldoutV2DTODataType       `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	if all.Attributes != nil && all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = all.Attributes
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
