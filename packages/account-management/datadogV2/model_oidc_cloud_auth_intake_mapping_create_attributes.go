// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OIDCCloudAuthIntakeMappingCreateAttributes Attributes for creating a Custom OIDC intake mapping.
type OIDCCloudAuthIntakeMappingCreateAttributes struct {
	// Workload capabilities enabled on the intake mapping. Supported values are `par_enrollment` (Private Action Runner enrollment; adding or removing it requires the `on_prem_runner_write` permission in addition to the permission to edit the mapping) and `remote_config` (ordinary Agent Remote Configuration, distinct from Remote Configuration Secrets; adding or removing it requires the permission to edit the mapping only). Private Action Runner requires Remote Configuration, so include `remote_config` when enabling `par_enrollment`. Removing a capability stops new workload token issuance for that capability once observed, while already-issued workload tokens for that capability remain valid until expiry (up to 5 minutes). If you omit this field when you create a mapping, no capabilities are enabled. The API rejects unknown and duplicate values.
	Capabilities []string `json:"capabilities,omitempty"`
	// Claim conditions that a token must match. Every condition must match. Provide `claim_matchers`
	// or `identity_pattern`, but not both. You can omit this field when the provider's issuer or
	// `required_claims` already restrict tokens to your organization.
	ClaimMatchers []OIDCCloudAuthClaimMatcherCreate `json:"claim_matchers,omitempty"`
	// Legacy glob pattern matched against the provider identity claim, up to 500 UTF-8 bytes. Provide
	// `identity_pattern` or `claim_matchers`, but not both. Datadog recommends `claim_matchers`.
	IdentityPattern *string `json:"identity_pattern,omitempty"`
	// UUID of the registered Custom OIDC provider.
	ProviderId uuid.UUID `json:"provider_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOIDCCloudAuthIntakeMappingCreateAttributes instantiates a new OIDCCloudAuthIntakeMappingCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOIDCCloudAuthIntakeMappingCreateAttributes(providerId uuid.UUID) *OIDCCloudAuthIntakeMappingCreateAttributes {
	this := OIDCCloudAuthIntakeMappingCreateAttributes{}
	this.ProviderId = providerId
	return &this
}

// NewOIDCCloudAuthIntakeMappingCreateAttributesWithDefaults instantiates a new OIDCCloudAuthIntakeMappingCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOIDCCloudAuthIntakeMappingCreateAttributesWithDefaults() *OIDCCloudAuthIntakeMappingCreateAttributes {
	this := OIDCCloudAuthIntakeMappingCreateAttributes{}
	return &this
}

// GetCapabilities returns the Capabilities field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetCapabilities() []string {
	if o == nil || o.Capabilities == nil {
		var ret []string
		return ret
	}
	return o.Capabilities
}

// GetCapabilitiesOk returns a tuple with the Capabilities field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetCapabilitiesOk() (*[]string, bool) {
	if o == nil || o.Capabilities == nil {
		return nil, false
	}
	return &o.Capabilities, true
}

// HasCapabilities returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) HasCapabilities() bool {
	return o != nil && o.Capabilities != nil
}

// SetCapabilities gets a reference to the given []string and assigns it to the Capabilities field.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) SetCapabilities(v []string) {
	o.Capabilities = v
}

// GetClaimMatchers returns the ClaimMatchers field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetClaimMatchers() []OIDCCloudAuthClaimMatcherCreate {
	if o == nil || o.ClaimMatchers == nil {
		var ret []OIDCCloudAuthClaimMatcherCreate
		return ret
	}
	return o.ClaimMatchers
}

// GetClaimMatchersOk returns a tuple with the ClaimMatchers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetClaimMatchersOk() (*[]OIDCCloudAuthClaimMatcherCreate, bool) {
	if o == nil || o.ClaimMatchers == nil {
		return nil, false
	}
	return &o.ClaimMatchers, true
}

// HasClaimMatchers returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) HasClaimMatchers() bool {
	return o != nil && o.ClaimMatchers != nil
}

// SetClaimMatchers gets a reference to the given []OIDCCloudAuthClaimMatcherCreate and assigns it to the ClaimMatchers field.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) SetClaimMatchers(v []OIDCCloudAuthClaimMatcherCreate) {
	o.ClaimMatchers = v
}

// GetIdentityPattern returns the IdentityPattern field value if set, zero value otherwise.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetIdentityPattern() string {
	if o == nil || o.IdentityPattern == nil {
		var ret string
		return ret
	}
	return *o.IdentityPattern
}

// GetIdentityPatternOk returns a tuple with the IdentityPattern field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetIdentityPatternOk() (*string, bool) {
	if o == nil || o.IdentityPattern == nil {
		return nil, false
	}
	return o.IdentityPattern, true
}

// HasIdentityPattern returns a boolean if a field has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) HasIdentityPattern() bool {
	return o != nil && o.IdentityPattern != nil
}

// SetIdentityPattern gets a reference to the given string and assigns it to the IdentityPattern field.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) SetIdentityPattern(v string) {
	o.IdentityPattern = &v
}

// GetProviderId returns the ProviderId field value.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetProviderId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ProviderId
}

// GetProviderIdOk returns a tuple with the ProviderId field value
// and a boolean to check if the value has been set.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) GetProviderIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProviderId, true
}

// SetProviderId sets field value.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) SetProviderId(v uuid.UUID) {
	o.ProviderId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OIDCCloudAuthIntakeMappingCreateAttributes) MarshalJSON() ([]byte, error) {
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
	if o.IdentityPattern != nil {
		toSerialize["identity_pattern"] = o.IdentityPattern
	}
	toSerialize["provider_id"] = o.ProviderId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OIDCCloudAuthIntakeMappingCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Capabilities    []string                          `json:"capabilities,omitempty"`
		ClaimMatchers   []OIDCCloudAuthClaimMatcherCreate `json:"claim_matchers,omitempty"`
		IdentityPattern *string                           `json:"identity_pattern,omitempty"`
		ProviderId      *uuid.UUID                        `json:"provider_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ProviderId == nil {
		return fmt.Errorf("required field provider_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"capabilities", "claim_matchers", "identity_pattern", "provider_id"})
	} else {
		return err
	}
	o.Capabilities = all.Capabilities
	o.ClaimMatchers = all.ClaimMatchers
	o.IdentityPattern = all.IdentityPattern
	o.ProviderId = *all.ProviderId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
