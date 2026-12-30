// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedPolicyScopeDiagnosticsAttributes Attributes of rule policy scope diagnostics.
type RuleIncludedPolicyScopeDiagnosticsAttributes struct {
	// One entry per entity kind that lost part of its scope.
	Scopes []RulePolicyScopeDiagnosticsEntry `json:"scopes,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedPolicyScopeDiagnosticsAttributes instantiates a new RuleIncludedPolicyScopeDiagnosticsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedPolicyScopeDiagnosticsAttributes() *RuleIncludedPolicyScopeDiagnosticsAttributes {
	this := RuleIncludedPolicyScopeDiagnosticsAttributes{}
	return &this
}

// NewRuleIncludedPolicyScopeDiagnosticsAttributesWithDefaults instantiates a new RuleIncludedPolicyScopeDiagnosticsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedPolicyScopeDiagnosticsAttributesWithDefaults() *RuleIncludedPolicyScopeDiagnosticsAttributes {
	this := RuleIncludedPolicyScopeDiagnosticsAttributes{}
	return &this
}

// GetScopes returns the Scopes field value if set, zero value otherwise.
func (o *RuleIncludedPolicyScopeDiagnosticsAttributes) GetScopes() []RulePolicyScopeDiagnosticsEntry {
	if o == nil || o.Scopes == nil {
		var ret []RulePolicyScopeDiagnosticsEntry
		return ret
	}
	return o.Scopes
}

// GetScopesOk returns a tuple with the Scopes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedPolicyScopeDiagnosticsAttributes) GetScopesOk() (*[]RulePolicyScopeDiagnosticsEntry, bool) {
	if o == nil || o.Scopes == nil {
		return nil, false
	}
	return &o.Scopes, true
}

// HasScopes returns a boolean if a field has been set.
func (o *RuleIncludedPolicyScopeDiagnosticsAttributes) HasScopes() bool {
	return o != nil && o.Scopes != nil
}

// SetScopes gets a reference to the given []RulePolicyScopeDiagnosticsEntry and assigns it to the Scopes field.
func (o *RuleIncludedPolicyScopeDiagnosticsAttributes) SetScopes(v []RulePolicyScopeDiagnosticsEntry) {
	o.Scopes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedPolicyScopeDiagnosticsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Scopes != nil {
		toSerialize["scopes"] = o.Scopes
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleIncludedPolicyScopeDiagnosticsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Scopes []RulePolicyScopeDiagnosticsEntry `json:"scopes,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"scopes"})
	} else {
		return err
	}
	o.Scopes = all.Scopes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
