// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderResourceIdentifier A notebook folder resource identifier.
type FolderResourceIdentifier struct {
	// The nested folder UUID.
	Id uuid.UUID `json:"id"`
	// The JSON:API resource type for notebook folders.
	Type FolderType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderResourceIdentifier instantiates a new FolderResourceIdentifier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderResourceIdentifier(id uuid.UUID, typeVar FolderType) *FolderResourceIdentifier {
	this := FolderResourceIdentifier{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewFolderResourceIdentifierWithDefaults instantiates a new FolderResourceIdentifier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderResourceIdentifierWithDefaults() *FolderResourceIdentifier {
	this := FolderResourceIdentifier{}
	return &this
}

// GetId returns the Id field value.
func (o *FolderResourceIdentifier) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *FolderResourceIdentifier) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *FolderResourceIdentifier) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *FolderResourceIdentifier) GetType() FolderType {
	if o == nil {
		var ret FolderType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FolderResourceIdentifier) GetTypeOk() (*FolderType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FolderResourceIdentifier) SetType(v FolderType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderResourceIdentifier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderResourceIdentifier) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *uuid.UUID  `json:"id"`
		Type *FolderType `json:"type"`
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

	hasInvalidField := false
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
