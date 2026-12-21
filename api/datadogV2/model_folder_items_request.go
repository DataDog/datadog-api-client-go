// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FolderItemsRequest Notebook and nested folder resource identifiers for a create, add, or remove operation.
type FolderItemsRequest struct {
	// Notebook and nested folder resource identifiers.
	Data []FolderItemResourceIdentifier `json:"data"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFolderItemsRequest instantiates a new FolderItemsRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFolderItemsRequest(data []FolderItemResourceIdentifier) *FolderItemsRequest {
	this := FolderItemsRequest{}
	this.Data = data
	return &this
}

// NewFolderItemsRequestWithDefaults instantiates a new FolderItemsRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFolderItemsRequestWithDefaults() *FolderItemsRequest {
	this := FolderItemsRequest{}
	return &this
}

// GetData returns the Data field value.
func (o *FolderItemsRequest) GetData() []FolderItemResourceIdentifier {
	if o == nil {
		var ret []FolderItemResourceIdentifier
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *FolderItemsRequest) GetDataOk() (*[]FolderItemResourceIdentifier, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *FolderItemsRequest) SetData(v []FolderItemResourceIdentifier) {
	o.Data = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FolderItemsRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FolderItemsRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]FolderItemResourceIdentifier `json:"data"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	o.Data = *all.Data

	return nil
}
