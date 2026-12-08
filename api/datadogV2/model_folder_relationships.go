// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderRelationships Relationships from a notebook folder to its direct contents.
type FolderRelationships struct {
	// Direct notebooks and nested folders contained in a notebook folder.
	Items FolderItemRelationship `json:"items"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFolderRelationships instantiates a new FolderRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderRelationships(items FolderItemRelationship) *FolderRelationships {
	this := FolderRelationships{}
	this.Items = items
	return &this
}

// NewFolderRelationshipsWithDefaults instantiates a new FolderRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderRelationshipsWithDefaults() *FolderRelationships {
	this := FolderRelationships{}
	return &this
}

// GetItems returns the Items field value.
func (o *FolderRelationships) GetItems() FolderItemRelationship {
	if o == nil {
		var ret FolderItemRelationship
		return ret
	}
	return o.Items
}

// GetItemsOk returns a tuple with the Items field value
// and a boolean to check if the value has been set.
func (o *FolderRelationships) GetItemsOk() (*FolderItemRelationship, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Items, true
}

// SetItems sets field value.
func (o *FolderRelationships) SetItems(v FolderItemRelationship) {
	o.Items = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["items"] = o.Items

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Items *FolderItemRelationship `json:"items"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Items == nil {
		return fmt.Errorf("required field items missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"items"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Items.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Items = *all.Items

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
