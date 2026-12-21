// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderItemParentRequest Request to move, file, or detach a notebook or folder by updating its parent relationship.
type FolderItemParentRequest struct {
	// A notebook folder resource identifier, or null when an item has no parent folder.
	Data NullableFolderNullableResourceIdentifier `json:"data"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderItemParentRequest instantiates a new FolderItemParentRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderItemParentRequest(data NullableFolderNullableResourceIdentifier) *FolderItemParentRequest {
	this := FolderItemParentRequest{}
	this.Data = data
	return &this
}

// NewFolderItemParentRequestWithDefaults instantiates a new FolderItemParentRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderItemParentRequestWithDefaults() *FolderItemParentRequest {
	this := FolderItemParentRequest{}
	return &this
}

// GetData returns the Data field value.
// If the value is explicit nil, the zero value for FolderNullableResourceIdentifier will be returned.
func (o *FolderItemParentRequest) GetData() FolderNullableResourceIdentifier {
	if o == nil || o.Data.Get() == nil {
		var ret FolderNullableResourceIdentifier
		return ret
	}
	return *o.Data.Get()
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *FolderItemParentRequest) GetDataOk() (*FolderNullableResourceIdentifier, bool) {
	if o == nil {
		return nil, false
	}
	return o.Data.Get(), o.Data.IsSet()
}

// SetData sets field value.
func (o *FolderItemParentRequest) SetData(v FolderNullableResourceIdentifier) {
	o.Data.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderItemParentRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data.Get()
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderItemParentRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data NullableFolderNullableResourceIdentifier `json:"data"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.Data.IsSet() {
		return fmt.Errorf("required field data missing")
	}
	o.Data = all.Data

	return nil
}
