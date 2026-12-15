// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByPullRequestLinkAttributes A state change caused by a pull request linked to the issue, such as the merge of a fix.
type IssueStateChangeByPullRequestLinkAttributes struct {
	// Timestamp of the state change.
	CreatedAt time.Time `json:"created_at"`
	// State of the issue
	Next IssueState `json:"next"`
	// State of the issue
	Previous IssueState `json:"previous"`
	// The pull request event that changed the state.
	PullRequest *IssueStateChangePullRequest `json:"pull_request,omitempty"`
	// Why the issue state changed.
	Reason IssueStateChangeByPullRequestLinkReason `json:"reason"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeByPullRequestLinkAttributes instantiates a new IssueStateChangeByPullRequestLinkAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeByPullRequestLinkAttributes(createdAt time.Time, next IssueState, previous IssueState, reason IssueStateChangeByPullRequestLinkReason) *IssueStateChangeByPullRequestLinkAttributes {
	this := IssueStateChangeByPullRequestLinkAttributes{}
	this.CreatedAt = createdAt
	this.Next = next
	this.Previous = previous
	this.Reason = reason
	return &this
}

// NewIssueStateChangeByPullRequestLinkAttributesWithDefaults instantiates a new IssueStateChangeByPullRequestLinkAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeByPullRequestLinkAttributesWithDefaults() *IssueStateChangeByPullRequestLinkAttributes {
	this := IssueStateChangeByPullRequestLinkAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetNext returns the Next field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetNext() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Next
}

// GetNextOk returns a tuple with the Next field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetNextOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Next, true
}

// SetNext sets field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) SetNext(v IssueState) {
	o.Next = v
}

// GetPrevious returns the Previous field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetPrevious() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Previous
}

// GetPreviousOk returns a tuple with the Previous field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetPreviousOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Previous, true
}

// SetPrevious sets field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) SetPrevious(v IssueState) {
	o.Previous = v
}

// GetPullRequest returns the PullRequest field value if set, zero value otherwise.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetPullRequest() IssueStateChangePullRequest {
	if o == nil || o.PullRequest == nil {
		var ret IssueStateChangePullRequest
		return ret
	}
	return *o.PullRequest
}

// GetPullRequestOk returns a tuple with the PullRequest field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetPullRequestOk() (*IssueStateChangePullRequest, bool) {
	if o == nil || o.PullRequest == nil {
		return nil, false
	}
	return o.PullRequest, true
}

// HasPullRequest returns a boolean if a field has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) HasPullRequest() bool {
	return o != nil && o.PullRequest != nil
}

// SetPullRequest gets a reference to the given IssueStateChangePullRequest and assigns it to the PullRequest field.
func (o *IssueStateChangeByPullRequestLinkAttributes) SetPullRequest(v IssueStateChangePullRequest) {
	o.PullRequest = &v
}

// GetReason returns the Reason field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetReason() IssueStateChangeByPullRequestLinkReason {
	if o == nil {
		var ret IssueStateChangeByPullRequestLinkReason
		return ret
	}
	return o.Reason
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByPullRequestLinkAttributes) GetReasonOk() (*IssueStateChangeByPullRequestLinkReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Reason, true
}

// SetReason sets field value.
func (o *IssueStateChangeByPullRequestLinkAttributes) SetReason(v IssueStateChangeByPullRequestLinkReason) {
	o.Reason = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeByPullRequestLinkAttributes) MarshalJSON() ([]byte, error) {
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
	if o.PullRequest != nil {
		toSerialize["pull_request"] = o.PullRequest
	}
	toSerialize["reason"] = o.Reason

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeByPullRequestLinkAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt   *time.Time                               `json:"created_at"`
		Next        *IssueState                              `json:"next"`
		Previous    *IssueState                              `json:"previous"`
		PullRequest *IssueStateChangePullRequest             `json:"pull_request,omitempty"`
		Reason      *IssueStateChangeByPullRequestLinkReason `json:"reason"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "next", "previous", "pull_request", "reason"})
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
	if all.PullRequest != nil && all.PullRequest.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.PullRequest = all.PullRequest
	if !all.Reason.IsValid() {
		hasInvalidField = true
	} else {
		o.Reason = *all.Reason
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
