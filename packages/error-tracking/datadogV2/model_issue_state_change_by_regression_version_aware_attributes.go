// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByRegressionVersionAwareAttributes A reopening made by Error Tracking
// because the resolved issue occurred again, taking versions into account.
type IssueStateChangeByRegressionVersionAwareAttributes struct {
	// Timestamp of the state change.
	CreatedAt time.Time `json:"created_at"`
	// State of the issue
	Next IssueState `json:"next"`
	// State of the issue
	Previous IssueState `json:"previous"`
	// Why the issue state changed.
	Reason IssueStateChangeByRegressionVersionAwareReason `json:"reason"`
	// The regression that reopened the issue.
	Regression *IssueStateChangeRegression `json:"regression,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeByRegressionVersionAwareAttributes instantiates a new IssueStateChangeByRegressionVersionAwareAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeByRegressionVersionAwareAttributes(createdAt time.Time, next IssueState, previous IssueState, reason IssueStateChangeByRegressionVersionAwareReason) *IssueStateChangeByRegressionVersionAwareAttributes {
	this := IssueStateChangeByRegressionVersionAwareAttributes{}
	this.CreatedAt = createdAt
	this.Next = next
	this.Previous = previous
	this.Reason = reason
	return &this
}

// NewIssueStateChangeByRegressionVersionAwareAttributesWithDefaults instantiates a new IssueStateChangeByRegressionVersionAwareAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeByRegressionVersionAwareAttributesWithDefaults() *IssueStateChangeByRegressionVersionAwareAttributes {
	this := IssueStateChangeByRegressionVersionAwareAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetNext returns the Next field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetNext() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Next
}

// GetNextOk returns a tuple with the Next field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetNextOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Next, true
}

// SetNext sets field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) SetNext(v IssueState) {
	o.Next = v
}

// GetPrevious returns the Previous field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetPrevious() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Previous
}

// GetPreviousOk returns a tuple with the Previous field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetPreviousOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Previous, true
}

// SetPrevious sets field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) SetPrevious(v IssueState) {
	o.Previous = v
}

// GetReason returns the Reason field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetReason() IssueStateChangeByRegressionVersionAwareReason {
	if o == nil {
		var ret IssueStateChangeByRegressionVersionAwareReason
		return ret
	}
	return o.Reason
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetReasonOk() (*IssueStateChangeByRegressionVersionAwareReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Reason, true
}

// SetReason sets field value.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) SetReason(v IssueStateChangeByRegressionVersionAwareReason) {
	o.Reason = v
}

// GetRegression returns the Regression field value if set, zero value otherwise.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetRegression() IssueStateChangeRegression {
	if o == nil || o.Regression == nil {
		var ret IssueStateChangeRegression
		return ret
	}
	return *o.Regression
}

// GetRegressionOk returns a tuple with the Regression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) GetRegressionOk() (*IssueStateChangeRegression, bool) {
	if o == nil || o.Regression == nil {
		return nil, false
	}
	return o.Regression, true
}

// HasRegression returns a boolean if a field has been set.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) HasRegression() bool {
	return o != nil && o.Regression != nil
}

// SetRegression gets a reference to the given IssueStateChangeRegression and assigns it to the Regression field.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) SetRegression(v IssueStateChangeRegression) {
	o.Regression = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeByRegressionVersionAwareAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["next"] = o.Next
	toSerialize["previous"] = o.Previous
	toSerialize["reason"] = o.Reason
	if o.Regression != nil {
		toSerialize["regression"] = o.Regression
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeByRegressionVersionAwareAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt  *time.Time                                      `json:"created_at"`
		Next       *IssueState                                     `json:"next"`
		Previous   *IssueState                                     `json:"previous"`
		Reason     *IssueStateChangeByRegressionVersionAwareReason `json:"reason"`
		Regression *IssueStateChangeRegression                     `json:"regression,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.Next == nil {
		return fmt.Errorf("required field next missing")
	}
	if all.Previous == nil {
		return fmt.Errorf("required field previous missing")
	}
	if all.Reason == nil {
		return fmt.Errorf("required field reason missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "next", "previous", "reason", "regression"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = *all.CreatedAt
	if !all.Next.IsValid() {
		hasInvalidField = true
	} else {
		o.Next = *all.Next
	}
	if !all.Previous.IsValid() {
		hasInvalidField = true
	} else {
		o.Previous = *all.Previous
	}
	if !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = *all.Reason
	}
	if all.Regression != nil && all.Regression.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Regression = all.Regression

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
