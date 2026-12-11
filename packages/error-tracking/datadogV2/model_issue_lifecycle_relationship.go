// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueLifecycleRelationship Relationship between the issue and the events Error Tracking recorded on it.
// Returned when `lifecycle` is included.
// Comments and other activity on the issue's case are in the case timeline,
// `GET /api/v2/cases/{case_id}/timelines`, where `case_id` is the ID in the `case` relationship.
type IssueLifecycleRelationship struct {
	// Events in the issue's life cycle, newest first.
	Data []IssueLifecycleEventReference `json:"data"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueLifecycleRelationship instantiates a new IssueLifecycleRelationship object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueLifecycleRelationship(data []IssueLifecycleEventReference) *IssueLifecycleRelationship {
	this := IssueLifecycleRelationship{}
	this.Data = data
	return &this
}

// NewIssueLifecycleRelationshipWithDefaults instantiates a new IssueLifecycleRelationship object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueLifecycleRelationshipWithDefaults() *IssueLifecycleRelationship {
	this := IssueLifecycleRelationship{}
	return &this
}

// GetData returns the Data field value.
func (o *IssueLifecycleRelationship) GetData() []IssueLifecycleEventReference {
	if o == nil {
		var ret []IssueLifecycleEventReference
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *IssueLifecycleRelationship) GetDataOk() (*[]IssueLifecycleEventReference, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *IssueLifecycleRelationship) SetData(v []IssueLifecycleEventReference) {
	o.Data = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueLifecycleRelationship) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data"] = o.Data

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueLifecycleRelationship) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *[]IssueLifecycleEventReference `json:"data"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Data == nil {
		return fmt.Errorf("required field data missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data"})
	} else {
		return err
	}
	o.Data = *all.Data

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
