// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedEntityScopeAttributes Attributes of a legacy rule scope.
type RuleIncludedEntityScopeAttributes struct {
	// The scope query the rule uses.
	Active *string `json:"active,omitempty"`
	// The scope query set on the rule.
	Custom *string `json:"custom,omitempty"`
	// The scope query that a built-in rule always applies.
	Required *string `json:"required,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedEntityScopeAttributes instantiates a new RuleIncludedEntityScopeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedEntityScopeAttributes() *RuleIncludedEntityScopeAttributes {
	this := RuleIncludedEntityScopeAttributes{}
	return &this
}

// NewRuleIncludedEntityScopeAttributesWithDefaults instantiates a new RuleIncludedEntityScopeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedEntityScopeAttributesWithDefaults() *RuleIncludedEntityScopeAttributes {
	this := RuleIncludedEntityScopeAttributes{}
	return &this
}

// GetActive returns the Active field value if set, zero value otherwise.
func (o *RuleIncludedEntityScopeAttributes) GetActive() string {
	if o == nil || o.Active == nil {
		var ret string
		return ret
	}
	return *o.Active
}

// GetActiveOk returns a tuple with the Active field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedEntityScopeAttributes) GetActiveOk() (*string, bool) {
	if o == nil || o.Active == nil {
		return nil, false
	}
	return o.Active, true
}

// HasActive returns a boolean if a field has been set.
func (o *RuleIncludedEntityScopeAttributes) HasActive() bool {
	return o != nil && o.Active != nil
}

// SetActive gets a reference to the given string and assigns it to the Active field.
func (o *RuleIncludedEntityScopeAttributes) SetActive(v string) {
	o.Active = &v
}

// GetCustom returns the Custom field value if set, zero value otherwise.
func (o *RuleIncludedEntityScopeAttributes) GetCustom() string {
	if o == nil || o.Custom == nil {
		var ret string
		return ret
	}
	return *o.Custom
}

// GetCustomOk returns a tuple with the Custom field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedEntityScopeAttributes) GetCustomOk() (*string, bool) {
	if o == nil || o.Custom == nil {
		return nil, false
	}
	return o.Custom, true
}

// HasCustom returns a boolean if a field has been set.
func (o *RuleIncludedEntityScopeAttributes) HasCustom() bool {
	return o != nil && o.Custom != nil
}

// SetCustom gets a reference to the given string and assigns it to the Custom field.
func (o *RuleIncludedEntityScopeAttributes) SetCustom(v string) {
	o.Custom = &v
}

// GetRequired returns the Required field value if set, zero value otherwise.
func (o *RuleIncludedEntityScopeAttributes) GetRequired() string {
	if o == nil || o.Required == nil {
		var ret string
		return ret
	}
	return *o.Required
}

// GetRequiredOk returns a tuple with the Required field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedEntityScopeAttributes) GetRequiredOk() (*string, bool) {
	if o == nil || o.Required == nil {
		return nil, false
	}
	return o.Required, true
}

// HasRequired returns a boolean if a field has been set.
func (o *RuleIncludedEntityScopeAttributes) HasRequired() bool {
	return o != nil && o.Required != nil
}

// SetRequired gets a reference to the given string and assigns it to the Required field.
func (o *RuleIncludedEntityScopeAttributes) SetRequired(v string) {
	o.Required = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedEntityScopeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Active != nil {
		toSerialize["active"] = o.Active
	}
	if o.Custom != nil {
		toSerialize["custom"] = o.Custom
	}
	if o.Required != nil {
		toSerialize["required"] = o.Required
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleIncludedEntityScopeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Active   *string `json:"active,omitempty"`
		Custom   *string `json:"custom,omitempty"`
		Required *string `json:"required,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"active", "custom", "required"})
	} else {
		return err
	}
	o.Active = all.Active
	o.Custom = all.Custom
	o.Required = all.Required

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
