// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SavedFiltersListMeta Pagination metadata for a saved filters list response.
type SavedFiltersListMeta struct {
	// The page offset used for this response.
	Offset int64 `json:"offset"`
	// The total number of saved filters matching the request, across all pages.
	Total int64 `json:"total"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSavedFiltersListMeta instantiates a new SavedFiltersListMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSavedFiltersListMeta(offset int64, total int64) *SavedFiltersListMeta {
	this := SavedFiltersListMeta{}
	this.Offset = offset
	this.Total = total
	return &this
}

// NewSavedFiltersListMetaWithDefaults instantiates a new SavedFiltersListMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSavedFiltersListMetaWithDefaults() *SavedFiltersListMeta {
	this := SavedFiltersListMeta{}
	return &this
}

// GetOffset returns the Offset field value.
func (o *SavedFiltersListMeta) GetOffset() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Offset
}

// GetOffsetOk returns a tuple with the Offset field value
// and a boolean to check if the value has been set.
func (o *SavedFiltersListMeta) GetOffsetOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Offset, true
}

// SetOffset sets field value.
func (o *SavedFiltersListMeta) SetOffset(v int64) {
	o.Offset = v
}

// GetTotal returns the Total field value.
func (o *SavedFiltersListMeta) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Total
}

// GetTotalOk returns a tuple with the Total field value
// and a boolean to check if the value has been set.
func (o *SavedFiltersListMeta) GetTotalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Total, true
}

// SetTotal sets field value.
func (o *SavedFiltersListMeta) SetTotal(v int64) {
	o.Total = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SavedFiltersListMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["offset"] = o.Offset
	toSerialize["total"] = o.Total

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SavedFiltersListMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Offset *int64 `json:"offset"`
		Total  *int64 `json:"total"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Offset == nil {
		return fmt.Errorf("required field offset missing")
	}
	if all.Total == nil {
		return fmt.Errorf("required field total missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"offset", "total"})
	} else {
		return err
	}
	o.Offset = *all.Offset
	o.Total = *all.Total

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
