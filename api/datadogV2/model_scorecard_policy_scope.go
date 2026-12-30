// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScorecardPolicyScope The entities a rule or campaign applies to, as one entity query per kind. Replaces `scope_query` on rules and `entity_scope` on campaigns; do not send both.
type ScorecardPolicyScope struct {
	// One entry per entity kind. Each kind can appear only once.
	Scopes []ScorecardPolicyScopeEntry `json:"scopes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScorecardPolicyScope instantiates a new ScorecardPolicyScope object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScorecardPolicyScope(scopes []ScorecardPolicyScopeEntry) *ScorecardPolicyScope {
	this := ScorecardPolicyScope{}
	this.Scopes = scopes
	return &this
}

// NewScorecardPolicyScopeWithDefaults instantiates a new ScorecardPolicyScope object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScorecardPolicyScopeWithDefaults() *ScorecardPolicyScope {
	this := ScorecardPolicyScope{}
	return &this
}

// GetScopes returns the Scopes field value.
func (o *ScorecardPolicyScope) GetScopes() []ScorecardPolicyScopeEntry {
	if o == nil {
		var ret []ScorecardPolicyScopeEntry
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value
// and a boolean to check if the value has been set.
func (o *ScorecardPolicyScope) GetScopesOk() (*[]ScorecardPolicyScopeEntry, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scopes, true
}

// SetScopes sets field value.
func (o *ScorecardPolicyScope) SetScopes(v []ScorecardPolicyScopeEntry) {
	o.Scopes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScorecardPolicyScope) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["scopes"] = o.Scopes

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScorecardPolicyScope) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Scopes *[]ScorecardPolicyScopeEntry `json:"scopes"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Scopes == nil {
		return fmt.Errorf("required field scopes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"scopes"})
	} else {
		return err
	}
	o.Scopes = *all.Scopes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
