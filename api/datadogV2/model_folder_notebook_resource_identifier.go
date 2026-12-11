// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderNotebookResourceIdentifier A notebook resource identifier.
type FolderNotebookResourceIdentifier struct {
	// The notebook ID.
	Id string `json:"id"`
	// The JSON:API resource type for notebooks.
	Type FolderNotebookType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderNotebookResourceIdentifier instantiates a new FolderNotebookResourceIdentifier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderNotebookResourceIdentifier(id string, typeVar FolderNotebookType) *FolderNotebookResourceIdentifier {
	this := FolderNotebookResourceIdentifier{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewFolderNotebookResourceIdentifierWithDefaults instantiates a new FolderNotebookResourceIdentifier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderNotebookResourceIdentifierWithDefaults() *FolderNotebookResourceIdentifier {
	this := FolderNotebookResourceIdentifier{}
	return &this
}

// GetId returns the Id field value.
func (o *FolderNotebookResourceIdentifier) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *FolderNotebookResourceIdentifier) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *FolderNotebookResourceIdentifier) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *FolderNotebookResourceIdentifier) GetType() FolderNotebookType {
	if o == nil {
		var ret FolderNotebookType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FolderNotebookResourceIdentifier) GetTypeOk() (*FolderNotebookType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FolderNotebookResourceIdentifier) SetType(v FolderNotebookType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderNotebookResourceIdentifier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderNotebookResourceIdentifier) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *string             `json:"id"`
		Type *FolderNotebookType `json:"type"`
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
