// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IssueImpactedAccount An account affected by the issue.
type IssueImpactedAccount struct {
	// Number of the issue's error events for this account.
	ErrorCount int64 `json:"error_count"`
	// Account ID, from the `account.id` attribute.
	Id string `json:"id"`
	// Account name from the errors or, if absent, from the Product Analytics account profile. Omitted when
	// unavailable.
	Name *string `json:"name,omitempty"`
	// IDs of the requested segments the account belongs to.
	SegmentIds []string `json:"segment_ids"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueImpactedAccount instantiates a new IssueImpactedAccount object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueImpactedAccount(errorCount int64, id string, segmentIds []string) *IssueImpactedAccount {
	this := IssueImpactedAccount{}
	this.ErrorCount = errorCount
	this.Id = id
	this.SegmentIds = segmentIds
	return &this
}

// NewIssueImpactedAccountWithDefaults instantiates a new IssueImpactedAccount object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueImpactedAccountWithDefaults() *IssueImpactedAccount {
	this := IssueImpactedAccount{}
	return &this
}

// GetErrorCount returns the ErrorCount field value.
func (o *IssueImpactedAccount) GetErrorCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ErrorCount
}

// GetErrorCountOk returns a tuple with the ErrorCount field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedAccount) GetErrorCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ErrorCount, true
}

// SetErrorCount sets field value.
func (o *IssueImpactedAccount) SetErrorCount(v int64) {
	o.ErrorCount = v
}

// GetId returns the Id field value.
func (o *IssueImpactedAccount) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedAccount) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IssueImpactedAccount) SetId(v string) {
	o.Id = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *IssueImpactedAccount) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueImpactedAccount) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *IssueImpactedAccount) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *IssueImpactedAccount) SetName(v string) {
	o.Name = &v
}

// GetSegmentIds returns the SegmentIds field value.
func (o *IssueImpactedAccount) GetSegmentIds() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.SegmentIds
}

// GetSegmentIdsOk returns a tuple with the SegmentIds field value
// and a boolean to check if the value has been set.
func (o *IssueImpactedAccount) GetSegmentIdsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SegmentIds, true
}

// SetSegmentIds sets field value.
func (o *IssueImpactedAccount) SetSegmentIds(v []string) {
	o.SegmentIds = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueImpactedAccount) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["error_count"] = o.ErrorCount
	toSerialize["id"] = o.Id
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	toSerialize["segment_ids"] = o.SegmentIds

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueImpactedAccount) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ErrorCount *int64    `json:"error_count"`
		Id         *string   `json:"id"`
		Name       *string   `json:"name,omitempty"`
		SegmentIds *[]string `json:"segment_ids"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ErrorCount == nil {
		return fmt.Errorf("required field error_count missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.SegmentIds == nil {
		return fmt.Errorf("required field segment_ids missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"error_count", "id", "name", "segment_ids"})
	} else {
		return err
	}
	o.ErrorCount = *all.ErrorCount
	o.Id = *all.Id
	o.Name = all.Name
	o.SegmentIds = *all.SegmentIds

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
