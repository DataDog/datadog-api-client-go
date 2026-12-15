// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeByAutoResolveNaiveAttributes A resolution made by Error Tracking
// because the issue stopped occurring, without checking which versions are running.
type IssueStateChangeByAutoResolveNaiveAttributes struct {
	// Timestamp of the state change.
	CreatedAt time.Time `json:"created_at"`
	// Timestamp of the last error of the issue before it was resolved.
	IssueLastSeen *time.Time `json:"issue_last_seen,omitempty"`
	// Version of the last error of the issue before it was resolved.
	IssueLastSeenVersion *string `json:"issue_last_seen_version,omitempty"`
	// State of the issue
	Next IssueState `json:"next"`
	// State of the issue
	Previous IssueState `json:"previous"`
	// Why the issue state changed.
	Reason IssueStateChangeByAutoResolveNaiveReason `json:"reason"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeByAutoResolveNaiveAttributes instantiates a new IssueStateChangeByAutoResolveNaiveAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeByAutoResolveNaiveAttributes(createdAt time.Time, next IssueState, previous IssueState, reason IssueStateChangeByAutoResolveNaiveReason) *IssueStateChangeByAutoResolveNaiveAttributes {
	this := IssueStateChangeByAutoResolveNaiveAttributes{}
	this.CreatedAt = createdAt
	this.Next = next
	this.Previous = previous
	this.Reason = reason
	return &this
}

// NewIssueStateChangeByAutoResolveNaiveAttributesWithDefaults instantiates a new IssueStateChangeByAutoResolveNaiveAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeByAutoResolveNaiveAttributesWithDefaults() *IssueStateChangeByAutoResolveNaiveAttributes {
	this := IssueStateChangeByAutoResolveNaiveAttributes{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetIssueLastSeen returns the IssueLastSeen field value if set, zero value otherwise.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetIssueLastSeen() time.Time {
	if o == nil || o.IssueLastSeen == nil {
		var ret time.Time
		return ret
	}
	return *o.IssueLastSeen
}

// GetIssueLastSeenOk returns a tuple with the IssueLastSeen field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetIssueLastSeenOk() (*time.Time, bool) {
	if o == nil || o.IssueLastSeen == nil {
		return nil, false
	}
	return o.IssueLastSeen, true
}

// HasIssueLastSeen returns a boolean if a field has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) HasIssueLastSeen() bool {
	return o != nil && o.IssueLastSeen != nil
}

// SetIssueLastSeen gets a reference to the given time.Time and assigns it to the IssueLastSeen field.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetIssueLastSeen(v time.Time) {
	o.IssueLastSeen = &v
}

// GetIssueLastSeenVersion returns the IssueLastSeenVersion field value if set, zero value otherwise.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetIssueLastSeenVersion() string {
	if o == nil || o.IssueLastSeenVersion == nil {
		var ret string
		return ret
	}
	return *o.IssueLastSeenVersion
}

// GetIssueLastSeenVersionOk returns a tuple with the IssueLastSeenVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetIssueLastSeenVersionOk() (*string, bool) {
	if o == nil || o.IssueLastSeenVersion == nil {
		return nil, false
	}
	return o.IssueLastSeenVersion, true
}

// HasIssueLastSeenVersion returns a boolean if a field has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) HasIssueLastSeenVersion() bool {
	return o != nil && o.IssueLastSeenVersion != nil
}

// SetIssueLastSeenVersion gets a reference to the given string and assigns it to the IssueLastSeenVersion field.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetIssueLastSeenVersion(v string) {
	o.IssueLastSeenVersion = &v
}

// GetNext returns the Next field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetNext() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Next
}

// GetNextOk returns a tuple with the Next field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetNextOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Next, true
}

// SetNext sets field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetNext(v IssueState) {
	o.Next = v
}

// GetPrevious returns the Previous field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetPrevious() IssueState {
	if o == nil {
		var ret IssueState
		return ret
	}
	return o.Previous
}

// GetPreviousOk returns a tuple with the Previous field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetPreviousOk() (*IssueState, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Previous, true
}

// SetPrevious sets field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetPrevious(v IssueState) {
	o.Previous = v
}

// GetReason returns the Reason field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetReason() IssueStateChangeByAutoResolveNaiveReason {
	if o == nil {
		var ret IssueStateChangeByAutoResolveNaiveReason
		return ret
	}
	return o.Reason
}

// GetReasonOk returns a tuple with the Reason field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) GetReasonOk() (*IssueStateChangeByAutoResolveNaiveReason, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Reason, true
}

// SetReason sets field value.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) SetReason(v IssueStateChangeByAutoResolveNaiveReason) {
	o.Reason = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeByAutoResolveNaiveAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.IssueLastSeen != nil {
		if o.IssueLastSeen.Nanosecond() == 0 {
			toSerialize["issue_last_seen"] = o.IssueLastSeen.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["issue_last_seen"] = o.IssueLastSeen.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.IssueLastSeenVersion != nil {
		toSerialize["issue_last_seen_version"] = o.IssueLastSeenVersion
	}
	toSerialize["next"] = o.Next
	toSerialize["previous"] = o.Previous
	toSerialize["reason"] = o.Reason

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeByAutoResolveNaiveAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt            *time.Time                                `json:"created_at"`
		IssueLastSeen        *time.Time                                `json:"issue_last_seen,omitempty"`
		IssueLastSeenVersion *string                                   `json:"issue_last_seen_version,omitempty"`
		Next                 *IssueState                               `json:"next"`
		Previous             *IssueState                               `json:"previous"`
		Reason               *IssueStateChangeByAutoResolveNaiveReason `json:"reason"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "issue_last_seen", "issue_last_seen_version", "next", "previous", "reason"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CreatedAt = *all.CreatedAt
	o.IssueLastSeen = all.IssueLastSeen
	o.IssueLastSeenVersion = all.IssueLastSeenVersion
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

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
