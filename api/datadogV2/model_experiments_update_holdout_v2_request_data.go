// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsUpdateHoldoutV2RequestData Holdout update resource object.
type ExperimentsUpdateHoldoutV2RequestData struct {
	// Fields to update on a holdout. Omitted fields do not change; supplied lists replace their contents.
	Attributes ExperimentsUpdateHoldoutV2RequestDataAttributes `json:"attributes"`
	// UUID of the holdout. Must match `holdout_id` in the path.
	Id uuid.UUID `json:"id"`
	// Holdouts resource type.
	Type ExperimentsHoldoutV2DTODataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsUpdateHoldoutV2RequestData instantiates a new ExperimentsUpdateHoldoutV2RequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsUpdateHoldoutV2RequestData(attributes ExperimentsUpdateHoldoutV2RequestDataAttributes, id uuid.UUID, typeVar ExperimentsHoldoutV2DTODataType) *ExperimentsUpdateHoldoutV2RequestData {
	this := ExperimentsUpdateHoldoutV2RequestData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewExperimentsUpdateHoldoutV2RequestDataWithDefaults instantiates a new ExperimentsUpdateHoldoutV2RequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsUpdateHoldoutV2RequestDataWithDefaults() *ExperimentsUpdateHoldoutV2RequestData {
	this := ExperimentsUpdateHoldoutV2RequestData{}
	var typeVar ExperimentsHoldoutV2DTODataType = EXPERIMENTSHOLDOUTV2DTODATATYPE_HOLDOUTS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetAttributes() ExperimentsUpdateHoldoutV2RequestDataAttributes {
	if o == nil {
		var ret ExperimentsUpdateHoldoutV2RequestDataAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetAttributesOk() (*ExperimentsUpdateHoldoutV2RequestDataAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) SetAttributes(v ExperimentsUpdateHoldoutV2RequestDataAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetType() ExperimentsHoldoutV2DTODataType {
	if o == nil {
		var ret ExperimentsHoldoutV2DTODataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestData) GetTypeOk() (*ExperimentsHoldoutV2DTODataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ExperimentsUpdateHoldoutV2RequestData) SetType(v ExperimentsHoldoutV2DTODataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsUpdateHoldoutV2RequestData) MarshalJSON() ([]byte, error) {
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
func (o *ExperimentsUpdateHoldoutV2RequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *ExperimentsUpdateHoldoutV2RequestDataAttributes `json:"attributes"`
		Id         *uuid.UUID                                       `json:"id"`
		Type       *ExperimentsHoldoutV2DTODataType                 `json:"type"`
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
