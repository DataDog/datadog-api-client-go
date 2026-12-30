// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ScorecardIncludedPolicyScope The entities a rule or campaign applies to. For a rule, it is returned on create and update when the rule has a scope, and with `include=policy_scope` on list.
// For a campaign, it is returned whenever the campaign has a scope. Its ID is the ID of the rule or campaign.
type ScorecardIncludedPolicyScope struct {
	// Attributes of a policy scope.
	Attributes *ScorecardIncludedPolicyScopeAttributes `json:"attributes,omitempty"`
	// The ID of the rule or campaign the scope belongs to.
	Id string `json:"id"`
	// The JSON:API type for a policy scope.
	Type ScorecardIncludedPolicyScopeType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewScorecardIncludedPolicyScope instantiates a new ScorecardIncludedPolicyScope object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewScorecardIncludedPolicyScope(id string, typeVar ScorecardIncludedPolicyScopeType) *ScorecardIncludedPolicyScope {
	this := ScorecardIncludedPolicyScope{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewScorecardIncludedPolicyScopeWithDefaults instantiates a new ScorecardIncludedPolicyScope object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewScorecardIncludedPolicyScopeWithDefaults() *ScorecardIncludedPolicyScope {
	this := ScorecardIncludedPolicyScope{}
	var typeVar ScorecardIncludedPolicyScopeType = SCORECARDINCLUDEDPOLICYSCOPETYPE_POLICY_SCOPE
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *ScorecardIncludedPolicyScope) GetAttributes() ScorecardIncludedPolicyScopeAttributes {
	if o == nil || o.Attributes == nil {
		var ret ScorecardIncludedPolicyScopeAttributes
		return ret
	}
	return *o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ScorecardIncludedPolicyScope) GetAttributesOk() (*ScorecardIncludedPolicyScopeAttributes, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *ScorecardIncludedPolicyScope) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given ScorecardIncludedPolicyScopeAttributes and assigns it to the Attributes field.
func (o *ScorecardIncludedPolicyScope) SetAttributes(v ScorecardIncludedPolicyScopeAttributes) {
	o.Attributes = &v
}

// GetId returns the Id field value.
func (o *ScorecardIncludedPolicyScope) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *ScorecardIncludedPolicyScope) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *ScorecardIncludedPolicyScope) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *ScorecardIncludedPolicyScope) GetType() ScorecardIncludedPolicyScopeType {
	if o == nil {
		var ret ScorecardIncludedPolicyScopeType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ScorecardIncludedPolicyScope) GetTypeOk() (*ScorecardIncludedPolicyScopeType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ScorecardIncludedPolicyScope) SetType(v ScorecardIncludedPolicyScopeType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ScorecardIncludedPolicyScope) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Attributes != nil {
		toSerialize["attributes"] = o.Attributes
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ScorecardIncludedPolicyScope) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *ScorecardIncludedPolicyScopeAttributes `json:"attributes,omitempty"`
		Id         *string                                 `json:"id"`
		Type       *ScorecardIncludedPolicyScopeType       `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes != nil && all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = all.Attributes
	o.Id = *all.Id
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
