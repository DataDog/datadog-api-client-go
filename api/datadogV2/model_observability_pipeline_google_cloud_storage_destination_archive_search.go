// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch Archive Search settings for this Google Cloud Storage destination.
// The object and its fields are optional and accept null.
// The API matches field names case-insensitively and can return the names as submitted.
// Use the documented spelling with generated clients.
type ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch struct {
	// The Google Cloud service account email for Archive Search.
	ClientEmail datadog.NullableString `json:"client_email,omitempty"`
	// Whether Archive Search is enabled for this destination.
	Enabled datadog.NullableBool `json:"enabled,omitempty"`
	// The Google Cloud project ID for Archive Search.
	ProjectId datadog.NullableString `json:"project_id,omitempty"`
	// The Datadog archive record ID for this destination.
	ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch instantiates a new ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch() *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch {
	this := ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch{}
	return &this
}

// NewObservabilityPipelineGoogleCloudStorageDestinationArchiveSearchWithDefaults instantiates a new ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewObservabilityPipelineGoogleCloudStorageDestinationArchiveSearchWithDefaults() *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch {
	this := ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch{}
	return &this
}

// GetClientEmail returns the ClientEmail field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetClientEmail() string {
	if o == nil || o.ClientEmail.Get() == nil {
		var ret string
		return ret
	}
	return *o.ClientEmail.Get()
}

// GetClientEmailOk returns a tuple with the ClientEmail field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetClientEmailOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ClientEmail.Get(), o.ClientEmail.IsSet()
}

// HasClientEmail returns a boolean if a field has been set.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) HasClientEmail() bool {
	return o != nil && o.ClientEmail.IsSet()
}

// SetClientEmail gets a reference to the given datadog.NullableString and assigns it to the ClientEmail field.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetClientEmail(v string) {
	o.ClientEmail.Set(&v)
}

// SetClientEmailNil sets the value for ClientEmail to be an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetClientEmailNil() {
	o.ClientEmail.Set(nil)
}

// UnsetClientEmail ensures that no value is present for ClientEmail, not even an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnsetClientEmail() {
	o.ClientEmail.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetEnabled() bool {
	if o == nil || o.Enabled.Get() == nil {
		var ret bool
		return ret
	}
	return *o.Enabled.Get()
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return o.Enabled.Get(), o.Enabled.IsSet()
}

// HasEnabled returns a boolean if a field has been set.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) HasEnabled() bool {
	return o != nil && o.Enabled.IsSet()
}

// SetEnabled gets a reference to the given datadog.NullableBool and assigns it to the Enabled field.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetEnabled(v bool) {
	o.Enabled.Set(&v)
}

// SetEnabledNil sets the value for Enabled to be an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetEnabledNil() {
	o.Enabled.Set(nil)
}

// UnsetEnabled ensures that no value is present for Enabled, not even an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnsetEnabled() {
	o.Enabled.Unset()
}

// GetProjectId returns the ProjectId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetProjectId() string {
	if o == nil || o.ProjectId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ProjectId.Get()
}

// GetProjectIdOk returns a tuple with the ProjectId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetProjectIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ProjectId.Get(), o.ProjectId.IsSet()
}

// HasProjectId returns a boolean if a field has been set.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) HasProjectId() bool {
	return o != nil && o.ProjectId.IsSet()
}

// SetProjectId gets a reference to the given datadog.NullableString and assigns it to the ProjectId field.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetProjectId(v string) {
	o.ProjectId.Set(&v)
}

// SetProjectIdNil sets the value for ProjectId to be an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetProjectIdNil() {
	o.ProjectId.Set(nil)
}

// UnsetProjectId ensures that no value is present for ProjectId, not even an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnsetProjectId() {
	o.ProjectId.Unset()
}

// GetReconciledArchiveRecordId returns the ReconciledArchiveRecordId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetReconciledArchiveRecordId() string {
	if o == nil || o.ReconciledArchiveRecordId.Get() == nil {
		var ret string
		return ret
	}
	return *o.ReconciledArchiveRecordId.Get()
}

// GetReconciledArchiveRecordIdOk returns a tuple with the ReconciledArchiveRecordId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) GetReconciledArchiveRecordIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ReconciledArchiveRecordId.Get(), o.ReconciledArchiveRecordId.IsSet()
}

// HasReconciledArchiveRecordId returns a boolean if a field has been set.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) HasReconciledArchiveRecordId() bool {
	return o != nil && o.ReconciledArchiveRecordId.IsSet()
}

// SetReconciledArchiveRecordId gets a reference to the given datadog.NullableString and assigns it to the ReconciledArchiveRecordId field.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetReconciledArchiveRecordId(v string) {
	o.ReconciledArchiveRecordId.Set(&v)
}

// SetReconciledArchiveRecordIdNil sets the value for ReconciledArchiveRecordId to be an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) SetReconciledArchiveRecordIdNil() {
	o.ReconciledArchiveRecordId.Set(nil)
}

// UnsetReconciledArchiveRecordId ensures that no value is present for ReconciledArchiveRecordId, not even an explicit nil.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnsetReconciledArchiveRecordId() {
	o.ReconciledArchiveRecordId.Unset()
}

// MarshalJSON serializes the struct using spec logic.
func (o ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ClientEmail.IsSet() {
		toSerialize["client_email"] = o.ClientEmail.Get()
	}
	if o.Enabled.IsSet() {
		toSerialize["enabled"] = o.Enabled.Get()
	}
	if o.ProjectId.IsSet() {
		toSerialize["project_id"] = o.ProjectId.Get()
	}
	if o.ReconciledArchiveRecordId.IsSet() {
		toSerialize["reconciledArchiveRecordId"] = o.ReconciledArchiveRecordId.Get()
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ClientEmail               datadog.NullableString `json:"client_email,omitempty"`
		Enabled                   datadog.NullableBool   `json:"enabled,omitempty"`
		ProjectId                 datadog.NullableString `json:"project_id,omitempty"`
		ReconciledArchiveRecordId datadog.NullableString `json:"reconciledArchiveRecordId,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.ClientEmail = all.ClientEmail
	o.Enabled = all.Enabled
	o.ProjectId = all.ProjectId
	o.ReconciledArchiveRecordId = all.ReconciledArchiveRecordId

	return nil
}

// NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch handles when a null is used for ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch.
type NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch struct {
	value *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch
	isSet bool
}

// Get returns the associated value.
func (v NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) Get() *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch {
	return v.value
}

// Set changes the value and indicates it's been called.
func (v *NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) Set(val *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) {
	v.value = val
	v.isSet = true
}

// IsSet returns whether Set has been called.
func (v NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) IsSet() bool {
	return v.isSet
}

// Unset sets the value to nil and resets the set flag/
func (v *NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) Unset() {
	v.value = nil
	v.isSet = false
}

// NewNullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch initializes the struct as if Set has been called.
func NewNullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch(val *ObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) *NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch {
	return &NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch{value: val, isSet: true}
}

// MarshalJSON serializes the associated value.
func (v NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) MarshalJSON() ([]byte, error) {
	return datadog.Marshal(v.value)
}

// UnmarshalJSON deserializes the payload and sets the flag as if Set has been called.
func (v *NullableObservabilityPipelineGoogleCloudStorageDestinationArchiveSearch) UnmarshalJSON(src []byte) error {
	v.isSet = true

	// this object is nullable so check if the payload is null or empty string
	if string(src) == "" || string(src) == "{}" {
		return nil
	}

	return datadog.Unmarshal(src, &v.value)
}
