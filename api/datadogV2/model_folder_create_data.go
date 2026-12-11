// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderCreateData Data for creating a notebook folder.
type FolderCreateData struct {
	// Attributes for a new notebook folder.
	Attributes FolderCreateAttributes `json:"attributes"`
	// Existing notebooks and folders to add to the new folder.
	Relationships *FolderCreateRelationships `json:"relationships,omitempty"`
	// The JSON:API resource type for notebook folders.
	Type FolderType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderCreateData instantiates a new FolderCreateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderCreateData(attributes FolderCreateAttributes, typeVar FolderType) *FolderCreateData {
	this := FolderCreateData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewFolderCreateDataWithDefaults instantiates a new FolderCreateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderCreateDataWithDefaults() *FolderCreateData {
	this := FolderCreateData{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *FolderCreateData) GetAttributes() FolderCreateAttributes {
	if o == nil {
		var ret FolderCreateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *FolderCreateData) GetAttributesOk() (*FolderCreateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *FolderCreateData) SetAttributes(v FolderCreateAttributes) {
	o.Attributes = v
}

// GetRelationships returns the Relationships field value if set, zero value otherwise.
func (o *FolderCreateData) GetRelationships() FolderCreateRelationships {
	if o == nil || o.Relationships == nil {
		var ret FolderCreateRelationships
		return ret
	}
	return *o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FolderCreateData) GetRelationshipsOk() (*FolderCreateRelationships, bool) {
	if o == nil || o.Relationships == nil {
		return nil, false
	}
	return o.Relationships, true
}

// HasRelationships returns a boolean if a field has been set.
func (o *FolderCreateData) HasRelationships() bool {
	return o != nil && o.Relationships != nil
}

// SetRelationships gets a reference to the given FolderCreateRelationships and assigns it to the Relationships field.
func (o *FolderCreateData) SetRelationships(v FolderCreateRelationships) {
	o.Relationships = &v
}

// GetType returns the Type field value.
func (o *FolderCreateData) GetType() FolderType {
	if o == nil {
		var ret FolderType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FolderCreateData) GetTypeOk() (*FolderType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FolderCreateData) SetType(v FolderType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderCreateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	if o.Relationships != nil {
		toSerialize["relationships"] = o.Relationships
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderCreateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *FolderCreateAttributes    `json:"attributes"`
		Relationships *FolderCreateRelationships `json:"relationships,omitempty"`
		Type          *FolderType                `json:"type"`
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

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	if all.Relationships != nil && all.Relationships.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Relationships = all.Relationships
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
