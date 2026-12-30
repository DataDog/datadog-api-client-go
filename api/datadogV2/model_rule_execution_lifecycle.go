// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleExecutionLifecycle The latest run of one step of a rule execution. `evaluation` computes the outcomes of the rule; `indexing` makes them visible in scores and campaigns.
type RuleExecutionLifecycle struct {
	// End time of the latest run. Omitted while it runs.
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	// Start time of the latest successful run.
	LastSuccessfulStartedAt *time.Time `json:"last_successful_started_at,omitempty"`
	// True when the latest run has been `running` for too long and has probably stopped.
	Stale bool `json:"stale"`
	// Start time of the latest run.
	StartedAt *time.Time `json:"started_at,omitempty"`
	// Status of the latest run, such as `running`, `success`, or `error`.
	Status string `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleExecutionLifecycle instantiates a new RuleExecutionLifecycle object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleExecutionLifecycle(stale bool, status string) *RuleExecutionLifecycle {
	this := RuleExecutionLifecycle{}
	this.Stale = stale
	this.Status = status
	return &this
}

// NewRuleExecutionLifecycleWithDefaults instantiates a new RuleExecutionLifecycle object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleExecutionLifecycleWithDefaults() *RuleExecutionLifecycle {
	this := RuleExecutionLifecycle{}
	return &this
}

// GetCompletedAt returns the CompletedAt field value if set, zero value otherwise.
func (o *RuleExecutionLifecycle) GetCompletedAt() time.Time {
	if o == nil || o.CompletedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CompletedAt
}

// GetCompletedAtOk returns a tuple with the CompletedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleExecutionLifecycle) GetCompletedAtOk() (*time.Time, bool) {
	if o == nil || o.CompletedAt == nil {
		return nil, false
	}
	return o.CompletedAt, true
}

// HasCompletedAt returns a boolean if a field has been set.
func (o *RuleExecutionLifecycle) HasCompletedAt() bool {
	return o != nil && o.CompletedAt != nil
}

// SetCompletedAt gets a reference to the given time.Time and assigns it to the CompletedAt field.
func (o *RuleExecutionLifecycle) SetCompletedAt(v time.Time) {
	o.CompletedAt = &v
}

// GetLastSuccessfulStartedAt returns the LastSuccessfulStartedAt field value if set, zero value otherwise.
func (o *RuleExecutionLifecycle) GetLastSuccessfulStartedAt() time.Time {
	if o == nil || o.LastSuccessfulStartedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.LastSuccessfulStartedAt
}

// GetLastSuccessfulStartedAtOk returns a tuple with the LastSuccessfulStartedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleExecutionLifecycle) GetLastSuccessfulStartedAtOk() (*time.Time, bool) {
	if o == nil || o.LastSuccessfulStartedAt == nil {
		return nil, false
	}
	return o.LastSuccessfulStartedAt, true
}

// HasLastSuccessfulStartedAt returns a boolean if a field has been set.
func (o *RuleExecutionLifecycle) HasLastSuccessfulStartedAt() bool {
	return o != nil && o.LastSuccessfulStartedAt != nil
}

// SetLastSuccessfulStartedAt gets a reference to the given time.Time and assigns it to the LastSuccessfulStartedAt field.
func (o *RuleExecutionLifecycle) SetLastSuccessfulStartedAt(v time.Time) {
	o.LastSuccessfulStartedAt = &v
}

// GetStale returns the Stale field value.
func (o *RuleExecutionLifecycle) GetStale() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Stale
}

// GetStaleOk returns a tuple with the Stale field value
// and a boolean to check if the value has been set.
func (o *RuleExecutionLifecycle) GetStaleOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stale, true
}

// SetStale sets field value.
func (o *RuleExecutionLifecycle) SetStale(v bool) {
	o.Stale = v
}

// GetStartedAt returns the StartedAt field value if set, zero value otherwise.
func (o *RuleExecutionLifecycle) GetStartedAt() time.Time {
	if o == nil || o.StartedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.StartedAt
}

// GetStartedAtOk returns a tuple with the StartedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleExecutionLifecycle) GetStartedAtOk() (*time.Time, bool) {
	if o == nil || o.StartedAt == nil {
		return nil, false
	}
	return o.StartedAt, true
}

// HasStartedAt returns a boolean if a field has been set.
func (o *RuleExecutionLifecycle) HasStartedAt() bool {
	return o != nil && o.StartedAt != nil
}

// SetStartedAt gets a reference to the given time.Time and assigns it to the StartedAt field.
func (o *RuleExecutionLifecycle) SetStartedAt(v time.Time) {
	o.StartedAt = &v
}

// GetStatus returns the Status field value.
func (o *RuleExecutionLifecycle) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *RuleExecutionLifecycle) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *RuleExecutionLifecycle) SetStatus(v string) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleExecutionLifecycle) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CompletedAt != nil {
		if o.CompletedAt.Nanosecond() == 0 {
			toSerialize["completed_at"] = o.CompletedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["completed_at"] = o.CompletedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.LastSuccessfulStartedAt != nil {
		if o.LastSuccessfulStartedAt.Nanosecond() == 0 {
			toSerialize["last_successful_started_at"] = o.LastSuccessfulStartedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["last_successful_started_at"] = o.LastSuccessfulStartedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["stale"] = o.Stale
	if o.StartedAt != nil {
		if o.StartedAt.Nanosecond() == 0 {
			toSerialize["started_at"] = o.StartedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["started_at"] = o.StartedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleExecutionLifecycle) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CompletedAt             *time.Time `json:"completed_at,omitempty"`
		LastSuccessfulStartedAt *time.Time `json:"last_successful_started_at,omitempty"`
		Stale                   *bool      `json:"stale"`
		StartedAt               *time.Time `json:"started_at,omitempty"`
		Status                  *string    `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Stale == nil {
		return fmt.Errorf("required field stale missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"completed_at", "last_successful_started_at", "stale", "started_at", "status"})
	} else {
		return err
	}
	o.CompletedAt = all.CompletedAt
	o.LastSuccessfulStartedAt = all.LastSuccessfulStartedAt
	o.Stale = *all.Stale
	o.StartedAt = all.StartedAt
	o.Status = *all.Status

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
