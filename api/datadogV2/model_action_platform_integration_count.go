// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformIntegrationCount Counts for an integration.
type ActionPlatformIntegrationCount struct {
	// Filtered count.
	FilteredCount int64 `json:"filtered_count"`
	// Integration name.
	IntegrationType string `json:"integration_type"`
	// Total count.
	TotalCount int64 `json:"total_count"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformIntegrationCount instantiates a new ActionPlatformIntegrationCount object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformIntegrationCount(filteredCount int64, integrationType string, totalCount int64) *ActionPlatformIntegrationCount {
	this := ActionPlatformIntegrationCount{}
	this.FilteredCount = filteredCount
	this.IntegrationType = integrationType
	this.TotalCount = totalCount
	return &this
}

// NewActionPlatformIntegrationCountWithDefaults instantiates a new ActionPlatformIntegrationCount object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformIntegrationCountWithDefaults() *ActionPlatformIntegrationCount {
	this := ActionPlatformIntegrationCount{}
	return &this
}

// GetFilteredCount returns the FilteredCount field value.
func (o *ActionPlatformIntegrationCount) GetFilteredCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FilteredCount
}

// GetFilteredCountOk returns a tuple with the FilteredCount field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformIntegrationCount) GetFilteredCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FilteredCount, true
}

// SetFilteredCount sets field value.
func (o *ActionPlatformIntegrationCount) SetFilteredCount(v int64) {
	o.FilteredCount = v
}

// GetIntegrationType returns the IntegrationType field value.
func (o *ActionPlatformIntegrationCount) GetIntegrationType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.IntegrationType
}

// GetIntegrationTypeOk returns a tuple with the IntegrationType field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformIntegrationCount) GetIntegrationTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IntegrationType, true
}

// SetIntegrationType sets field value.
func (o *ActionPlatformIntegrationCount) SetIntegrationType(v string) {
	o.IntegrationType = v
}

// GetTotalCount returns the TotalCount field value.
func (o *ActionPlatformIntegrationCount) GetTotalCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.TotalCount
}

// GetTotalCountOk returns a tuple with the TotalCount field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformIntegrationCount) GetTotalCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TotalCount, true
}

// SetTotalCount sets field value.
func (o *ActionPlatformIntegrationCount) SetTotalCount(v int64) {
	o.TotalCount = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformIntegrationCount) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["filtered_count"] = o.FilteredCount
	toSerialize["integration_type"] = o.IntegrationType
	toSerialize["total_count"] = o.TotalCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformIntegrationCount) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FilteredCount   *int64  `json:"filtered_count"`
		IntegrationType *string `json:"integration_type"`
		TotalCount      *int64  `json:"total_count"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FilteredCount == nil {
		return fmt.Errorf("required field filtered_count missing")
	}
	if all.IntegrationType == nil {
		return fmt.Errorf("required field integration_type missing")
	}
	if all.TotalCount == nil {
		return fmt.Errorf("required field total_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"filtered_count", "integration_type", "total_count"})
	} else {
		return err
	}
	o.FilteredCount = *all.FilteredCount
	o.IntegrationType = *all.IntegrationType
	o.TotalCount = *all.TotalCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
