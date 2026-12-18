// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueImpactedSegment The affected accounts or users that belong to a Product Analytics segment.
type IssueImpactedSegment struct {
	// Exact number of distinct affected accounts or users of the segment.
	DistinctCount int64 `json:"distinct_count"`
	// Number of the issue's error events for the accounts or users of the segment.
	ErrorCount int64 `json:"error_count"`
	// Segment ID.
	Id string `json:"id"`
	// Segment name.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueImpactedSegment instantiates a new IssueImpactedSegment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueImpactedSegment(distinctCount int64, errorCount int64, id string, name string) *IssueImpactedSegment {
	this := IssueImpactedSegment{}
	this.DistinctCount = distinctCount
	this.ErrorCount = errorCount
	this.Id = id
	this.Name = name
	return &this
}

// NewIssueImpactedSegmentWithDefaults instantiates a new IssueImpactedSegment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueImpactedSegmentWithDefaults() *IssueImpactedSegment {
	this := IssueImpactedSegment{}
	return &this
}

// GetDistinctCount returns the DistinctCount field value.
func (o *IssueImpactedSegment) GetDistinctCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DistinctCount
}

// GetDistinctCountOk returns a tuple with the DistinctCount field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedSegment) GetDistinctCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DistinctCount, true
}

// SetDistinctCount sets field value.
func (o *IssueImpactedSegment) SetDistinctCount(v int64) {
	o.DistinctCount = v
}

// GetErrorCount returns the ErrorCount field value.
func (o *IssueImpactedSegment) GetErrorCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ErrorCount
}

// GetErrorCountOk returns a tuple with the ErrorCount field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedSegment) GetErrorCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ErrorCount, true
}

// SetErrorCount sets field value.
func (o *IssueImpactedSegment) SetErrorCount(v int64) {
	o.ErrorCount = v
}

// GetId returns the Id field value.
func (o *IssueImpactedSegment) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedSegment) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IssueImpactedSegment) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value.
func (o *IssueImpactedSegment) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedSegment) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *IssueImpactedSegment) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueImpactedSegment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["distinct_count"] = o.DistinctCount
	toSerialize["error_count"] = o.ErrorCount
	toSerialize["id"] = o.Id
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueImpactedSegment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DistinctCount *int64  `json:"distinct_count"`
		ErrorCount    *int64  `json:"error_count"`
		Id            *string `json:"id"`
		Name          *string `json:"name"`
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
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"distinct_count", "error_count", "id", "name"})
	} else {
		return err
	}
	o.DistinctCount = *all.DistinctCount
	o.ErrorCount = *all.ErrorCount
	o.Id = *all.Id
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
