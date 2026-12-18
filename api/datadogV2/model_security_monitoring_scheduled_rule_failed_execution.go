// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleFailedExecution A failure from the rule's execution history.
type SecurityMonitoringScheduledRuleFailedExecution struct {
	// The time of the failure, in milliseconds since the Unix epoch.
	FailedAt int64 `json:"failedAt"`
	// The failure category. `rule_configuration` means the rule, or the dataset it references, can't run as written. `query_result_too_large` means the query result is too large. `internal_error` means an internal error occurred, usually temporary. `unknown` means the failure details are unavailable, for example because they aged out of the history.
	FailureReason SecurityMonitoringScheduledRuleFailureReason `json:"failureReason"`
	// A message about the failure.
	Hint string `json:"hint"`
	// The compatible version of the rule when the execution failed. Compare with `currentRuleCompatibleVersion` to see whether the failure occurred on the current version.
	RuleCompatibleVersion int64 `json:"ruleCompatibleVersion"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringScheduledRuleFailedExecution instantiates a new SecurityMonitoringScheduledRuleFailedExecution object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringScheduledRuleFailedExecution(failedAt int64, failureReason SecurityMonitoringScheduledRuleFailureReason, hint string, ruleCompatibleVersion int64) *SecurityMonitoringScheduledRuleFailedExecution {
	this := SecurityMonitoringScheduledRuleFailedExecution{}
	this.FailedAt = failedAt
	this.FailureReason = failureReason
	this.Hint = hint
	this.RuleCompatibleVersion = ruleCompatibleVersion
	return &this
}

// NewSecurityMonitoringScheduledRuleFailedExecutionWithDefaults instantiates a new SecurityMonitoringScheduledRuleFailedExecution object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringScheduledRuleFailedExecutionWithDefaults() *SecurityMonitoringScheduledRuleFailedExecution {
	this := SecurityMonitoringScheduledRuleFailedExecution{}
	return &this
}

// GetFailedAt returns the FailedAt field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetFailedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FailedAt
}

// GetFailedAtOk returns a tuple with the FailedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetFailedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailedAt, true
}

// SetFailedAt sets field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) SetFailedAt(v int64) {
	o.FailedAt = v
}

// GetFailureReason returns the FailureReason field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetFailureReason() SecurityMonitoringScheduledRuleFailureReason {
	if o == nil {
		var ret SecurityMonitoringScheduledRuleFailureReason
		return ret
	}
	return o.FailureReason
}

// GetFailureReasonOk returns a tuple with the FailureReason field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetFailureReasonOk() (*SecurityMonitoringScheduledRuleFailureReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailureReason, true
}

// SetFailureReason sets field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) SetFailureReason(v SecurityMonitoringScheduledRuleFailureReason) {
	o.FailureReason = v
}

// GetHint returns the Hint field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetHint() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Hint
}

// GetHintOk returns a tuple with the Hint field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetHintOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Hint, true
}

// SetHint sets field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) SetHint(v string) {
	o.Hint = v
}

// GetRuleCompatibleVersion returns the RuleCompatibleVersion field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetRuleCompatibleVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RuleCompatibleVersion
}

// GetRuleCompatibleVersionOk returns a tuple with the RuleCompatibleVersion field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleFailedExecution) GetRuleCompatibleVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleCompatibleVersion, true
}

// SetRuleCompatibleVersion sets field value.
func (o *SecurityMonitoringScheduledRuleFailedExecution) SetRuleCompatibleVersion(v int64) {
	o.RuleCompatibleVersion = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringScheduledRuleFailedExecution) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["failedAt"] = o.FailedAt
	toSerialize["failureReason"] = o.FailureReason
	toSerialize["hint"] = o.Hint
	toSerialize["ruleCompatibleVersion"] = o.RuleCompatibleVersion

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringScheduledRuleFailedExecution) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FailedAt              *int64                                        `json:"failedAt"`
		FailureReason         *SecurityMonitoringScheduledRuleFailureReason `json:"failureReason"`
		Hint                  *string                                       `json:"hint"`
		RuleCompatibleVersion *int64                                        `json:"ruleCompatibleVersion"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FailedAt == nil {
		return fmt.Errorf("required field failedAt missing")
	}
	if all.FailureReason == nil {
		return fmt.Errorf("required field failureReason missing")
	}
	if all.Hint == nil {
		return fmt.Errorf("required field hint missing")
	}
	if all.RuleCompatibleVersion == nil {
		return fmt.Errorf("required field ruleCompatibleVersion missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"failedAt", "failureReason", "hint", "ruleCompatibleVersion"})
	} else {
		return err
	}

	hasInvalidField := false
	o.FailedAt = *all.FailedAt
	if !all.FailureReason.IsValid() {
		hasInvalidField = true
	} else {
		o.FailureReason = *all.FailureReason
	}
	o.Hint = *all.Hint
	o.RuleCompatibleVersion = *all.RuleCompatibleVersion

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
