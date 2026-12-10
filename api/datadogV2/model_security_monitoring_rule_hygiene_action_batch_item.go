// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionBatchItem A hygiene action to record on a rule.
type SecurityMonitoringRuleHygieneActionBatchItem struct {
	// A hygiene action on a rule.
	// - `MUTED`: overrides the rule's health status for 30 days.
	// - `ACK`: overrides the rule's health status until the rule's detection logic changes and the rule has health data for the new version. Updates that only change the rule's name, message, tags, or notifications do not end an `ACK`.
	// - `NO_ACTION`: clears any previous override.
	Action SecurityMonitoringRuleHygieneActionType `json:"action"`
	// A note explaining the action.
	Note *string `json:"note,omitempty"`
	// The ID of the detection rule.
	RuleId string `json:"ruleId"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHygieneActionBatchItem instantiates a new SecurityMonitoringRuleHygieneActionBatchItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHygieneActionBatchItem(action SecurityMonitoringRuleHygieneActionType, ruleId string) *SecurityMonitoringRuleHygieneActionBatchItem {
	this := SecurityMonitoringRuleHygieneActionBatchItem{}
	this.Action = action
	this.RuleId = ruleId
	return &this
}

// NewSecurityMonitoringRuleHygieneActionBatchItemWithDefaults instantiates a new SecurityMonitoringRuleHygieneActionBatchItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHygieneActionBatchItemWithDefaults() *SecurityMonitoringRuleHygieneActionBatchItem {
	this := SecurityMonitoringRuleHygieneActionBatchItem{}
	return &this
}

// GetAction returns the Action field value.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetAction() SecurityMonitoringRuleHygieneActionType {
	if o == nil {
		var ret SecurityMonitoringRuleHygieneActionType
		return ret
	}
	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetActionOk() (*SecurityMonitoringRuleHygieneActionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) SetAction(v SecurityMonitoringRuleHygieneActionType) {
	o.Action = v
}

// GetNote returns the Note field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetNote() string {
	if o == nil || o.Note == nil {
		var ret string
		return ret
	}
	return *o.Note
}

// GetNoteOk returns a tuple with the Note field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetNoteOk() (*string, bool) {
	if o == nil || o.Note == nil {
		return nil, false
	}
	return o.Note, true
}

// HasNote returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) HasNote() bool {
	return o != nil && o.Note != nil
}

// SetNote gets a reference to the given string and assigns it to the Note field.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) SetNote(v string) {
	o.Note = &v
}

// GetRuleId returns the RuleId field value.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetRuleId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) GetRuleIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleId, true
}

// SetRuleId sets field value.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) SetRuleId(v string) {
	o.RuleId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHygieneActionBatchItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["action"] = o.Action
	if o.Note != nil {
		toSerialize["note"] = o.Note
	}
	toSerialize["ruleId"] = o.RuleId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHygieneActionBatchItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action *SecurityMonitoringRuleHygieneActionType `json:"action"`
		Note   *string                                  `json:"note,omitempty"`
		RuleId *string                                  `json:"ruleId"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Action == nil {
		return fmt.Errorf("required field action missing")
	}
	if all.RuleId == nil {
		return fmt.Errorf("required field ruleId missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "note", "ruleId"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Action.IsValid() {
		hasInvalidField = true
	} else {
		o.Action = *all.Action
	}
	o.Note = all.Note
	o.RuleId = *all.RuleId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
