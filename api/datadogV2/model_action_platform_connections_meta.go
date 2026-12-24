// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformConnectionsMeta Connection list metadata. Counts are returned directly in metadata, without a page wrapper.
type ActionPlatformConnectionsMeta struct {
	// Counts by integration.
	IntegrationCounts datadog.NullableList[ActionPlatformIntegrationCount] `json:"integration_counts"`
	// Total number of connections.
	Total int64 `json:"total"`
	// Number of filtered connections.
	TotalFiltered int64 `json:"total_filtered"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformConnectionsMeta instantiates a new ActionPlatformConnectionsMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformConnectionsMeta(integrationCounts datadog.NullableList[ActionPlatformIntegrationCount], total int64, totalFiltered int64) *ActionPlatformConnectionsMeta {
	this := ActionPlatformConnectionsMeta{}
	this.IntegrationCounts = integrationCounts
	this.Total = total
	this.TotalFiltered = totalFiltered
	return &this
}

// NewActionPlatformConnectionsMetaWithDefaults instantiates a new ActionPlatformConnectionsMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformConnectionsMetaWithDefaults() *ActionPlatformConnectionsMeta {
	this := ActionPlatformConnectionsMeta{}
	return &this
}

// GetIntegrationCounts returns the IntegrationCounts field value.
// If the value is explicit nil, the zero value for []ActionPlatformIntegrationCount will be returned.
func (o *ActionPlatformConnectionsMeta) GetIntegrationCounts() []ActionPlatformIntegrationCount {
	if o == nil || o.IntegrationCounts.Get() == nil {
		var ret []ActionPlatformIntegrationCount
		return ret
	}
	return *o.IntegrationCounts.Get()
}

// GetIntegrationCountsOk returns a tuple with the IntegrationCounts field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ActionPlatformConnectionsMeta) GetIntegrationCountsOk() (*[]ActionPlatformIntegrationCount, bool) {
	if o == nil {
		return nil, false
	}
	return o.IntegrationCounts.Get(), o.IntegrationCounts.IsSet()
}

// SetIntegrationCounts sets field value.
func (o *ActionPlatformConnectionsMeta) SetIntegrationCounts(v []ActionPlatformIntegrationCount) {
	o.IntegrationCounts.Set(&v)
}

// GetTotal returns the Total field value.
func (o *ActionPlatformConnectionsMeta) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Total
}

// GetTotalOk returns a tuple with the Total field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionsMeta) GetTotalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Total, true
}

// SetTotal sets field value.
func (o *ActionPlatformConnectionsMeta) SetTotal(v int64) {
	o.Total = v
}

// GetTotalFiltered returns the TotalFiltered field value.
func (o *ActionPlatformConnectionsMeta) GetTotalFiltered() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TotalFiltered
}

// GetTotalFilteredOk returns a tuple with the TotalFiltered field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionsMeta) GetTotalFilteredOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalFiltered, true
}

// SetTotalFiltered sets field value.
func (o *ActionPlatformConnectionsMeta) SetTotalFiltered(v int64) {
	o.TotalFiltered = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformConnectionsMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["integration_counts"] = o.IntegrationCounts.Get()
	toSerialize["total"] = o.Total
	toSerialize["total_filtered"] = o.TotalFiltered

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformConnectionsMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		IntegrationCounts datadog.NullableList[ActionPlatformIntegrationCount] `json:"integration_counts"`
		Total             *int64                                               `json:"total"`
		TotalFiltered     *int64                                               `json:"total_filtered"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.IntegrationCounts.IsSet() {
		return fmt.Errorf("required field integration_counts missing")
	}
	if all.Total == nil {
		return fmt.Errorf("required field total missing")
	}
	if all.TotalFiltered == nil {
		return fmt.Errorf("required field total_filtered missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"integration_counts", "total", "total_filtered"})
	} else {
		return err
	}
	o.IntegrationCounts = all.IntegrationCounts
	o.Total = *all.Total
	o.TotalFiltered = *all.TotalFiltered

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
