// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderCreateRelationships Existing notebooks and folders to add to the new folder.
type FolderCreateRelationships struct {
	// Notebook and nested folder resource identifiers for a create, add, or remove operation.
	Items *FolderItemsRequest `json:"items,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderCreateRelationships instantiates a new FolderCreateRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderCreateRelationships() *FolderCreateRelationships {
	this := FolderCreateRelationships{}
	return &this
}

// NewFolderCreateRelationshipsWithDefaults instantiates a new FolderCreateRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderCreateRelationshipsWithDefaults() *FolderCreateRelationships {
	this := FolderCreateRelationships{}
	return &this
}

// GetItems returns the Items field value if set, zero value otherwise.
func (o *FolderCreateRelationships) GetItems() FolderItemsRequest {
	if o == nil || o.Items == nil {
		var ret FolderItemsRequest
		return ret
	}
	return *o.Items
}

// GetItemsOk returns a tuple with the Items field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FolderCreateRelationships) GetItemsOk() (*FolderItemsRequest, bool) {
	if o == nil || o.Items == nil {
		return nil, false
	}
	return o.Items, true
}

// HasItems returns a boolean if a field has been set.
func (o *FolderCreateRelationships) HasItems() bool {
	return o != nil && o.Items != nil
}

// SetItems gets a reference to the given FolderItemsRequest and assigns it to the Items field.
func (o *FolderCreateRelationships) SetItems(v FolderItemsRequest) {
	o.Items = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderCreateRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Items != nil {
		toSerialize["items"] = o.Items
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderCreateRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Items *FolderItemsRequest `json:"items,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	hasInvalidField := false
	if all.Items != nil && all.Items.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Items = all.Items

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
