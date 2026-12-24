// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformConnectionAttributes Action connection attributes.
type ActionPlatformConnectionAttributes struct {
	// Whether the caller may resolve credentials.
	ActingUserCanResolve *bool `json:"acting_user_can_resolve,omitempty"`
	// Creation timestamp.
	CreatedAt *string `json:"created_at,omitempty"`
	// Connection description.
	Description *string `json:"description,omitempty"`
	// Connection environment.
	Environment *string `json:"environment,omitempty"`
	// External secrets manager configuration.
	ExternalSecretsManager map[string]interface{} `json:"external_secrets_manager,omitempty"`
	// Integration-specific connection configuration.
	Integration map[string]interface{} `json:"integration,omitempty"`
	// Whether the connection is a favorite.
	IsFavorite *bool `json:"is_favorite,omitempty"`
	// Last update timestamp.
	LastUpdated *string `json:"last_updated,omitempty"`
	// Connection name.
	Name *string `json:"name,omitempty"`
	// Runner identifier.
	RunnerId datadog.NullableString `json:"runner_id,omitempty"`
	// Connection tags.
	Tags []string `json:"tags,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformConnectionAttributes instantiates a new ActionPlatformConnectionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformConnectionAttributes() *ActionPlatformConnectionAttributes {
	this := ActionPlatformConnectionAttributes{}
	return &this
}

// NewActionPlatformConnectionAttributesWithDefaults instantiates a new ActionPlatformConnectionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformConnectionAttributesWithDefaults() *ActionPlatformConnectionAttributes {
	this := ActionPlatformConnectionAttributes{}
	return &this
}

// GetActingUserCanResolve returns the ActingUserCanResolve field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetActingUserCanResolve() bool {
	if o == nil || o.ActingUserCanResolve == nil {
		var ret bool
		return ret
	}
	return *o.ActingUserCanResolve
}

// GetActingUserCanResolveOk returns a tuple with the ActingUserCanResolve field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetActingUserCanResolveOk() (*bool, bool) {
	if o == nil || o.ActingUserCanResolve == nil {
		return nil, false
	}
	return o.ActingUserCanResolve, true
}

// HasActingUserCanResolve returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasActingUserCanResolve() bool {
	return o != nil && o.ActingUserCanResolve != nil
}

// SetActingUserCanResolve gets a reference to the given bool and assigns it to the ActingUserCanResolve field.
func (o *ActionPlatformConnectionAttributes) SetActingUserCanResolve(v bool) {
	o.ActingUserCanResolve = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetCreatedAt() string {
	if o == nil || o.CreatedAt == nil {
		var ret string
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetCreatedAtOk() (*string, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given string and assigns it to the CreatedAt field.
func (o *ActionPlatformConnectionAttributes) SetCreatedAt(v string) {
	o.CreatedAt = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ActionPlatformConnectionAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetEnvironment returns the Environment field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetEnvironment() string {
	if o == nil || o.Environment == nil {
		var ret string
		return ret
	}
	return *o.Environment
}

// GetEnvironmentOk returns a tuple with the Environment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetEnvironmentOk() (*string, bool) {
	if o == nil || o.Environment == nil {
		return nil, false
	}
	return o.Environment, true
}

// HasEnvironment returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasEnvironment() bool {
	return o != nil && o.Environment != nil
}

// SetEnvironment gets a reference to the given string and assigns it to the Environment field.
func (o *ActionPlatformConnectionAttributes) SetEnvironment(v string) {
	o.Environment = &v
}

// GetExternalSecretsManager returns the ExternalSecretsManager field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ActionPlatformConnectionAttributes) GetExternalSecretsManager() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.ExternalSecretsManager
}

// GetExternalSecretsManagerOk returns a tuple with the ExternalSecretsManager field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ActionPlatformConnectionAttributes) GetExternalSecretsManagerOk() (*map[string]interface{}, bool) {
	if o == nil || o.ExternalSecretsManager == nil {
		return nil, false
	}
	return &o.ExternalSecretsManager, true
}

// HasExternalSecretsManager returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasExternalSecretsManager() bool {
	return o != nil && o.ExternalSecretsManager != nil
}

// SetExternalSecretsManager gets a reference to the given map[string]interface{} and assigns it to the ExternalSecretsManager field.
func (o *ActionPlatformConnectionAttributes) SetExternalSecretsManager(v map[string]interface{}) {
	o.ExternalSecretsManager = v
}

// GetIntegration returns the Integration field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetIntegration() map[string]interface{} {
	if o == nil || o.Integration == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Integration
}

// GetIntegrationOk returns a tuple with the Integration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetIntegrationOk() (*map[string]interface{}, bool) {
	if o == nil || o.Integration == nil {
		return nil, false
	}
	return &o.Integration, true
}

// HasIntegration returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasIntegration() bool {
	return o != nil && o.Integration != nil
}

// SetIntegration gets a reference to the given map[string]interface{} and assigns it to the Integration field.
func (o *ActionPlatformConnectionAttributes) SetIntegration(v map[string]interface{}) {
	o.Integration = v
}

// GetIsFavorite returns the IsFavorite field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetIsFavorite() bool {
	if o == nil || o.IsFavorite == nil {
		var ret bool
		return ret
	}
	return *o.IsFavorite
}

// GetIsFavoriteOk returns a tuple with the IsFavorite field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetIsFavoriteOk() (*bool, bool) {
	if o == nil || o.IsFavorite == nil {
		return nil, false
	}
	return o.IsFavorite, true
}

// HasIsFavorite returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasIsFavorite() bool {
	return o != nil && o.IsFavorite != nil
}

// SetIsFavorite gets a reference to the given bool and assigns it to the IsFavorite field.
func (o *ActionPlatformConnectionAttributes) SetIsFavorite(v bool) {
	o.IsFavorite = &v
}

// GetLastUpdated returns the LastUpdated field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetLastUpdated() string {
	if o == nil || o.LastUpdated == nil {
		var ret string
		return ret
	}
	return *o.LastUpdated
}

// GetLastUpdatedOk returns a tuple with the LastUpdated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetLastUpdatedOk() (*string, bool) {
	if o == nil || o.LastUpdated == nil {
		return nil, false
	}
	return o.LastUpdated, true
}

// HasLastUpdated returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasLastUpdated() bool {
	return o != nil && o.LastUpdated != nil
}

// SetLastUpdated gets a reference to the given string and assigns it to the LastUpdated field.
func (o *ActionPlatformConnectionAttributes) SetLastUpdated(v string) {
	o.LastUpdated = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ActionPlatformConnectionAttributes) SetName(v string) {
	o.Name = &v
}

// GetRunnerId returns the RunnerId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ActionPlatformConnectionAttributes) GetRunnerId() string {
	if o == nil || o.RunnerId.Get() == nil {
		var ret string
		return ret
	}
	return *o.RunnerId.Get()
}

// GetRunnerIdOk returns a tuple with the RunnerId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ActionPlatformConnectionAttributes) GetRunnerIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.RunnerId.Get(), o.RunnerId.IsSet()
}

// HasRunnerId returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasRunnerId() bool {
	return o != nil && o.RunnerId.IsSet()
}

// SetRunnerId gets a reference to the given datadog.NullableString and assigns it to the RunnerId field.
func (o *ActionPlatformConnectionAttributes) SetRunnerId(v string) {
	o.RunnerId.Set(&v)
}

// SetRunnerIdNil sets the value for RunnerId to be an explicit nil.
func (o *ActionPlatformConnectionAttributes) SetRunnerIdNil() {
	o.RunnerId.Set(nil)
}

// UnsetRunnerId ensures that no value is present for RunnerId, not even an explicit nil.
func (o *ActionPlatformConnectionAttributes) UnsetRunnerId() {
	o.RunnerId.Unset()
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ActionPlatformConnectionAttributes) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformConnectionAttributes) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ActionPlatformConnectionAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *ActionPlatformConnectionAttributes) SetTags(v []string) {
	o.Tags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformConnectionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActingUserCanResolve != nil {
		toSerialize["acting_user_can_resolve"] = o.ActingUserCanResolve
	}
	if o.CreatedAt != nil {
		toSerialize["created_at"] = o.CreatedAt
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Environment != nil {
		toSerialize["environment"] = o.Environment
	}
	if o.ExternalSecretsManager != nil {
		toSerialize["external_secrets_manager"] = o.ExternalSecretsManager
	}
	if o.Integration != nil {
		toSerialize["integration"] = o.Integration
	}
	if o.IsFavorite != nil {
		toSerialize["is_favorite"] = o.IsFavorite
	}
	if o.LastUpdated != nil {
		toSerialize["last_updated"] = o.LastUpdated
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.RunnerId.IsSet() {
		toSerialize["runner_id"] = o.RunnerId.Get()
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformConnectionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActingUserCanResolve   *bool                  `json:"acting_user_can_resolve,omitempty"`
		CreatedAt              *string                `json:"created_at,omitempty"`
		Description            *string                `json:"description,omitempty"`
		Environment            *string                `json:"environment,omitempty"`
		ExternalSecretsManager map[string]interface{} `json:"external_secrets_manager,omitempty"`
		Integration            map[string]interface{} `json:"integration,omitempty"`
		IsFavorite             *bool                  `json:"is_favorite,omitempty"`
		LastUpdated            *string                `json:"last_updated,omitempty"`
		Name                   *string                `json:"name,omitempty"`
		RunnerId               datadog.NullableString `json:"runner_id,omitempty"`
		Tags                   []string               `json:"tags,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"acting_user_can_resolve", "created_at", "description", "environment", "external_secrets_manager", "integration", "is_favorite", "last_updated", "name", "runner_id", "tags"})
	} else {
		return err
	}
	o.ActingUserCanResolve = all.ActingUserCanResolve
	o.CreatedAt = all.CreatedAt
	o.Description = all.Description
	o.Environment = all.Environment
	o.ExternalSecretsManager = all.ExternalSecretsManager
	o.Integration = all.Integration
	o.IsFavorite = all.IsFavorite
	o.LastUpdated = all.LastUpdated
	o.Name = all.Name
	o.RunnerId = all.RunnerId
	o.Tags = all.Tags

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
