// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderNullableResourceIdentifier A notebook folder resource identifier, or null when an item has no parent folder.
type FolderNullableResourceIdentifier struct {
	// The parent folder UUID.
	Id uuid.UUID `json:"id"`
	// The JSON:API resource type for notebook folders.
	Type FolderType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderNullableResourceIdentifier instantiates a new FolderNullableResourceIdentifier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderNullableResourceIdentifier(id uuid.UUID, typeVar FolderType) *FolderNullableResourceIdentifier {
	this := FolderNullableResourceIdentifier{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewFolderNullableResourceIdentifierWithDefaults instantiates a new FolderNullableResourceIdentifier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderNullableResourceIdentifierWithDefaults() *FolderNullableResourceIdentifier {
	this := FolderNullableResourceIdentifier{}
	return &this
}

// GetId returns the Id field value.
func (o *FolderNullableResourceIdentifier) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *FolderNullableResourceIdentifier) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *FolderNullableResourceIdentifier) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *FolderNullableResourceIdentifier) GetType() FolderType {
	if o == nil {
		var ret FolderType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FolderNullableResourceIdentifier) GetTypeOk() (*FolderType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FolderNullableResourceIdentifier) SetType(v FolderType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderNullableResourceIdentifier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderNullableResourceIdentifier) UnmarshalJSON(bytes []byte) (err error) {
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

// NullableFolderNullableResourceIdentifier handles when a null is used for FolderNullableResourceIdentifier.
type NullableFolderNullableResourceIdentifier struct {
	value *FolderNullableResourceIdentifier
	isSet bool
}

// Get returns the associated value.
func (v NullableFolderNullableResourceIdentifier) Get() *FolderNullableResourceIdentifier {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableFolderNullableResourceIdentifier) Set(val *FolderNullableResourceIdentifier) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableFolderNullableResourceIdentifier) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableFolderNullableResourceIdentifier) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableFolderNullableResourceIdentifier initializes the struct as if Set has been called.
func NewNullableFolderNullableResourceIdentifier(val *FolderNullableResourceIdentifier) *NullableFolderNullableResourceIdentifier {
	return &NullableFolderNullableResourceIdentifier{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableFolderNullableResourceIdentifier) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableFolderNullableResourceIdentifier) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
