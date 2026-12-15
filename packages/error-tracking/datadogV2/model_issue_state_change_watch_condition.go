// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeWatchCondition A leaf condition of the watch that was met. Met conditions inside `ANY` and `ALL` are listed flat,
// and a composite that was not met contributes none of its conditions.
type IssueStateChangeWatchCondition struct {
	// Timestamp when the `ELAPSED_TIME` condition was met.
	Deadline *time.Time `json:"deadline,omitempty"`
	// Time that must elapse for the condition to be met, as a Go duration string.
	Duration *string `json:"duration,omitempty"`
	// Kind of the watch condition that was met.
	Kind IssueStateChangeWatchConditionKind `json:"kind"`
	// Count observed when the condition was met, in the same unit as `threshold`.
	ObservedCount *int64 `json:"observed_count,omitempty"`
	// Attributes whose distinct values `CARDINALITY` counts.
	Projection []string `json:"projection,omitempty"`
	// Number of occurrences, or of distinct values for `CARDINALITY`, that triggers the condition.
	Threshold *int64 `json:"threshold,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeWatchCondition instantiates a new IssueStateChangeWatchCondition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeWatchCondition(kind IssueStateChangeWatchConditionKind) *IssueStateChangeWatchCondition {
	this := IssueStateChangeWatchCondition{}
	this.Kind = kind
	return &this
}

// NewIssueStateChangeWatchConditionWithDefaults instantiates a new IssueStateChangeWatchCondition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeWatchConditionWithDefaults() *IssueStateChangeWatchCondition {
	this := IssueStateChangeWatchCondition{}
	return &this
}

// GetDeadline returns the Deadline field value if set, zero value otherwise.
func (o *IssueStateChangeWatchCondition) GetDeadline() time.Time {
	if o == nil || o.Deadline == nil {
		var ret time.Time
		return ret
	}
	return *o.Deadline
}

// GetDeadlineOk returns a tuple with the Deadline field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetDeadlineOk() (*time.Time, bool) {
	if o == nil || o.Deadline == nil {
		return nil, false
	}
	return o.Deadline, true
}

// HasDeadline returns a boolean if a field has been set.
func (o *IssueStateChangeWatchCondition) HasDeadline() bool {
	return o != nil && o.Deadline != nil
}

// SetDeadline gets a reference to the given time.Time and assigns it to the Deadline field.
func (o *IssueStateChangeWatchCondition) SetDeadline(v time.Time) {
	o.Deadline = &v
}

// GetDuration returns the Duration field value if set, zero value otherwise.
func (o *IssueStateChangeWatchCondition) GetDuration() string {
	if o == nil || o.Duration == nil {
		var ret string
		return ret
	}
	return *o.Duration
}

// GetDurationOk returns a tuple with the Duration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetDurationOk() (*string, bool) {
	if o == nil || o.Duration == nil {
		return nil, false
	}
	return o.Duration, true
}

// HasDuration returns a boolean if a field has been set.
func (o *IssueStateChangeWatchCondition) HasDuration() bool {
	return o != nil && o.Duration != nil
}

// SetDuration gets a reference to the given string and assigns it to the Duration field.
func (o *IssueStateChangeWatchCondition) SetDuration(v string) {
	o.Duration = &v
}

// GetKind returns the Kind field value.
func (o *IssueStateChangeWatchCondition) GetKind() IssueStateChangeWatchConditionKind {
	if o == nil {
		var ret IssueStateChangeWatchConditionKind
		return ret
	}
	return o.Kind
}

// GetKindOk returns a tuple with the Kind field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetKindOk() (*IssueStateChangeWatchConditionKind, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Kind, true
}

// SetKind sets field value.
func (o *IssueStateChangeWatchCondition) SetKind(v IssueStateChangeWatchConditionKind) {
	o.Kind = v
}

// GetObservedCount returns the ObservedCount field value if set, zero value otherwise.
func (o *IssueStateChangeWatchCondition) GetObservedCount() int64 {
	if o == nil || o.ObservedCount == nil {
		var ret int64
		return ret
	}
	return *o.ObservedCount
}

// GetObservedCountOk returns a tuple with the ObservedCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetObservedCountOk() (*int64, bool) {
	if o == nil || o.ObservedCount == nil {
		return nil, false
	}
	return o.ObservedCount, true
}

// HasObservedCount returns a boolean if a field has been set.
func (o *IssueStateChangeWatchCondition) HasObservedCount() bool {
	return o != nil && o.ObservedCount != nil
}

// SetObservedCount gets a reference to the given int64 and assigns it to the ObservedCount field.
func (o *IssueStateChangeWatchCondition) SetObservedCount(v int64) {
	o.ObservedCount = &v
}

// GetProjection returns the Projection field value if set, zero value otherwise.
func (o *IssueStateChangeWatchCondition) GetProjection() []string {
	if o == nil || o.Projection == nil {
		var ret []string
		return ret
	}
	return o.Projection
}

// GetProjectionOk returns a tuple with the Projection field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetProjectionOk() (*[]string, bool) {
	if o == nil || o.Projection == nil {
		return nil, false
	}
	return &o.Projection, true
}

// HasProjection returns a boolean if a field has been set.
func (o *IssueStateChangeWatchCondition) HasProjection() bool {
	return o != nil && o.Projection != nil
}

// SetProjection gets a reference to the given []string and assigns it to the Projection field.
func (o *IssueStateChangeWatchCondition) SetProjection(v []string) {
	o.Projection = v
}

// GetThreshold returns the Threshold field value if set, zero value otherwise.
func (o *IssueStateChangeWatchCondition) GetThreshold() int64 {
	if o == nil || o.Threshold == nil {
		var ret int64
		return ret
	}
	return *o.Threshold
}

// GetThresholdOk returns a tuple with the Threshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeWatchCondition) GetThresholdOk() (*int64, bool) {
	if o == nil || o.Threshold == nil {
		return nil, false
	}
	return o.Threshold, true
}

// HasThreshold returns a boolean if a field has been set.
func (o *IssueStateChangeWatchCondition) HasThreshold() bool {
	return o != nil && o.Threshold != nil
}

// SetThreshold gets a reference to the given int64 and assigns it to the Threshold field.
func (o *IssueStateChangeWatchCondition) SetThreshold(v int64) {
	o.Threshold = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeWatchCondition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Deadline != nil {
		if o.Deadline.Nanosecond() == 0 {
			toSerialize["deadline"] = o.Deadline.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["deadline"] = o.Deadline.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Duration != nil {
		toSerialize["duration"] = o.Duration
	}
	toSerialize["kind"] = o.Kind
	if o.ObservedCount != nil {
		toSerialize["observed_count"] = o.ObservedCount
	}
	if o.Projection != nil {
		toSerialize["projection"] = o.Projection
	}
	if o.Threshold != nil {
		toSerialize["threshold"] = o.Threshold
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeWatchCondition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Deadline      *time.Time                          `json:"deadline,omitempty"`
		Duration      *string                             `json:"duration,omitempty"`
		Kind          *IssueStateChangeWatchConditionKind `json:"kind"`
		ObservedCount *int64                              `json:"observed_count,omitempty"`
		Projection    []string                            `json:"projection,omitempty"`
		Threshold     *int64                              `json:"threshold,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Kind == nil {
		return fmt.Errorf("required field kind missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"deadline", "duration", "kind", "observed_count", "projection", "threshold"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Deadline = all.Deadline
	o.Duration = all.Duration
	if !all.Kind.IsValid() {
		hasInvalidField = true
	} else {
		o.Kind = *all.Kind
	}
	o.ObservedCount = all.ObservedCount
	o.Projection = all.Projection
	o.Threshold = all.Threshold

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
