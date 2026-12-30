// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScorecardIncludedPolicyScopeAttributes Attributes of a policy scope.
type ScorecardIncludedPolicyScopeAttributes struct {
	// One entry per entity kind.
	Scopes []ScorecardPolicyScopeEntry `json:"scopes,omitempty"`
	// The entity kinds the scope can use. Set only on built-in rules, which cannot be scoped to other kinds.
	SupportedKinds []string `json:"supported_kinds,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScorecardIncludedPolicyScopeAttributes instantiates a new ScorecardIncludedPolicyScopeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScorecardIncludedPolicyScopeAttributes() *ScorecardIncludedPolicyScopeAttributes {
	this := ScorecardIncludedPolicyScopeAttributes{}
	return &this
}

// NewScorecardIncludedPolicyScopeAttributesWithDefaults instantiates a new ScorecardIncludedPolicyScopeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScorecardIncludedPolicyScopeAttributesWithDefaults() *ScorecardIncludedPolicyScopeAttributes {
	this := ScorecardIncludedPolicyScopeAttributes{}
	return &this
}

// GetScopes returns the Scopes field value if set, zero value otherwise.
func (o *ScorecardIncludedPolicyScopeAttributes) GetScopes() []ScorecardPolicyScopeEntry {
	if o == nil || o.Scopes == nil {
		var ret []ScorecardPolicyScopeEntry
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScorecardIncludedPolicyScopeAttributes) GetScopesOk() (*[]ScorecardPolicyScopeEntry, bool) {
	if o == nil || o.Scopes == nil {
		return nil, false
	}
	return &o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *ScorecardIncludedPolicyScopeAttributes) HasScopes() bool {
	return o != nil && o.Scopes != nil
}

// SetScopes gets a reference to the given []ScorecardPolicyScopeEntry and assigns it to the Scopes field.
func (o *ScorecardIncludedPolicyScopeAttributes) SetScopes(v []ScorecardPolicyScopeEntry) {
	o.Scopes = v
}

// GetSupportedKinds returns the SupportedKinds field value if set, zero value otherwise.
func (o *ScorecardIncludedPolicyScopeAttributes) GetSupportedKinds() []string {
	if o == nil || o.SupportedKinds == nil {
		var ret []string
		return ret
	}
	return o.SupportedKinds
}

// GetSupportedKindsOk returns a tuple with the SupportedKinds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScorecardIncludedPolicyScopeAttributes) GetSupportedKindsOk() (*[]string, bool) {
	if o == nil || o.SupportedKinds == nil {
		return nil, false
	}
	return &o.SupportedKinds, true
}

// HasSupportedKinds returns a boolean if a field has been set.
func (o *ScorecardIncludedPolicyScopeAttributes) HasSupportedKinds() bool {
	return o != nil && o.SupportedKinds != nil
}

// SetSupportedKinds gets a reference to the given []string and assigns it to the SupportedKinds field.
func (o *ScorecardIncludedPolicyScopeAttributes) SetSupportedKinds(v []string) {
	o.SupportedKinds = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScorecardIncludedPolicyScopeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Scopes != nil {
		toSerialize["scopes"] = o.Scopes
	}
	if o.SupportedKinds != nil {
		toSerialize["supported_kinds"] = o.SupportedKinds
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScorecardIncludedPolicyScopeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Scopes         []ScorecardPolicyScopeEntry `json:"scopes,omitempty"`
		SupportedKinds []string                    `json:"supported_kinds,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"scopes", "supported_kinds"})
	} else {
		return err
	}
	o.Scopes = all.Scopes
	o.SupportedKinds = all.SupportedKinds

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
