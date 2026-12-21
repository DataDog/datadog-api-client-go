// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringScheduledRuleExecutionCount Recorded execution outcomes on the current compatible version for today and the previous 13 UTC dates.
type SecurityMonitoringScheduledRuleExecutionCount struct {
	// The number of executions recorded as failed.
	Failures int64 `json:"failures"`
	// The total number of recorded execution outcomes.
	Total int64 `json:"total"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringScheduledRuleExecutionCount instantiates a new SecurityMonitoringScheduledRuleExecutionCount object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringScheduledRuleExecutionCount(failures int64, total int64) *SecurityMonitoringScheduledRuleExecutionCount {
	this := SecurityMonitoringScheduledRuleExecutionCount{}
	this.Failures = failures
	this.Total = total
	return &this
}

// NewSecurityMonitoringScheduledRuleExecutionCountWithDefaults instantiates a new SecurityMonitoringScheduledRuleExecutionCount object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringScheduledRuleExecutionCountWithDefaults() *SecurityMonitoringScheduledRuleExecutionCount {
	this := SecurityMonitoringScheduledRuleExecutionCount{}
	return &this
}

// GetFailures returns the Failures field value.
func (o *SecurityMonitoringScheduledRuleExecutionCount) GetFailures() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Failures
}

// GetFailuresOk returns a tuple with the Failures field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleExecutionCount) GetFailuresOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Failures, true
}

// SetFailures sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionCount) SetFailures(v int64) {
	o.Failures = v
}

// GetTotal returns the Total field value.
func (o *SecurityMonitoringScheduledRuleExecutionCount) GetTotal() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Total
}

// GetTotalOk returns a tuple with the Total field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringScheduledRuleExecutionCount) GetTotalOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Total, true
}

// SetTotal sets field value.
func (o *SecurityMonitoringScheduledRuleExecutionCount) SetTotal(v int64) {
	o.Total = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringScheduledRuleExecutionCount) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["failures"] = o.Failures
	toSerialize["total"] = o.Total

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringScheduledRuleExecutionCount) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Failures *int64 `json:"failures"`
		Total    *int64 `json:"total"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Failures == nil {
		return fmt.Errorf("required field failures missing")
	}
	if all.Total == nil {
		return fmt.Errorf("required field total missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"failures", "total"})
	} else {
		return err
	}
	o.Failures = *all.Failures
	o.Total = *all.Total

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
