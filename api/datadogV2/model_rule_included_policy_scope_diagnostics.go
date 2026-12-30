// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedPolicyScopeDiagnostics Parts of a rule's legacy `scope_query` that its `policy_scope` cannot express, returned with `include=policy_scope_diagnostics`.
// Returned only for rules that have such parts. Its ID is the ID of the rule.
type RuleIncludedPolicyScopeDiagnostics struct {
	// Attributes of rule policy scope diagnostics.
	Attributes *RuleIncludedPolicyScopeDiagnosticsAttributes `json:"attributes,omitempty"`
	// The unique ID for a scorecard rule.
	Id string `json:"id"`
	// The JSON:API type for rule policy scope diagnostics.
	Type RuleIncludedPolicyScopeDiagnosticsType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedPolicyScopeDiagnostics instantiates a new RuleIncludedPolicyScopeDiagnostics object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedPolicyScopeDiagnostics(id string, typeVar RuleIncludedPolicyScopeDiagnosticsType) *RuleIncludedPolicyScopeDiagnostics {
	this := RuleIncludedPolicyScopeDiagnostics{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewRuleIncludedPolicyScopeDiagnosticsWithDefaults instantiates a new RuleIncludedPolicyScopeDiagnostics object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedPolicyScopeDiagnosticsWithDefaults() *RuleIncludedPolicyScopeDiagnostics {
	this := RuleIncludedPolicyScopeDiagnostics{}
	var typeVar RuleIncludedPolicyScopeDiagnosticsType = RULEINCLUDEDPOLICYSCOPEDIAGNOSTICSTYPE_POLICY_SCOPE_DIAGNOSTICS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *RuleIncludedPolicyScopeDiagnostics) GetAttributes() RuleIncludedPolicyScopeDiagnosticsAttributes {
	if o == nil || o.Attributes == nil {
		var ret RuleIncludedPolicyScopeDiagnosticsAttributes
		return ret
	}
	return *o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedPolicyScopeDiagnostics) GetAttributesOk() (*RuleIncludedPolicyScopeDiagnosticsAttributes, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *RuleIncludedPolicyScopeDiagnostics) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given RuleIncludedPolicyScopeDiagnosticsAttributes and assigns it to the Attributes field.
func (o *RuleIncludedPolicyScopeDiagnostics) SetAttributes(v RuleIncludedPolicyScopeDiagnosticsAttributes) {
	o.Attributes = &v
}

// GetId returns the Id field value.
func (o *RuleIncludedPolicyScopeDiagnostics) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *RuleIncludedPolicyScopeDiagnostics) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *RuleIncludedPolicyScopeDiagnostics) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *RuleIncludedPolicyScopeDiagnostics) GetType() RuleIncludedPolicyScopeDiagnosticsType {
	if o == nil {
		var ret RuleIncludedPolicyScopeDiagnosticsType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RuleIncludedPolicyScopeDiagnostics) GetTypeOk() (*RuleIncludedPolicyScopeDiagnosticsType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RuleIncludedPolicyScopeDiagnostics) SetType(v RuleIncludedPolicyScopeDiagnosticsType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedPolicyScopeDiagnostics) MarshalJSON() ([]byte, error) {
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
func (o *RuleIncludedPolicyScopeDiagnostics) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *RuleIncludedPolicyScopeDiagnosticsAttributes `json:"attributes,omitempty"`
		Id         *string                                       `json:"id"`
		Type       *RuleIncludedPolicyScopeDiagnosticsType       `json:"type"`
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
