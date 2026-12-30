// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedTemplateAttributes Attributes of a built-in rule template.
type RuleIncludedTemplateAttributes struct {
	// The default DDSQL query of the built-in rule.
	PolicyDefinition *string `json:"policy_definition,omitempty"`
	// How the built-in rule is evaluated by default.
	PolicyType *string `json:"policy_type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedTemplateAttributes instantiates a new RuleIncludedTemplateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedTemplateAttributes() *RuleIncludedTemplateAttributes {
	this := RuleIncludedTemplateAttributes{}
	return &this
}

// NewRuleIncludedTemplateAttributesWithDefaults instantiates a new RuleIncludedTemplateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedTemplateAttributesWithDefaults() *RuleIncludedTemplateAttributes {
	this := RuleIncludedTemplateAttributes{}
	return &this
}

// GetPolicyDefinition returns the PolicyDefinition field value if set, zero value otherwise.
func (o *RuleIncludedTemplateAttributes) GetPolicyDefinition() string {
	if o == nil || o.PolicyDefinition == nil {
		var ret string
		return ret
	}
	return *o.PolicyDefinition
}

// GetPolicyDefinitionOk returns a tuple with the PolicyDefinition field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedTemplateAttributes) GetPolicyDefinitionOk() (*string, bool) {
	if o == nil || o.PolicyDefinition == nil {
		return nil, false
	}
	return o.PolicyDefinition, true
}

// HasPolicyDefinition returns a boolean if a field has been set.
func (o *RuleIncludedTemplateAttributes) HasPolicyDefinition() bool {
	return o != nil && o.PolicyDefinition != nil
}

// SetPolicyDefinition gets a reference to the given string and assigns it to the PolicyDefinition field.
func (o *RuleIncludedTemplateAttributes) SetPolicyDefinition(v string) {
	o.PolicyDefinition = &v
}

// GetPolicyType returns the PolicyType field value if set, zero value otherwise.
func (o *RuleIncludedTemplateAttributes) GetPolicyType() string {
	if o == nil || o.PolicyType == nil {
		var ret string
		return ret
	}
	return *o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedTemplateAttributes) GetPolicyTypeOk() (*string, bool) {
	if o == nil || o.PolicyType == nil {
		return nil, false
	}
	return o.PolicyType, true
}

// HasPolicyType returns a boolean if a field has been set.
func (o *RuleIncludedTemplateAttributes) HasPolicyType() bool {
	return o != nil && o.PolicyType != nil
}

// SetPolicyType gets a reference to the given string and assigns it to the PolicyType field.
func (o *RuleIncludedTemplateAttributes) SetPolicyType(v string) {
	o.PolicyType = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedTemplateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.PolicyDefinition != nil {
		toSerialize["policy_definition"] = o.PolicyDefinition
	}
	if o.PolicyType != nil {
		toSerialize["policy_type"] = o.PolicyType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleIncludedTemplateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		PolicyDefinition *string `json:"policy_definition,omitempty"`
		PolicyType       *string `json:"policy_type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"policy_definition", "policy_type"})
	} else {
		return err
	}
	o.PolicyDefinition = all.PolicyDefinition
	o.PolicyType = all.PolicyType

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
