// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleLastFailure The most recent execution failure on the current compatible version.
type SecurityMonitoringScheduledRuleLastFailure struct {
	// The time of the failure, in milliseconds since the Unix epoch.
	FailedAt int64 `json:"failedAt"`
	// The failure category. `rule_configuration` means the rule, or the dataset it references, can't run as written. `query_result_too_large` means the query result is too large. `internal_error` means an internal error occurred, usually temporary. `unknown` means the failure details are unavailable, for example because they aged out of the history.
	FailureReason SecurityMonitoringScheduledRuleFailureReason `json:"failureReason"`
	// A message about the failure.
	Hint string `json:"hint"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringScheduledRuleLastFailure instantiates a new SecurityMonitoringScheduledRuleLastFailure object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringScheduledRuleLastFailure(failedAt int64, failureReason SecurityMonitoringScheduledRuleFailureReason, hint string) *SecurityMonitoringScheduledRuleLastFailure {
	this := SecurityMonitoringScheduledRuleLastFailure{}
	this.FailedAt = failedAt
	this.FailureReason = failureReason
	this.Hint = hint
	return &this
}

// NewSecurityMonitoringScheduledRuleLastFailureWithDefaults instantiates a new SecurityMonitoringScheduledRuleLastFailure object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringScheduledRuleLastFailureWithDefaults() *SecurityMonitoringScheduledRuleLastFailure {
	this := SecurityMonitoringScheduledRuleLastFailure{}
	return &this
}

// GetFailedAt returns the FailedAt field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetFailedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.FailedAt
}

// GetFailedAtOk returns a tuple with the FailedAt field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetFailedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailedAt, true
}

// SetFailedAt sets field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) SetFailedAt(v int64) {
	o.FailedAt = v
}

// GetFailureReason returns the FailureReason field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetFailureReason() SecurityMonitoringScheduledRuleFailureReason {
	if o == nil {
		var ret SecurityMonitoringScheduledRuleFailureReason
		return ret
	}
	return o.FailureReason
}

// GetFailureReasonOk returns a tuple with the FailureReason field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetFailureReasonOk() (*SecurityMonitoringScheduledRuleFailureReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailureReason, true
}

// SetFailureReason sets field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) SetFailureReason(v SecurityMonitoringScheduledRuleFailureReason) {
	o.FailureReason = v
}

// GetHint returns the Hint field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetHint() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Hint
}

// GetHintOk returns a tuple with the Hint field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleLastFailure) GetHintOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Hint, true
}

// SetHint sets field value.
func (o *SecurityMonitoringScheduledRuleLastFailure) SetHint(v string) {
	o.Hint = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringScheduledRuleLastFailure) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["failedAt"] = o.FailedAt
	toSerialize["failureReason"] = o.FailureReason
	toSerialize["hint"] = o.Hint

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringScheduledRuleLastFailure) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FailedAt      *int64                                        `json:"failedAt"`
		FailureReason *SecurityMonitoringScheduledRuleFailureReason `json:"failureReason"`
		Hint          *string                                       `json:"hint"`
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
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"failedAt", "failureReason", "hint"})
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

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
