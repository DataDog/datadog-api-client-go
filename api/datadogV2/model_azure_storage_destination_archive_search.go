// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureStorageDestinationArchiveSearch Archive Search settings for this Azure Blob Storage destination.
// The object and its fields are optional and accept null.
// The API matches field names case-insensitively and can return the names as submitted.
// Use the documented spelling with generated clients.
type AzureStorageDestinationArchiveSearch struct {
	// The Microsoft Entra application client ID for Archive Search.
	ClientId datadog.NullableString `json:"client_id,omitempty"`
	// Whether Archive Search is enabled for this destination.
	Enabled datadog.NullableBool `json:"enabled,omitempty"`
	// The Datadog archive record ID for this destination.
	ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
	// The Azure storage account name for Archive Search.
	StorageAccount datadog.NullableString `json:"storage_account,omitempty"`
	// The Microsoft Entra tenant ID for Archive Search.
	TenantId datadog.NullableString `json:"tenant_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAzureStorageDestinationArchiveSearch instantiates a new AzureStorageDestinationArchiveSearch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureStorageDestinationArchiveSearch() *AzureStorageDestinationArchiveSearch {
	this := AzureStorageDestinationArchiveSearch{}
	return &this
}

// NewAzureStorageDestinationArchiveSearchWithDefaults instantiates a new AzureStorageDestinationArchiveSearch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureStorageDestinationArchiveSearchWithDefaults() *AzureStorageDestinationArchiveSearch {
	this := AzureStorageDestinationArchiveSearch{}
	return &this
}

// GetClientId returns the ClientId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AzureStorageDestinationArchiveSearch) GetClientId() string {
	if o == nil || o.ClientId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ClientId.Get()
}

// GetClientIdOk returns a tuple with the ClientId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AzureStorageDestinationArchiveSearch) GetClientIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ClientId.Get(), o.ClientId.IsSet()
}

// HasClientId returns a boolean if a field has been set.
func (o *AzureStorageDestinationArchiveSearch) HasClientId() bool {
	return o != nil && o.ClientId.IsSet()
}

// SetClientId gets a reference to the given datadog.NullableString and assigns it to the ClientId field.
func (o *AzureStorageDestinationArchiveSearch) SetClientId(v string) {
	o.ClientId.Set(&v)
}

// SetClientIdNil sets the value for ClientId to be an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) SetClientIdNil() {
	o.ClientId.Set(nil)
}

// UnsetClientId ensures that no value is present for ClientId, not even an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) UnsetClientId() {
	o.ClientId.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AzureStorageDestinationArchiveSearch) GetEnabled() bool {
	if o == nil || o.Enabled.Get() == nil {
		var ret bool
		return ret
	}
	return *o.Enabled.Get()
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AzureStorageDestinationArchiveSearch) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Enabled.Get(), o.Enabled.IsSet()
}

// HasEnabled returns a boolean if a field has been set.
func (o *AzureStorageDestinationArchiveSearch) HasEnabled() bool {
	return o != nil && o.Enabled.IsSet()
}

// SetEnabled gets a reference to the given datadog.NullableBool and assigns it to the Enabled field.
func (o *AzureStorageDestinationArchiveSearch) SetEnabled(v bool) {
	o.Enabled.Set(&v)
}

// SetEnabledNil sets the value for Enabled to be an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) SetEnabledNil() {
	o.Enabled.Set(nil)
}

// UnsetEnabled ensures that no value is present for Enabled, not even an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) UnsetEnabled() {
	o.Enabled.Unset()
}

// GetReconciledArchiveRecordId returns the ReconciledArchiveRecordId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AzureStorageDestinationArchiveSearch) GetReconciledArchiveRecordId() string {
	if o == nil || o.ReconciledArchiveRecordId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ReconciledArchiveRecordId.Get()
}

// GetReconciledArchiveRecordIdOk returns a tuple with the ReconciledArchiveRecordId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AzureStorageDestinationArchiveSearch) GetReconciledArchiveRecordIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ReconciledArchiveRecordId.Get(), o.ReconciledArchiveRecordId.IsSet()
}

// HasReconciledArchiveRecordId returns a boolean if a field has been set.
func (o *AzureStorageDestinationArchiveSearch) HasReconciledArchiveRecordId() bool {
	return o != nil && o.ReconciledArchiveRecordId.IsSet()
}

// SetReconciledArchiveRecordId gets a reference to the given datadog.NullableString and assigns it to the ReconciledArchiveRecordId field.
func (o *AzureStorageDestinationArchiveSearch) SetReconciledArchiveRecordId(v string) {
	o.ReconciledArchiveRecordId.Set(&v)
}

// SetReconciledArchiveRecordIdNil sets the value for ReconciledArchiveRecordId to be an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) SetReconciledArchiveRecordIdNil() {
	o.ReconciledArchiveRecordId.Set(nil)
}

// UnsetReconciledArchiveRecordId ensures that no value is present for ReconciledArchiveRecordId, not even an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) UnsetReconciledArchiveRecordId() {
	o.ReconciledArchiveRecordId.Unset()
}

// GetStorageAccount returns the StorageAccount field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AzureStorageDestinationArchiveSearch) GetStorageAccount() string {
	if o == nil || o.StorageAccount.Get() == nil {
		var ret string
		return ret
	}
	return *o.StorageAccount.Get()
}

// GetStorageAccountOk returns a tuple with the StorageAccount field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AzureStorageDestinationArchiveSearch) GetStorageAccountOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.StorageAccount.Get(), o.StorageAccount.IsSet()
}

// HasStorageAccount returns a boolean if a field has been set.
func (o *AzureStorageDestinationArchiveSearch) HasStorageAccount() bool {
	return o != nil && o.StorageAccount.IsSet()
}

// SetStorageAccount gets a reference to the given datadog.NullableString and assigns it to the StorageAccount field.
func (o *AzureStorageDestinationArchiveSearch) SetStorageAccount(v string) {
	o.StorageAccount.Set(&v)
}

// SetStorageAccountNil sets the value for StorageAccount to be an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) SetStorageAccountNil() {
	o.StorageAccount.Set(nil)
}

// UnsetStorageAccount ensures that no value is present for StorageAccount, not even an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) UnsetStorageAccount() {
	o.StorageAccount.Unset()
}

// GetTenantId returns the TenantId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *AzureStorageDestinationArchiveSearch) GetTenantId() string {
	if o == nil || o.TenantId.Get() == nil {
		var ret string
		return ret
	}
	return *o.TenantId.Get()
}

// GetTenantIdOk returns a tuple with the TenantId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *AzureStorageDestinationArchiveSearch) GetTenantIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.TenantId.Get(), o.TenantId.IsSet()
}

// HasTenantId returns a boolean if a field has been set.
func (o *AzureStorageDestinationArchiveSearch) HasTenantId() bool {
	return o != nil && o.TenantId.IsSet()
}

// SetTenantId gets a reference to the given datadog.NullableString and assigns it to the TenantId field.
func (o *AzureStorageDestinationArchiveSearch) SetTenantId(v string) {
	o.TenantId.Set(&v)
}

// SetTenantIdNil sets the value for TenantId to be an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) SetTenantIdNil() {
	o.TenantId.Set(nil)
}

// UnsetTenantId ensures that no value is present for TenantId, not even an explicit nil.
func (o *AzureStorageDestinationArchiveSearch) UnsetTenantId() {
	o.TenantId.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureStorageDestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ClientId.IsSet() {
		toSerialize["client_id"] = o.ClientId.Get()
	}
	if o.Enabled.IsSet() {
		toSerialize["enabled"] = o.Enabled.Get()
	}
	if o.ReconciledArchiveRecordId.IsSet() {
		toSerialize["reconciledArchiveRecordId"] = o.ReconciledArchiveRecordId.Get()
	}
	if o.StorageAccount.IsSet() {
		toSerialize["storage_account"] = o.StorageAccount.Get()
	}
	if o.TenantId.IsSet() {
		toSerialize["tenant_id"] = o.TenantId.Get()
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureStorageDestinationArchiveSearch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ClientId                  datadog.NullableString `json:"client_id,omitempty"`
		Enabled                   datadog.NullableBool   `json:"enabled,omitempty"`
		ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
		StorageAccount            datadog.NullableString `json:"storage_account,omitempty"`
		TenantId                  datadog.NullableString `json:"tenant_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.ClientId = all.ClientId
	o.Enabled = all.Enabled
	o.ReconciledArchiveRecordId = all.ReconciledArchiveRecordId
	o.StorageAccount = all.StorageAccount
	o.TenantId = all.TenantId

	return nil
}

// NullableAzureStorageDestinationArchiveSearch handles when a null is used for AzureStorageDestinationArchiveSearch.
type NullableAzureStorageDestinationArchiveSearch struct {
	value *AzureStorageDestinationArchiveSearch
	isSet bool
}

// Get returns the associated value.
func (v NullableAzureStorageDestinationArchiveSearch) Get() *AzureStorageDestinationArchiveSearch {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableAzureStorageDestinationArchiveSearch) Set(val *AzureStorageDestinationArchiveSearch) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableAzureStorageDestinationArchiveSearch) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableAzureStorageDestinationArchiveSearch) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableAzureStorageDestinationArchiveSearch initializes the struct as if Set has been called.
func NewNullableAzureStorageDestinationArchiveSearch(val *AzureStorageDestinationArchiveSearch) *NullableAzureStorageDestinationArchiveSearch {
	return &NullableAzureStorageDestinationArchiveSearch{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableAzureStorageDestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableAzureStorageDestinationArchiveSearch) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
