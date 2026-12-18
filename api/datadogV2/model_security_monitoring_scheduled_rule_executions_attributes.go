// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleExecutionsAttributes Execution details for the scheduled rule.
type SecurityMonitoringScheduledRuleExecutionsAttributes struct {
	// The current compatible version of the rule, as returned in `compatibleVersion` by `GET /api/v2/security_monitoring/rules/{rule_id}`. Updates that only change the name, message, tags, or notifications do not change this value.
	CurrentRuleCompatibleVersion int64 `json:"currentRuleCompatibleVersion"`
	// Recorded execution outcomes on the current compatible version for today and the previous 13 UTC dates.
	ExecutionCount SecurityMonitoringScheduledRuleExecutionCount `json:"executionCount"`
	// Up to 100 failures across compatible versions, newest first. Empty if no failure history is available.
	FailedExecutions []SecurityMonitoringScheduledRuleFailedExecution `json:"failedExecutions"`
	// The time of the most recent completed execution on the current compatible version, in milliseconds since the Unix epoch. Null if none is recorded.
	LastExecutionAt datadog.NullableInt64 `json:"lastExecutionAt"`
	// The most recent completed execution's status on the current compatible version. Null if no execution is recorded for that version.
	LastStatus NullableSecurityMonitoringScheduledRuleLastStatus `json:"lastStatus"`
	// The time of the most recent execution recorded as successful on the current compatible version, in milliseconds since the Unix epoch. Null if none is recorded.
	LastSucceededAt datadog.NullableInt64 `json:"lastSucceededAt"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringScheduledRuleExecutionsAttributes instantiates a new SecurityMonitoringScheduledRuleExecutionsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringScheduledRuleExecutionsAttributes(currentRuleCompatibleVersion int64, executionCount SecurityMonitoringScheduledRuleExecutionCount, failedExecutions []SecurityMonitoringScheduledRuleFailedExecution, lastExecutionAt datadog.NullableInt64, lastStatus NullableSecurityMonitoringScheduledRuleLastStatus, lastSucceededAt datadog.NullableInt64) *SecurityMonitoringScheduledRuleExecutionsAttributes {
	this := SecurityMonitoringScheduledRuleExecutionsAttributes{}
	this.CurrentRuleCompatibleVersion = currentRuleCompatibleVersion
	this.ExecutionCount = executionCount
	this.FailedExecutions = failedExecutions
	this.LastExecutionAt = lastExecutionAt
	this.LastStatus = lastStatus
	this.LastSucceededAt = lastSucceededAt
	return &this
}

// NewSecurityMonitoringScheduledRuleExecutionsAttributesWithDefaults instantiates a new SecurityMonitoringScheduledRuleExecutionsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringScheduledRuleExecutionsAttributesWithDefaults() *SecurityMonitoringScheduledRuleExecutionsAttributes {
	this := SecurityMonitoringScheduledRuleExecutionsAttributes{}
	return &this
}

// GetCurrentRuleCompatibleVersion returns the CurrentRuleCompatibleVersion field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetCurrentRuleCompatibleVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CurrentRuleCompatibleVersion
}

// GetCurrentRuleCompatibleVersionOk returns a tuple with the CurrentRuleCompatibleVersion field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetCurrentRuleCompatibleVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CurrentRuleCompatibleVersion, true
}

// SetCurrentRuleCompatibleVersion sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetCurrentRuleCompatibleVersion(v int64) {
	o.CurrentRuleCompatibleVersion = v
}

// GetExecutionCount returns the ExecutionCount field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetExecutionCount() SecurityMonitoringScheduledRuleExecutionCount {
	if o == nil {
		var ret SecurityMonitoringScheduledRuleExecutionCount
		return ret
	}
	return o.ExecutionCount
}

// GetExecutionCountOk returns a tuple with the ExecutionCount field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetExecutionCountOk() (*SecurityMonitoringScheduledRuleExecutionCount, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExecutionCount, true
}

// SetExecutionCount sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetExecutionCount(v SecurityMonitoringScheduledRuleExecutionCount) {
	o.ExecutionCount = v
}

// GetFailedExecutions returns the FailedExecutions field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetFailedExecutions() []SecurityMonitoringScheduledRuleFailedExecution {
	if o == nil {
		var ret []SecurityMonitoringScheduledRuleFailedExecution
		return ret
	}
	return o.FailedExecutions
}

// GetFailedExecutionsOk returns a tuple with the FailedExecutions field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetFailedExecutionsOk() (*[]SecurityMonitoringScheduledRuleFailedExecution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FailedExecutions, true
}

// SetFailedExecutions sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetFailedExecutions(v []SecurityMonitoringScheduledRuleFailedExecution) {
	o.FailedExecutions = v
}

// GetLastExecutionAt returns the LastExecutionAt field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastExecutionAt() int64 {
	if o == nil || o.LastExecutionAt.Get() == nil {
		var ret int64
		return ret
	}
	return *o.LastExecutionAt.Get()
}

// GetLastExecutionAtOk returns a tuple with the LastExecutionAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastExecutionAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.LastExecutionAt.Get(), o.LastExecutionAt.IsSet()
}

// SetLastExecutionAt sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetLastExecutionAt(v int64) {
	o.LastExecutionAt.Set(&v)
}

// GetLastStatus returns the LastStatus field value.
// If the value is explicit nil, the zero value for SecurityMonitoringScheduledRuleLastStatus will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastStatus() SecurityMonitoringScheduledRuleLastStatus {
	if o == nil || o.LastStatus.Get() == nil {
		var ret SecurityMonitoringScheduledRuleLastStatus
		return ret
	}
	return *o.LastStatus.Get()
}

// GetLastStatusOk returns a tuple with the LastStatus field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastStatusOk() (*SecurityMonitoringScheduledRuleLastStatus, bool) {
	if o == nil {
		return nil, false
	}
	return o.LastStatus.Get(), o.LastStatus.IsSet()
}

// SetLastStatus sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetLastStatus(v SecurityMonitoringScheduledRuleLastStatus) {
	o.LastStatus.Set(&v)
}

// GetLastSucceededAt returns the LastSucceededAt field value.
// If the value is explicit nil, the zero value for int64 will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastSucceededAt() int64 {
	if o == nil || o.LastSucceededAt.Get() == nil {
		var ret int64
		return ret
	}
	return *o.LastSucceededAt.Get()
}

// GetLastSucceededAtOk returns a tuple with the LastSucceededAt field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) GetLastSucceededAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return o.LastSucceededAt.Get(), o.LastSucceededAt.IsSet()
}

// SetLastSucceededAt sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) SetLastSucceededAt(v int64) {
	o.LastSucceededAt.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringScheduledRuleExecutionsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["currentRuleCompatibleVersion"] = o.CurrentRuleCompatibleVersion
	toSerialize["executionCount"] = o.ExecutionCount
	toSerialize["failedExecutions"] = o.FailedExecutions
	toSerialize["lastExecutionAt"] = o.LastExecutionAt.Get()
	toSerialize["lastStatus"] = o.LastStatus.Get()
	toSerialize["lastSucceededAt"] = o.LastSucceededAt.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringScheduledRuleExecutionsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CurrentRuleCompatibleVersion *int64                                            `json:"currentRuleCompatibleVersion"`
		ExecutionCount               *SecurityMonitoringScheduledRuleExecutionCount    `json:"executionCount"`
		FailedExecutions             *[]SecurityMonitoringScheduledRuleFailedExecution `json:"failedExecutions"`
		LastExecutionAt              datadog.NullableInt64                             `json:"lastExecutionAt"`
		LastStatus                   NullableSecurityMonitoringScheduledRuleLastStatus `json:"lastStatus"`
		LastSucceededAt              datadog.NullableInt64                             `json:"lastSucceededAt"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CurrentRuleCompatibleVersion == nil {
		return fmt.Errorf("required field currentRuleCompatibleVersion missing")
	}
	if all.ExecutionCount == nil {
		return fmt.Errorf("required field executionCount missing")
	}
	if all.FailedExecutions == nil {
		return fmt.Errorf("required field failedExecutions missing")
	}
	if !all.LastExecutionAt.IsSet() {
		return fmt.Errorf("required field lastExecutionAt missing")
	}
	if !all.LastStatus.IsSet() {
		return fmt.Errorf("required field lastStatus missing")
	}
	if !all.LastSucceededAt.IsSet() {
		return fmt.Errorf("required field lastSucceededAt missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"currentRuleCompatibleVersion", "executionCount", "failedExecutions", "lastExecutionAt", "lastStatus", "lastSucceededAt"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CurrentRuleCompatibleVersion = *all.CurrentRuleCompatibleVersion
	if all.ExecutionCount.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ExecutionCount = *all.ExecutionCount
	o.FailedExecutions = *all.FailedExecutions
	o.LastExecutionAt = all.LastExecutionAt
	if all.LastStatus.Get() != nil && !all.LastStatus.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.LastStatus = all.LastStatus
	}
	o.LastSucceededAt = all.LastSucceededAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
