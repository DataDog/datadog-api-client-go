// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformCatalogBundleResponse Response document.
type ActionPlatformCatalogBundleResponse struct {
	// Action bundle resource.
	Data ActionPlatformCatalogBundle `json:"data"`
	// Included related resources.
	Included []map[string]interface{} `json:"included,omitempty"`
	// Pagination and integration count metadata.
	Meta map[string]interface{} `json:"meta,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformCatalogBundleResponse instantiates a new ActionPlatformCatalogBundleResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformCatalogBundleResponse(data ActionPlatformCatalogBundle) *ActionPlatformCatalogBundleResponse {
	this := ActionPlatformCatalogBundleResponse{}
	this.Data = data
	return &this
}

// NewActionPlatformCatalogBundleResponseWithDefaults instantiates a new ActionPlatformCatalogBundleResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformCatalogBundleResponseWithDefaults() *ActionPlatformCatalogBundleResponse {
	this := ActionPlatformCatalogBundleResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *ActionPlatformCatalogBundleResponse) GetData() ActionPlatformCatalogBundle {
	if o == nil {
		var ret ActionPlatformCatalogBundle
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleResponse) GetDataOk() (*ActionPlatformCatalogBundle, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *ActionPlatformCatalogBundleResponse) SetData(v ActionPlatformCatalogBundle) {
	o.Data = v
}

// GetIncluded returns the Included field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleResponse) GetIncluded() []map[string]interface{} {
	if o == nil || o.Included == nil {
		var ret []map[string]interface{}
		return ret
	}
	return o.Included
}

// GetIncludedOk returns a tuple with the Included field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleResponse) GetIncludedOk() (*[]map[string]interface{}, bool) {
	if o == nil || o.Included == nil {
		return nil, false
	}
	return &o.Included, true
}

// HasIncluded returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleResponse) HasIncluded() bool {
	return o != nil && o.Included != nil
}

// SetIncluded gets a reference to the given []map[string]interface{} and assigns it to the Included field.
func (o *ActionPlatformCatalogBundleResponse) SetIncluded(v []map[string]interface{}) {
	o.Included = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *ActionPlatformCatalogBundleResponse) GetMeta() map[string]interface{} {
	if o == nil || o.Meta == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCatalogBundleResponse) GetMetaOk() (*map[string]interface{}, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return &o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *ActionPlatformCatalogBundleResponse) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given map[string]interface{} and assigns it to the Meta field.
func (o *ActionPlatformCatalogBundleResponse) SetMeta(v map[string]interface{}) {
	o.Meta = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformCatalogBundleResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data
	if o.Included != nil {
		toSerialize["included"] = o.Included
	}
	if o.Meta != nil {
		toSerialize["meta"] = o.Meta
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformCatalogBundleResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data     *ActionPlatformCatalogBundle `json:"data"`
		Included []map[string]interface{}     `json:"included,omitempty"`
		Meta     map[string]interface{}       `json:"meta,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data", "included", "meta"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = *all.Data
	o.Included = all.Included
	o.Meta = all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
