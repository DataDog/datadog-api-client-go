// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformConnectionsResponse Response document.
type ActionPlatformConnectionsResponse struct {
	// Returned resources.
	Data []ActionPlatformConnection `json:"data"`
	// Included related resources.
	Included []map[string]interface{} `json:"included,omitempty"`
	// Connection list metadata. Counts are returned directly in metadata, without a page wrapper.
	Meta *ActionPlatformConnectionsMeta `json:"meta,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformConnectionsResponse instantiates a new ActionPlatformConnectionsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformConnectionsResponse(data []ActionPlatformConnection) *ActionPlatformConnectionsResponse {
	this := ActionPlatformConnectionsResponse{}
	this.Data = data
	return &this
}

// NewActionPlatformConnectionsResponseWithDefaults instantiates a new ActionPlatformConnectionsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformConnectionsResponseWithDefaults() *ActionPlatformConnectionsResponse {
	this := ActionPlatformConnectionsResponse{}
	return &this
}

// GetData returns the Data field value.
func (o *ActionPlatformConnectionsResponse) GetData() []ActionPlatformConnection {
	if o == nil {
		var ret []ActionPlatformConnection
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionsResponse) GetDataOk() (*[]ActionPlatformConnection, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *ActionPlatformConnectionsResponse) SetData(v []ActionPlatformConnection) {
	o.Data = v
}

// GetIncluded returns the Included field value if set, zero value otherwise.
func (o *ActionPlatformConnectionsResponse) GetIncluded() []map[string]interface{} {
	if o == nil || o.Included == nil {
		var ret []map[string]interface{}
		return ret
	}
	return o.Included
}

// GetIncludedOk returns a tuple with the Included field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionsResponse) GetIncludedOk() (*[]map[string]interface{}, bool) {
	if o == nil || o.Included == nil {
		return nil, false
	}
	return &o.Included, true
}

// HasIncluded returns a boolean if a field has been set.
func (o *ActionPlatformConnectionsResponse) HasIncluded() bool {
	return o != nil && o.Included != nil
}

// SetIncluded gets a reference to the given []map[string]interface{} and assigns it to the Included field.
func (o *ActionPlatformConnectionsResponse) SetIncluded(v []map[string]interface{}) {
	o.Included = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *ActionPlatformConnectionsResponse) GetMeta() ActionPlatformConnectionsMeta {
	if o == nil || o.Meta == nil {
		var ret ActionPlatformConnectionsMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionsResponse) GetMetaOk() (*ActionPlatformConnectionsMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *ActionPlatformConnectionsResponse) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given ActionPlatformConnectionsMeta and assigns it to the Meta field.
func (o *ActionPlatformConnectionsResponse) SetMeta(v ActionPlatformConnectionsMeta) {
	o.Meta = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformConnectionsResponse) MarshalJSON() ([]byte, error) {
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
func (o *ActionPlatformConnectionsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data     *[]ActionPlatformConnection    `json:"data"`
		Included []map[string]interface{}       `json:"included,omitempty"`
		Meta     *ActionPlatformConnectionsMeta `json:"meta,omitempty"`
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
	o.Data = *all.Data
	o.Included = all.Included
	if all.Meta != nil && all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = all.Meta

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
