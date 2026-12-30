// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedExecutionState The latest evaluation and indexing of a rule, returned with `include=execution_state`.
// After a change to a rule, its outcomes are up to date once `indexing` has a `completed_at` later than the change, and `evaluation` too for a `ddsql` rule.
// Returned only for rules that have run at least once. Its ID is the ID of the rule.
type RuleIncludedExecutionState struct {
	// Attributes of a rule execution state.
	Attributes *RuleIncludedExecutionStateAttributes `json:"attributes,omitempty"`
	// The unique ID for a scorecard rule.
	Id string `json:"id"`
	// The JSON:API type for a rule execution state.
	Type RuleIncludedExecutionStateType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedExecutionState instantiates a new RuleIncludedExecutionState object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedExecutionState(id string, typeVar RuleIncludedExecutionStateType) *RuleIncludedExecutionState {
	this := RuleIncludedExecutionState{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewRuleIncludedExecutionStateWithDefaults instantiates a new RuleIncludedExecutionState object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedExecutionStateWithDefaults() *RuleIncludedExecutionState {
	this := RuleIncludedExecutionState{}
	var typeVar RuleIncludedExecutionStateType = RULEINCLUDEDEXECUTIONSTATETYPE_EXECUTION_STATE
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *RuleIncludedExecutionState) GetAttributes() RuleIncludedExecutionStateAttributes {
	if o == nil || o.Attributes == nil {
		var ret RuleIncludedExecutionStateAttributes
		return ret
	}
	return *o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedExecutionState) GetAttributesOk() (*RuleIncludedExecutionStateAttributes, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *RuleIncludedExecutionState) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given RuleIncludedExecutionStateAttributes and assigns it to the Attributes field.
func (o *RuleIncludedExecutionState) SetAttributes(v RuleIncludedExecutionStateAttributes) {
	o.Attributes = &v
}

// GetId returns the Id field value.
func (o *RuleIncludedExecutionState) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *RuleIncludedExecutionState) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *RuleIncludedExecutionState) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *RuleIncludedExecutionState) GetType() RuleIncludedExecutionStateType {
	if o == nil {
		var ret RuleIncludedExecutionStateType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RuleIncludedExecutionState) GetTypeOk() (*RuleIncludedExecutionStateType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RuleIncludedExecutionState) SetType(v RuleIncludedExecutionStateType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedExecutionState) MarshalJSON() ([]byte, error) {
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
func (o *RuleIncludedExecutionState) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *RuleIncludedExecutionStateAttributes `json:"attributes,omitempty"`
		Id         *string                               `json:"id"`
		Type       *RuleIncludedExecutionStateType       `json:"type"`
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
