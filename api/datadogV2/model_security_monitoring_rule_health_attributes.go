// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthAttributes Attributes of the health detail of a rule.
type SecurityMonitoringRuleHealthAttributes struct {
	// The note of the hygiene action that overrides the status, or `null` if no action overrides it.
	ActionNote datadog.NullableString `json:"actionNote"`
	// The presence of each field the rule's queries rely on.
	FieldPresence []SecurityMonitoringRuleHealthFieldPresence `json:"fieldPresence"`
	// The time the rule health was last evaluated, as a Unix timestamp in milliseconds.
	LastEvaluatedAt int64 `json:"lastEvaluatedAt"`
	// The detection rule's compatible version that the health data was computed for: the version of
	// the rule at which its detection logic last changed. Updates that only change the rule's name,
	// message, tags, or notifications do not change this value.
	RuleCompatibleVersion int64 `json:"ruleCompatibleVersion"`
	// The ID of the detection rule.
	RuleId string `json:"ruleId"`
	// The health status of a rule.
	// - `UNSUPPORTED`: the rule has no health data.
	// - `MONITORING`: no issue was found with the fields the rule relies on.
	// - `NEEDS_ATTENTION`: one or more fields the rule relies on show an issue.
	// - `MUTED`: a `MUTED` hygiene action overrides the status, for 30 days.
	// - `ACK`: an `ACK` hygiene action overrides the status, until the rule's detection logic changes and the rule has health data for the new version. Updates that only change the rule's name, message, tags, or notifications do not end an `ACK`.
	Status SecurityMonitoringRuleHealthStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHealthAttributes instantiates a new SecurityMonitoringRuleHealthAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHealthAttributes(actionNote datadog.NullableString, fieldPresence []SecurityMonitoringRuleHealthFieldPresence, lastEvaluatedAt int64, ruleCompatibleVersion int64, ruleId string, status SecurityMonitoringRuleHealthStatus) *SecurityMonitoringRuleHealthAttributes {
	this := SecurityMonitoringRuleHealthAttributes{}
	this.ActionNote = actionNote
	this.FieldPresence = fieldPresence
	this.LastEvaluatedAt = lastEvaluatedAt
	this.RuleCompatibleVersion = ruleCompatibleVersion
	this.RuleId = ruleId
	this.Status = status
	return &this
}

// NewSecurityMonitoringRuleHealthAttributesWithDefaults instantiates a new SecurityMonitoringRuleHealthAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHealthAttributesWithDefaults() *SecurityMonitoringRuleHealthAttributes {
	this := SecurityMonitoringRuleHealthAttributes{}
	return &this
}

// GetActionNote returns the ActionNote field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SecurityMonitoringRuleHealthAttributes) GetActionNote() string {
	if o == nil || o.ActionNote.Get() == nil {
		var ret string
		return ret
	}
	return *o.ActionNote.Get()
}

// GetActionNoteOk returns a tuple with the ActionNote field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringRuleHealthAttributes) GetActionNoteOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.ActionNote.Get(), o.ActionNote.IsSet()
}

// SetActionNote sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetActionNote(v string) {
	o.ActionNote.Set(&v)
}

// GetFieldPresence returns the FieldPresence field value.
func (o *SecurityMonitoringRuleHealthAttributes) GetFieldPresence() []SecurityMonitoringRuleHealthFieldPresence {
	if o == nil {
		var ret []SecurityMonitoringRuleHealthFieldPresence
		return ret
	}
	return o.FieldPresence
}

// GetFieldPresenceOk returns a tuple with the FieldPresence field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthAttributes) GetFieldPresenceOk() (*[]SecurityMonitoringRuleHealthFieldPresence, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FieldPresence, true
}

// SetFieldPresence sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetFieldPresence(v []SecurityMonitoringRuleHealthFieldPresence) {
	o.FieldPresence = v
}

// GetLastEvaluatedAt returns the LastEvaluatedAt field value.
func (o *SecurityMonitoringRuleHealthAttributes) GetLastEvaluatedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.LastEvaluatedAt
}

// GetLastEvaluatedAtOk returns a tuple with the LastEvaluatedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthAttributes) GetLastEvaluatedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastEvaluatedAt, true
}

// SetLastEvaluatedAt sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetLastEvaluatedAt(v int64) {
	o.LastEvaluatedAt = v
}

// GetRuleCompatibleVersion returns the RuleCompatibleVersion field value.
func (o *SecurityMonitoringRuleHealthAttributes) GetRuleCompatibleVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RuleCompatibleVersion
}

// GetRuleCompatibleVersionOk returns a tuple with the RuleCompatibleVersion field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthAttributes) GetRuleCompatibleVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleCompatibleVersion, true
}

// SetRuleCompatibleVersion sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetRuleCompatibleVersion(v int64) {
	o.RuleCompatibleVersion = v
}

// GetRuleId returns the RuleId field value.
func (o *SecurityMonitoringRuleHealthAttributes) GetRuleId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleId
}

// GetRuleIdOk returns a tuple with the RuleId field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthAttributes) GetRuleIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleId, true
}

// SetRuleId sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetRuleId(v string) {
	o.RuleId = v
}

// GetStatus returns the Status field value.
func (o *SecurityMonitoringRuleHealthAttributes) GetStatus() SecurityMonitoringRuleHealthStatus {
	if o == nil {
		var ret SecurityMonitoringRuleHealthStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthAttributes) GetStatusOk() (*SecurityMonitoringRuleHealthStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityMonitoringRuleHealthAttributes) SetStatus(v SecurityMonitoringRuleHealthStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHealthAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["actionNote"] = o.ActionNote.Get()
	toSerialize["fieldPresence"] = o.FieldPresence
	toSerialize["lastEvaluatedAt"] = o.LastEvaluatedAt
	toSerialize["ruleCompatibleVersion"] = o.RuleCompatibleVersion
	toSerialize["ruleId"] = o.RuleId
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHealthAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionNote            datadog.NullableString                       `json:"actionNote"`
		FieldPresence         *[]SecurityMonitoringRuleHealthFieldPresence `json:"fieldPresence"`
		LastEvaluatedAt       *int64                                       `json:"lastEvaluatedAt"`
		RuleCompatibleVersion *int64                                       `json:"ruleCompatibleVersion"`
		RuleId                *string                                      `json:"ruleId"`
		Status                *SecurityMonitoringRuleHealthStatus          `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if !all.ActionNote.IsSet() {
		return fmt.Errorf("required field actionNote missing")
	}
	if all.FieldPresence == nil {
		return fmt.Errorf("required field fieldPresence missing")
	}
	if all.LastEvaluatedAt == nil {
		return fmt.Errorf("required field lastEvaluatedAt missing")
	}
	if all.RuleCompatibleVersion == nil {
		return fmt.Errorf("required field ruleCompatibleVersion missing")
	}
	if all.RuleId == nil {
		return fmt.Errorf("required field ruleId missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actionNote", "fieldPresence", "lastEvaluatedAt", "ruleCompatibleVersion", "ruleId", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActionNote = all.ActionNote
	o.FieldPresence = *all.FieldPresence
	o.LastEvaluatedAt = *all.LastEvaluatedAt
	o.RuleCompatibleVersion = *all.RuleCompatibleVersion
	o.RuleId = *all.RuleId
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
