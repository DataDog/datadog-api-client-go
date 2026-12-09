// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGroupingOnMatch Behavior applied when a signal matches a grouping strategy.
type SecurityAgentGroupingOnMatch struct {
	// Action taken when a signal matches a grouping strategy.
	Action SecurityAgentGroupingAction `json:"action"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGroupingOnMatch instantiates a new SecurityAgentGroupingOnMatch object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGroupingOnMatch(action SecurityAgentGroupingAction) *SecurityAgentGroupingOnMatch {
	this := SecurityAgentGroupingOnMatch{}
	this.Action = action
	return &this
}

// NewSecurityAgentGroupingOnMatchWithDefaults instantiates a new SecurityAgentGroupingOnMatch object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGroupingOnMatchWithDefaults() *SecurityAgentGroupingOnMatch {
	this := SecurityAgentGroupingOnMatch{}
	return &this
}

// GetAction returns the Action field value.
func (o *SecurityAgentGroupingOnMatch) GetAction() SecurityAgentGroupingAction {
	if o == nil {
		var ret SecurityAgentGroupingAction
		return ret
	}
	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGroupingOnMatch) GetActionOk() (*SecurityAgentGroupingAction, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value.
func (o *SecurityAgentGroupingOnMatch) SetAction(v SecurityAgentGroupingAction) {
	o.Action = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGroupingOnMatch) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["action"] = o.Action

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGroupingOnMatch) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action *SecurityAgentGroupingAction `json:"action"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Action == nil {
		return fmt.Errorf("required field action missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Action.IsValid() {
		hasInvalidField = true
	} else {
		o.Action = *all.Action
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
