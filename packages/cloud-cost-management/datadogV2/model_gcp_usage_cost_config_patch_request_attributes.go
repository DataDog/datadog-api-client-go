// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// GCPUsageCostConfigPatchRequestAttributes Attributes for Google Cloud Usage Cost config patch request. Send `is_enabled` alone to change the account status, or `is_enabled: true` with `cud_metadata_config` to update the committed use discount (CUD) metadata export. A CUD metadata update never changes the account status.
type GCPUsageCostConfigPatchRequestAttributes struct {
	// The BigQuery table that holds the Google Cloud committed use discount (CUD) metadata export. Send `project_id`, `dataset_id`, and `table_id` to set the export, or an empty object to turn it off.
	CudMetadataConfig *GCPCudMetadataConfigPatch `json:"cud_metadata_config,omitempty"`
	// Whether or not the Cloud Cost Management account is enabled. Must be `true` when `cud_metadata_config` is sent. In that case, the account status doesn't change.
	IsEnabled bool `json:"is_enabled"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewGCPUsageCostConfigPatchRequestAttributes instantiates a new GCPUsageCostConfigPatchRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewGCPUsageCostConfigPatchRequestAttributes(isEnabled bool) *GCPUsageCostConfigPatchRequestAttributes {
	this := GCPUsageCostConfigPatchRequestAttributes{}
	this.IsEnabled = isEnabled
	return &this
}

// NewGCPUsageCostConfigPatchRequestAttributesWithDefaults instantiates a new GCPUsageCostConfigPatchRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewGCPUsageCostConfigPatchRequestAttributesWithDefaults() *GCPUsageCostConfigPatchRequestAttributes {
	this := GCPUsageCostConfigPatchRequestAttributes{}
	return &this
}

// GetCudMetadataConfig returns the CudMetadataConfig field value if set, zero value otherwise.
func (o *GCPUsageCostConfigPatchRequestAttributes) GetCudMetadataConfig() GCPCudMetadataConfigPatch {
	if o == nil || o.CudMetadataConfig == nil {
		var ret GCPCudMetadataConfigPatch
		return ret
	}
	return *o.CudMetadataConfig
}

// GetCudMetadataConfigOk returns a tuple with the CudMetadataConfig field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *GCPUsageCostConfigPatchRequestAttributes) GetCudMetadataConfigOk() (*GCPCudMetadataConfigPatch, bool) {
	if o == nil || o.CudMetadataConfig == nil {
		return nil, false
	}
	return o.CudMetadataConfig, true
}

// HasCudMetadataConfig returns a boolean if a field has been set.
func (o *GCPUsageCostConfigPatchRequestAttributes) HasCudMetadataConfig() bool {
	return o != nil && o.CudMetadataConfig != nil
}

// SetCudMetadataConfig gets a reference to the given GCPCudMetadataConfigPatch and assigns it to the CudMetadataConfig field.
func (o *GCPUsageCostConfigPatchRequestAttributes) SetCudMetadataConfig(v GCPCudMetadataConfigPatch) {
	o.CudMetadataConfig = &v
}

// GetIsEnabled returns the IsEnabled field value.
func (o *GCPUsageCostConfigPatchRequestAttributes) GetIsEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value
// and a boolean to check if the value has been set.
func (o *GCPUsageCostConfigPatchRequestAttributes) GetIsEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsEnabled, true
}

// SetIsEnabled sets field value.
func (o *GCPUsageCostConfigPatchRequestAttributes) SetIsEnabled(v bool) {
	o.IsEnabled = v
}

// MarshalJSON serializes the struct using spec logic.
func (o GCPUsageCostConfigPatchRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CudMetadataConfig != nil {
		toSerialize["cud_metadata_config"] = o.CudMetadataConfig
	}
	toSerialize["is_enabled"] = o.IsEnabled

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *GCPUsageCostConfigPatchRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CudMetadataConfig *GCPCudMetadataConfigPatch `json:"cud_metadata_config,omitempty"`
		IsEnabled         *bool                      `json:"is_enabled"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsEnabled == nil {
		return fmt.Errorf("required field is_enabled missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"cud_metadata_config", "is_enabled"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.CudMetadataConfig != nil && all.CudMetadataConfig.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.CudMetadataConfig = all.CudMetadataConfig
	o.IsEnabled = *all.IsEnabled

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
