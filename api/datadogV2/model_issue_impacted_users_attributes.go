// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueImpactedUsersAttributes The users affected by the issue in the time window, from the errors' `usr.id` attribute. Errors without a
// user aren't counted.
type IssueImpactedUsersAttributes struct {
	// Exact number of distinct users affected by the issue in the time window.
	DistinctCount int64 `json:"distinct_count"`
	// Number of the issue's error events tied to a user. An error reported by several sources, such as an
	// APM span and a log, counts once per source.
	ErrorCount int64 `json:"error_count"`
	// One entry per requested segment found in the organization, in the requested order, including segments
	// without affected users. Empty without `filter[segment_ids]` or `filter[segment_names]`, or when
	// `segments_unavailable` is true.
	Segments []IssueImpactedSegment `json:"segments"`
	// Whether segment data couldn't be retrieved, for example because Product Analytics isn't enabled for the
	// organization. The users are still listed, with empty `segment_ids`.
	SegmentsUnavailable bool `json:"segments_unavailable"`
	// Whether the list omits affected users that it could include, because it reached its size limit. With
	// `filter[segment_only]`, only users of the requested segments count.
	Truncated bool `json:"truncated"`
	// The `page[size]` users with the most errors, then the `page[size]` users with the most errors of each
	// requested segment, most errors first. With `filter[segment_only]`, only the users of each requested
	// segment.
	Users []IssueImpactedUser `json:"users"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueImpactedUsersAttributes instantiates a new IssueImpactedUsersAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueImpactedUsersAttributes(distinctCount int64, errorCount int64, segments []IssueImpactedSegment, segmentsUnavailable bool, truncated bool, users []IssueImpactedUser) *IssueImpactedUsersAttributes {
	this := IssueImpactedUsersAttributes{}
	this.DistinctCount = distinctCount
	this.ErrorCount = errorCount
	this.Segments = segments
	this.SegmentsUnavailable = segmentsUnavailable
	this.Truncated = truncated
	this.Users = users
	return &this
}

// NewIssueImpactedUsersAttributesWithDefaults instantiates a new IssueImpactedUsersAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueImpactedUsersAttributesWithDefaults() *IssueImpactedUsersAttributes {
	this := IssueImpactedUsersAttributes{}
	return &this
}

// GetDistinctCount returns the DistinctCount field value.
func (o *IssueImpactedUsersAttributes) GetDistinctCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DistinctCount
}

// GetDistinctCountOk returns a tuple with the DistinctCount field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetDistinctCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DistinctCount, true
}

// SetDistinctCount sets field value.
func (o *IssueImpactedUsersAttributes) SetDistinctCount(v int64) {
	o.DistinctCount = v
}

// GetErrorCount returns the ErrorCount field value.
func (o *IssueImpactedUsersAttributes) GetErrorCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ErrorCount
}

// GetErrorCountOk returns a tuple with the ErrorCount field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetErrorCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ErrorCount, true
}

// SetErrorCount sets field value.
func (o *IssueImpactedUsersAttributes) SetErrorCount(v int64) {
	o.ErrorCount = v
}

// GetSegments returns the Segments field value.
func (o *IssueImpactedUsersAttributes) GetSegments() []IssueImpactedSegment {
	if o == nil {
		var ret []IssueImpactedSegment
		return ret
	}
	return o.Segments
}

// GetSegmentsOk returns a tuple with the Segments field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetSegmentsOk() (*[]IssueImpactedSegment, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Segments, true
}

// SetSegments sets field value.
func (o *IssueImpactedUsersAttributes) SetSegments(v []IssueImpactedSegment) {
	o.Segments = v
}

// GetSegmentsUnavailable returns the SegmentsUnavailable field value.
func (o *IssueImpactedUsersAttributes) GetSegmentsUnavailable() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.SegmentsUnavailable
}

// GetSegmentsUnavailableOk returns a tuple with the SegmentsUnavailable field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetSegmentsUnavailableOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SegmentsUnavailable, true
}

// SetSegmentsUnavailable sets field value.
func (o *IssueImpactedUsersAttributes) SetSegmentsUnavailable(v bool) {
	o.SegmentsUnavailable = v
}

// GetTruncated returns the Truncated field value.
func (o *IssueImpactedUsersAttributes) GetTruncated() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Truncated
}

// GetTruncatedOk returns a tuple with the Truncated field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetTruncatedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Truncated, true
}

// SetTruncated sets field value.
func (o *IssueImpactedUsersAttributes) SetTruncated(v bool) {
	o.Truncated = v
}

// GetUsers returns the Users field value.
func (o *IssueImpactedUsersAttributes) GetUsers() []IssueImpactedUser {
	if o == nil {
		var ret []IssueImpactedUser
		return ret
	}
	return o.Users
}

// GetUsersOk returns a tuple with the Users field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedUsersAttributes) GetUsersOk() (*[]IssueImpactedUser, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Users, true
}

// SetUsers sets field value.
func (o *IssueImpactedUsersAttributes) SetUsers(v []IssueImpactedUser) {
	o.Users = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueImpactedUsersAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["distinct_count"] = o.DistinctCount
	toSerialize["error_count"] = o.ErrorCount
	toSerialize["segments"] = o.Segments
	toSerialize["segments_unavailable"] = o.SegmentsUnavailable
	toSerialize["truncated"] = o.Truncated
	toSerialize["users"] = o.Users

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueImpactedUsersAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DistinctCount       *int64                  `json:"distinct_count"`
		ErrorCount          *int64                  `json:"error_count"`
		Segments            *[]IssueImpactedSegment `json:"segments"`
		SegmentsUnavailable *bool                   `json:"segments_unavailable"`
		Truncated           *bool                   `json:"truncated"`
		Users               *[]IssueImpactedUser    `json:"users"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DistinctCount == nil {
		return fmt.Errorf("required field distinct_count missing")
	}
	if all.ErrorCount == nil {
		return fmt.Errorf("required field error_count missing")
	}
	if all.Segments == nil {
		return fmt.Errorf("required field segments missing")
	}
	if all.SegmentsUnavailable == nil {
		return fmt.Errorf("required field segments_unavailable missing")
	}
	if all.Truncated == nil {
		return fmt.Errorf("required field truncated missing")
	}
	if all.Users == nil {
		return fmt.Errorf("required field users missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"distinct_count", "error_count", "segments", "segments_unavailable", "truncated", "users"})
	} else {
		return err
	}
	o.DistinctCount = *all.DistinctCount
	o.ErrorCount = *all.ErrorCount
	o.Segments = *all.Segments
	o.SegmentsUnavailable = *all.SegmentsUnavailable
	o.Truncated = *all.Truncated
	o.Users = *all.Users

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
