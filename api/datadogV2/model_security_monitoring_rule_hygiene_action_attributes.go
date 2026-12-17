// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHygieneActionAttributes Attributes of the hygiene action of a rule.
type SecurityMonitoringRuleHygieneActionAttributes struct {
	// A hygiene action on a rule.
	// - `MUTED`: overrides the rule's health status for 30 days.
	// - `ACK`: overrides the rule's health status until the rule's detection logic changes and the rule has health data for the new version. Updates that only change the rule's name, message, tags, or notifications do not end an `ACK`.
	// - `NO_ACTION`: clears any previous override.
	Action SecurityMonitoringRuleHygieneActionType `json:"action"`
	// The ID of the user who recorded the action. Not present when the rule has no recorded action.
	ActionAuthorId *string `json:"actionAuthorId,omitempty"`
	// The ID of the recorded action. Not present when the rule has no recorded action.
	ActionId *string `json:"actionId,omitempty"`
	// The rule compatible version of the rule when the action was recorded.
	AppliesToRuleCompatibleVersion int64 `json:"appliesToRuleCompatibleVersion"`
	// The time the action was recorded, as a Unix timestamp in milliseconds. Not present when the rule has no recorded action.
	CreatedAt *int64 `json:"createdAt,omitempty"`
	// The note explaining the action. Empty when no note was given.
	Note string `json:"note"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHygieneActionAttributes instantiates a new SecurityMonitoringRuleHygieneActionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHygieneActionAttributes(action SecurityMonitoringRuleHygieneActionType, appliesToRuleCompatibleVersion int64, note string) *SecurityMonitoringRuleHygieneActionAttributes {
	this := SecurityMonitoringRuleHygieneActionAttributes{}
	this.Action = action
	this.AppliesToRuleCompatibleVersion = appliesToRuleCompatibleVersion
	this.Note = note
	return &this
}

// NewSecurityMonitoringRuleHygieneActionAttributesWithDefaults instantiates a new SecurityMonitoringRuleHygieneActionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHygieneActionAttributesWithDefaults() *SecurityMonitoringRuleHygieneActionAttributes {
	this := SecurityMonitoringRuleHygieneActionAttributes{}
	return &this
}

// GetAction returns the Action field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetAction() SecurityMonitoringRuleHygieneActionType {
	if o == nil {
		var ret SecurityMonitoringRuleHygieneActionType
		return ret
	}
	return o.Action
}

// GetActionOk returns a tuple with the Action field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetActionOk() (*SecurityMonitoringRuleHygieneActionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Action, true
}

// SetAction sets field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetAction(v SecurityMonitoringRuleHygieneActionType) {
	o.Action = v
}

// GetActionAuthorId returns the ActionAuthorId field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetActionAuthorId() string {
	if o == nil || o.ActionAuthorId == nil {
		var ret string
		return ret
	}
	return *o.ActionAuthorId
}

// GetActionAuthorIdOk returns a tuple with the ActionAuthorId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetActionAuthorIdOk() (*string, bool) {
	if o == nil || o.ActionAuthorId == nil {
		return nil, false
	}
	return o.ActionAuthorId, true
}

// HasActionAuthorId returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) HasActionAuthorId() bool {
	return o != nil && o.ActionAuthorId != nil
}

// SetActionAuthorId gets a reference to the given string and assigns it to the ActionAuthorId field.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetActionAuthorId(v string) {
	o.ActionAuthorId = &v
}

// GetActionId returns the ActionId field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetActionId() string {
	if o == nil || o.ActionId == nil {
		var ret string
		return ret
	}
	return *o.ActionId
}

// GetActionIdOk returns a tuple with the ActionId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetActionIdOk() (*string, bool) {
	if o == nil || o.ActionId == nil {
		return nil, false
	}
	return o.ActionId, true
}

// HasActionId returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) HasActionId() bool {
	return o != nil && o.ActionId != nil
}

// SetActionId gets a reference to the given string and assigns it to the ActionId field.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetActionId(v string) {
	o.ActionId = &v
}

// GetAppliesToRuleCompatibleVersion returns the AppliesToRuleCompatibleVersion field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetAppliesToRuleCompatibleVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.AppliesToRuleCompatibleVersion
}

// GetAppliesToRuleCompatibleVersionOk returns a tuple with the AppliesToRuleCompatibleVersion field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetAppliesToRuleCompatibleVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AppliesToRuleCompatibleVersion, true
}

// SetAppliesToRuleCompatibleVersion sets field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetAppliesToRuleCompatibleVersion(v int64) {
	o.AppliesToRuleCompatibleVersion = v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetCreatedAt() int64 {
	if o == nil || o.CreatedAt == nil {
		var ret int64
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetCreatedAtOk() (*int64, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given int64 and assigns it to the CreatedAt field.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetCreatedAt(v int64) {
	o.CreatedAt = &v
}

// GetNote returns the Note field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetNote() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Note
}

// GetNoteOk returns a tuple with the Note field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHygieneActionAttributes) GetNoteOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Note, true
}

// SetNote sets field value.
func (o *SecurityMonitoringRuleHygieneActionAttributes) SetNote(v string) {
	o.Note = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHygieneActionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["action"] = o.Action
	if o.ActionAuthorId != nil {
		toSerialize["actionAuthorId"] = o.ActionAuthorId
	}
	if o.ActionId != nil {
		toSerialize["actionId"] = o.ActionId
	}
	toSerialize["appliesToRuleCompatibleVersion"] = o.AppliesToRuleCompatibleVersion
	if o.CreatedAt != nil {
		toSerialize["createdAt"] = o.CreatedAt
	}
	toSerialize["note"] = o.Note

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHygieneActionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action                         *SecurityMonitoringRuleHygieneActionType `json:"action"`
		ActionAuthorId                 *string                                  `json:"actionAuthorId,omitempty"`
		ActionId                       *string                                  `json:"actionId,omitempty"`
		AppliesToRuleCompatibleVersion *int64                                   `json:"appliesToRuleCompatibleVersion"`
		CreatedAt                      *int64                                   `json:"createdAt,omitempty"`
		Note                           *string                                  `json:"note"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Action == nil {
		return fmt.Errorf("required field action missing")
	}
	if all.AppliesToRuleCompatibleVersion == nil {
		return fmt.Errorf("required field appliesToRuleCompatibleVersion missing")
	}
	if all.Note == nil {
		return fmt.Errorf("required field note missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "actionAuthorId", "actionId", "appliesToRuleCompatibleVersion", "createdAt", "note"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Action.IsValid() {
		hasInvalidField = true
	} else {
		o.Action = *all.Action
	}
	o.ActionAuthorId = all.ActionAuthorId
	o.ActionId = all.ActionId
	o.AppliesToRuleCompatibleVersion = *all.AppliesToRuleCompatibleVersion
	o.CreatedAt = all.CreatedAt
	o.Note = *all.Note

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
