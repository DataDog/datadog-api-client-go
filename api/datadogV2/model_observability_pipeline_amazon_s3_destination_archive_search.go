// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineAmazonS3DestinationArchiveSearch Archive Search settings for this Amazon S3 destination.
// The object and its fields are optional and accept null.
// The API matches field names case-insensitively and can return the names as submitted.
// Use the documented spelling with generated clients.
type ObservabilityPipelineAmazonS3DestinationArchiveSearch struct {
	// The AWS access key ID for Archive Search.
	AccessKeyId datadog.NullableString `json:"access_key_id,omitempty"`
	// The AWS account ID for Archive Search.
	AccountId datadog.NullableString `json:"account_id,omitempty"`
	// Whether Archive Search is enabled for this destination.
	Enabled datadog.NullableBool `json:"enabled,omitempty"`
	// The Datadog archive record ID for this destination.
	ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
	// The AWS IAM role name for Archive Search.
	RoleName datadog.NullableString `json:"role_name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineAmazonS3DestinationArchiveSearch instantiates a new ObservabilityPipelineAmazonS3DestinationArchiveSearch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineAmazonS3DestinationArchiveSearch() *ObservabilityPipelineAmazonS3DestinationArchiveSearch {
	this := ObservabilityPipelineAmazonS3DestinationArchiveSearch{}
	return &this
}

// NewObservabilityPipelineAmazonS3DestinationArchiveSearchWithDefaults instantiates a new ObservabilityPipelineAmazonS3DestinationArchiveSearch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineAmazonS3DestinationArchiveSearchWithDefaults() *ObservabilityPipelineAmazonS3DestinationArchiveSearch {
	this := ObservabilityPipelineAmazonS3DestinationArchiveSearch{}
	return &this
}

// GetAccessKeyId returns the AccessKeyId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetAccessKeyId() string {
	if o == nil || o.AccessKeyId.Get() == nil {
		var ret string
		return ret
	}
	return *o.AccessKeyId.Get()
}

// GetAccessKeyIdOk returns a tuple with the AccessKeyId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetAccessKeyIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.AccessKeyId.Get(), o.AccessKeyId.IsSet()
}

// HasAccessKeyId returns a boolean if a field has been set.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) HasAccessKeyId() bool {
	return o != nil && o.AccessKeyId.IsSet()
}

// SetAccessKeyId gets a reference to the given datadog.NullableString and assigns it to the AccessKeyId field.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetAccessKeyId(v string) {
	o.AccessKeyId.Set(&v)
}

// SetAccessKeyIdNil sets the value for AccessKeyId to be an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetAccessKeyIdNil() {
	o.AccessKeyId.Set(nil)
}

// UnsetAccessKeyId ensures that no value is present for AccessKeyId, not even an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnsetAccessKeyId() {
	o.AccessKeyId.Unset()
}

// GetAccountId returns the AccountId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetAccountId() string {
	if o == nil || o.AccountId.Get() == nil {
		var ret string
		return ret
	}
	return *o.AccountId.Get()
}

// GetAccountIdOk returns a tuple with the AccountId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetAccountIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.AccountId.Get(), o.AccountId.IsSet()
}

// HasAccountId returns a boolean if a field has been set.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) HasAccountId() bool {
	return o != nil && o.AccountId.IsSet()
}

// SetAccountId gets a reference to the given datadog.NullableString and assigns it to the AccountId field.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetAccountId(v string) {
	o.AccountId.Set(&v)
}

// SetAccountIdNil sets the value for AccountId to be an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetAccountIdNil() {
	o.AccountId.Set(nil)
}

// UnsetAccountId ensures that no value is present for AccountId, not even an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnsetAccountId() {
	o.AccountId.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetEnabled() bool {
	if o == nil || o.Enabled.Get() == nil {
		var ret bool
		return ret
	}
	return *o.Enabled.Get()
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Enabled.Get(), o.Enabled.IsSet()
}

// HasEnabled returns a boolean if a field has been set.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) HasEnabled() bool {
	return o != nil && o.Enabled.IsSet()
}

// SetEnabled gets a reference to the given datadog.NullableBool and assigns it to the Enabled field.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetEnabled(v bool) {
	o.Enabled.Set(&v)
}

// SetEnabledNil sets the value for Enabled to be an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetEnabledNil() {
	o.Enabled.Set(nil)
}

// UnsetEnabled ensures that no value is present for Enabled, not even an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnsetEnabled() {
	o.Enabled.Unset()
}

// GetReconciledArchiveRecordId returns the ReconciledArchiveRecordId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetReconciledArchiveRecordId() string {
	if o == nil || o.ReconciledArchiveRecordId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ReconciledArchiveRecordId.Get()
}

// GetReconciledArchiveRecordIdOk returns a tuple with the ReconciledArchiveRecordId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetReconciledArchiveRecordIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ReconciledArchiveRecordId.Get(), o.ReconciledArchiveRecordId.IsSet()
}

// HasReconciledArchiveRecordId returns a boolean if a field has been set.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) HasReconciledArchiveRecordId() bool {
	return o != nil && o.ReconciledArchiveRecordId.IsSet()
}

// SetReconciledArchiveRecordId gets a reference to the given datadog.NullableString and assigns it to the ReconciledArchiveRecordId field.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetReconciledArchiveRecordId(v string) {
	o.ReconciledArchiveRecordId.Set(&v)
}

// SetReconciledArchiveRecordIdNil sets the value for ReconciledArchiveRecordId to be an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetReconciledArchiveRecordIdNil() {
	o.ReconciledArchiveRecordId.Set(nil)
}

// UnsetReconciledArchiveRecordId ensures that no value is present for ReconciledArchiveRecordId, not even an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnsetReconciledArchiveRecordId() {
	o.ReconciledArchiveRecordId.Unset()
}

// GetRoleName returns the RoleName field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetRoleName() string {
	if o == nil || o.RoleName.Get() == nil {
		var ret string
		return ret
	}
	return *o.RoleName.Get()
}

// GetRoleNameOk returns a tuple with the RoleName field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) GetRoleNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.RoleName.Get(), o.RoleName.IsSet()
}

// HasRoleName returns a boolean if a field has been set.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) HasRoleName() bool {
	return o != nil && o.RoleName.IsSet()
}

// SetRoleName gets a reference to the given datadog.NullableString and assigns it to the RoleName field.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetRoleName(v string) {
	o.RoleName.Set(&v)
}

// SetRoleNameNil sets the value for RoleName to be an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) SetRoleNameNil() {
	o.RoleName.Set(nil)
}

// UnsetRoleName ensures that no value is present for RoleName, not even an explicit nil.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnsetRoleName() {
	o.RoleName.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineAmazonS3DestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AccessKeyId.IsSet() {
		toSerialize["access_key_id"] = o.AccessKeyId.Get()
	}
	if o.AccountId.IsSet() {
		toSerialize["account_id"] = o.AccountId.Get()
	}
	if o.Enabled.IsSet() {
		toSerialize["enabled"] = o.Enabled.Get()
	}
	if o.ReconciledArchiveRecordId.IsSet() {
		toSerialize["reconciledArchiveRecordId"] = o.ReconciledArchiveRecordId.Get()
	}
	if o.RoleName.IsSet() {
		toSerialize["role_name"] = o.RoleName.Get()
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineAmazonS3DestinationArchiveSearch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AccessKeyId               datadog.NullableString `json:"access_key_id,omitempty"`
		AccountId                 datadog.NullableString `json:"account_id,omitempty"`
		Enabled                   datadog.NullableBool   `json:"enabled,omitempty"`
		ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
		RoleName                  datadog.NullableString `json:"role_name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.AccessKeyId = all.AccessKeyId
	o.AccountId = all.AccountId
	o.Enabled = all.Enabled
	o.ReconciledArchiveRecordId = all.ReconciledArchiveRecordId
	o.RoleName = all.RoleName

	return nil
}

// NullableObservabilityPipelineAmazonS3DestinationArchiveSearch handles when a null is used for ObservabilityPipelineAmazonS3DestinationArchiveSearch.
type NullableObservabilityPipelineAmazonS3DestinationArchiveSearch struct {
	value *ObservabilityPipelineAmazonS3DestinationArchiveSearch
	isSet bool
}

// Get returns the associated value.
func (v NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) Get() *ObservabilityPipelineAmazonS3DestinationArchiveSearch {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) Set(val *ObservabilityPipelineAmazonS3DestinationArchiveSearch) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableObservabilityPipelineAmazonS3DestinationArchiveSearch initializes the struct as if Set has been called.
func NewNullableObservabilityPipelineAmazonS3DestinationArchiveSearch(val *ObservabilityPipelineAmazonS3DestinationArchiveSearch) *NullableObservabilityPipelineAmazonS3DestinationArchiveSearch {
	return &NullableObservabilityPipelineAmazonS3DestinationArchiveSearch{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableObservabilityPipelineAmazonS3DestinationArchiveSearch) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
