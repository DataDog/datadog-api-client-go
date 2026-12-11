// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderUpdateData Data for updating a notebook folder.
type FolderUpdateData struct {
	// Attributes to update on an existing notebook folder. At least one property must be provided.
	Attributes FolderUpdateAttributes `json:"attributes"`
	// The notebook folder UUID. This must match the UUID in the request path.
	Id uuid.UUID `json:"id"`
	// The JSON:API resource type for notebook folders.
	Type FolderType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderUpdateData instantiates a new FolderUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderUpdateData(attributes FolderUpdateAttributes, id uuid.UUID, typeVar FolderType) *FolderUpdateData {
	this := FolderUpdateData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewFolderUpdateDataWithDefaults instantiates a new FolderUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderUpdateDataWithDefaults() *FolderUpdateData {
	this := FolderUpdateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *FolderUpdateData) GetAttributes() FolderUpdateAttributes {
	if o == nil {
		var ret FolderUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *FolderUpdateData) GetAttributesOk() (*FolderUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *FolderUpdateData) SetAttributes(v FolderUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *FolderUpdateData) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *FolderUpdateData) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *FolderUpdateData) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *FolderUpdateData) GetType() FolderType {
	if o == nil {
		var ret FolderType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FolderUpdateData) GetTypeOk() (*FolderType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FolderUpdateData) SetType(v FolderType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderUpdateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *FolderUpdateAttributes `json:"attributes"`
		Id         *uuid.UUID              `json:"id"`
		Type       *FolderType             `json:"type"`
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

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
