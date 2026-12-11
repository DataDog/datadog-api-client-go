// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ExecutionPolicyAWSScopeRule A rule restricting an AWS scope to specific regions.
type ExecutionPolicyAWSScopeRule struct {
	// The AWS regions this rule applies to.
	TargetRegions []string `json:"target_regions"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExecutionPolicyAWSScopeRule instantiates a new ExecutionPolicyAWSScopeRule object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExecutionPolicyAWSScopeRule(targetRegions []string) *ExecutionPolicyAWSScopeRule {
	this := ExecutionPolicyAWSScopeRule{}
	this.TargetRegions = targetRegions
	return &this
}

// NewExecutionPolicyAWSScopeRuleWithDefaults instantiates a new ExecutionPolicyAWSScopeRule object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExecutionPolicyAWSScopeRuleWithDefaults() *ExecutionPolicyAWSScopeRule {
	this := ExecutionPolicyAWSScopeRule{}
	return &this
}

// GetTargetRegions returns the TargetRegions field value.
func (o *ExecutionPolicyAWSScopeRule) GetTargetRegions() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.TargetRegions
}

// GetTargetRegionsOk returns a tuple with the TargetRegions field value
// and a boolean to check if the value has been set.
func (o *ExecutionPolicyAWSScopeRule) GetTargetRegionsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetRegions, true
}

// SetTargetRegions sets field value.
func (o *ExecutionPolicyAWSScopeRule) SetTargetRegions(v []string) {
	o.TargetRegions = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExecutionPolicyAWSScopeRule) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["target_regions"] = o.TargetRegions

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExecutionPolicyAWSScopeRule) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		TargetRegions *[]string `json:"target_regions"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.TargetRegions == nil {
		return fmt.Errorf("required field target_regions missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"target_regions"})
	} else {
		return err
	}
	o.TargetRegions = *all.TargetRegions

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
