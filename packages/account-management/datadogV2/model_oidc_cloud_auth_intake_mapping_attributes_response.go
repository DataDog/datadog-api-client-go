// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OIDCCloudAuthIntakeMappingAttributesResponse Stored Custom OIDC intake mapping attributes.
type OIDCCloudAuthIntakeMappingAttributesResponse struct {
	// Workload capabilities enabled on the intake mapping. Supported values are `par_enrollment` (Private Action Runner enrollment; adding or removing it requires the `on_prem_runner_write` permission in addition to the permission to edit the mapping) and `remote_config` (ordinary Agent Remote Configuration, distinct from Remote Configuration Secrets; adding or removing it requires the permission to edit the mapping only). Private Action Runner requires Remote Configuration, so include `remote_config` when enabling `par_enrollment`. Removing a capability stops new workload token issuance for that capability once observed, while already-issued workload tokens for that capability remain valid until expiry (up to 5 minutes). If you omit this field when you create a mapping, no capabilities are enabled. The API rejects unknown and duplicate values.
	Capabilities []string `json:"capabilities,omitempty"`
	// Claim conditions that a token must match. A mapping uses either `claim_matchers` or `identity_pattern`.
	ClaimMatchers []OIDCCloudAuthClaimMatcher `json:"claim_matchers,omitempty"`
	// Time the configuration was created.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// UUID of the user who created the configuration.
	CreatedBy *uuid.UUID `json:"created_by,omitempty"`
	// Legacy glob pattern matched against the provider identity claim. A mapping uses either
	// `identity_pattern` or `claim_matchers`.
	IdentityPattern *string `json:"identity_pattern,omitempty"`
	// UUID of the registered Custom OIDC provider.
	ProviderId *uuid.UUID `json:"provider_id,omitempty"`
	// Time the configuration was last updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// UUID of the user who last updated the configuration.
	UpdatedBy *uuid.UUID `json:"updated_by,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOIDCCloudAuthIntakeMappingAttributesResponse instantiates a new OIDCCloudAuthIntakeMappingAttributesResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOIDCCloudAuthIntakeMappingAttributesResponse() *OIDCCloudAuthIntakeMappingAttributesResponse {
	this := OIDCCloudAuthIntakeMappingAttributesResponse{}
	return &this
}

// NewOIDCCloudAuthIntakeMappingAttributesResponseWithDefaults instantiates a new OIDCCloudAuthIntakeMappingAttributesResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOIDCCloudAuthIntakeMappingAttributesResponseWithDefaults() *OIDCCloudAuthIntakeMappingAttributesResponse {
	this := OIDCCloudAuthIntakeMappingAttributesResponse{}
	return &this
}

// GetCapabilities returns the Capabilities field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCapabilities() []string {
	if o == nil || o.Capabilities == nil {
		var ret []string
		return ret
	}
	return o.Capabilities
}

// GetCapabilitiesOk returns a tuple with the Capabilities field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCapabilitiesOk() (*[]string, bool) {
	if o == nil || o.Capabilities == nil {
		return nil, false
	}
	return &o.Capabilities, true
}

// HasCapabilities returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasCapabilities() bool {
	return o != nil && o.Capabilities != nil
}

// SetCapabilities gets a reference to the given []string and assigns it to the Capabilities field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetCapabilities(v []string) {
	o.Capabilities = v
}

// GetClaimMatchers returns the ClaimMatchers field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetClaimMatchers() []OIDCCloudAuthClaimMatcher {
	if o == nil || o.ClaimMatchers == nil {
		var ret []OIDCCloudAuthClaimMatcher
		return ret
	}
	return o.ClaimMatchers
}

// GetClaimMatchersOk returns a tuple with the ClaimMatchers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetClaimMatchersOk() (*[]OIDCCloudAuthClaimMatcher, bool) {
	if o == nil || o.ClaimMatchers == nil {
		return nil, false
	}
	return &o.ClaimMatchers, true
}

// HasClaimMatchers returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasClaimMatchers() bool {
	return o != nil && o.ClaimMatchers != nil
}

// SetClaimMatchers gets a reference to the given []OIDCCloudAuthClaimMatcher and assigns it to the ClaimMatchers field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetClaimMatchers(v []OIDCCloudAuthClaimMatcher) {
	o.ClaimMatchers = v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCreatedBy() uuid.UUID {
	if o == nil || o.CreatedBy == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetCreatedByOk() (*uuid.UUID, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given uuid.UUID and assigns it to the CreatedBy field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetCreatedBy(v uuid.UUID) {
	o.CreatedBy = &v
}

// GetIdentityPattern returns the IdentityPattern field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetIdentityPattern() string {
	if o == nil || o.IdentityPattern == nil {
		var ret string
		return ret
	}
	return *o.IdentityPattern
}

// GetIdentityPatternOk returns a tuple with the IdentityPattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetIdentityPatternOk() (*string, bool) {
	if o == nil || o.IdentityPattern == nil {
		return nil, false
	}
	return o.IdentityPattern, true
}

// HasIdentityPattern returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasIdentityPattern() bool {
	return o != nil && o.IdentityPattern != nil
}

// SetIdentityPattern gets a reference to the given string and assigns it to the IdentityPattern field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetIdentityPattern(v string) {
	o.IdentityPattern = &v
}

// GetProviderId returns the ProviderId field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetProviderId() uuid.UUID {
	if o == nil || o.ProviderId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetProviderIdOk() (*uuid.UUID, bool) {
	if o == nil || o.ProviderId == nil {
		return nil, false
	}
	return o.ProviderId, true
}

// HasProviderId returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasProviderId() bool {
	return o != nil && o.ProviderId != nil
}

// SetProviderId gets a reference to the given uuid.UUID and assigns it to the ProviderId field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetProviderId(v uuid.UUID) {
	o.ProviderId = &v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetUpdatedBy() uuid.UUID {
	if o == nil || o.UpdatedBy == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) GetUpdatedByOk() (*uuid.UUID, bool) {
	if o == nil || o.UpdatedBy == nil {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) HasUpdatedBy() bool {
	return o != nil && o.UpdatedBy != nil
}

// SetUpdatedBy gets a reference to the given uuid.UUID and assigns it to the UpdatedBy field.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) SetUpdatedBy(v uuid.UUID) {
	o.UpdatedBy = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OIDCCloudAuthIntakeMappingAttributesResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Capabilities != nil {
		toSerialize["capabilities"] = o.Capabilities
	}
	if o.ClaimMatchers != nil {
		toSerialize["claim_matchers"] = o.ClaimMatchers
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	if o.IdentityPattern != nil {
		toSerialize["identity_pattern"] = o.IdentityPattern
	}
	if o.ProviderId != nil {
		toSerialize["provider_id"] = o.ProviderId
	}
	if o.UpdatedAt != nil {
		if o.UpdatedAt.Nanosecond() == 0 {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.UpdatedBy != nil {
		toSerialize["updated_by"] = o.UpdatedBy
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OIDCCloudAuthIntakeMappingAttributesResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Capabilities    []string                    `json:"capabilities,omitempty"`
		ClaimMatchers   []OIDCCloudAuthClaimMatcher `json:"claim_matchers,omitempty"`
		CreatedAt       *time.Time                  `json:"created_at,omitempty"`
		CreatedBy       *uuid.UUID                  `json:"created_by,omitempty"`
		IdentityPattern *string                     `json:"identity_pattern,omitempty"`
		ProviderId      *uuid.UUID                  `json:"provider_id,omitempty"`
		UpdatedAt       *time.Time                  `json:"updated_at,omitempty"`
		UpdatedBy       *uuid.UUID                  `json:"updated_by,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"capabilities", "claim_matchers", "created_at", "created_by", "identity_pattern", "provider_id", "updated_at", "updated_by"})
	} else {
		return err
	}
	o.Capabilities = all.Capabilities
	o.ClaimMatchers = all.ClaimMatchers
	o.CreatedAt = all.CreatedAt
	o.CreatedBy = all.CreatedBy
	o.IdentityPattern = all.IdentityPattern
	o.ProviderId = all.ProviderId
	o.UpdatedAt = all.UpdatedAt
	o.UpdatedBy = all.UpdatedBy

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
