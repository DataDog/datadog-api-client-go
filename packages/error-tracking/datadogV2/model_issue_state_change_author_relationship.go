// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeAuthorRelationship The user who changed the state. Its `user` resource is included when the caller has the `user_access_read`
// permission and the user exists.
// Absent when Error Tracking changed the state: `reason` says why.
type IssueStateChangeAuthorRelationship struct {
	// A reference to a user, such as the user the issue is assigned to.
	Data IssueUserReference `json:"data"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeAuthorRelationship instantiates a new IssueStateChangeAuthorRelationship object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeAuthorRelationship(data IssueUserReference) *IssueStateChangeAuthorRelationship {
	this := IssueStateChangeAuthorRelationship{}
	this.Data = data
	return &this
}

// NewIssueStateChangeAuthorRelationshipWithDefaults instantiates a new IssueStateChangeAuthorRelationship object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeAuthorRelationshipWithDefaults() *IssueStateChangeAuthorRelationship {
	this := IssueStateChangeAuthorRelationship{}
	return &this
}

// GetData returns the Data field value.
func (o *IssueStateChangeAuthorRelationship) GetData() IssueUserReference {
	if o == nil {
		var ret IssueUserReference
		return ret
	}
	return o.Data
}

// GetDataOk returns a tuple with the Data field value
// and a boolean to check if the value has been set.
func (o *IssueStateChangeAuthorRelationship) GetDataOk() (*IssueUserReference, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Data, true
}

// SetData sets field value.
func (o *IssueStateChangeAuthorRelationship) SetData(v IssueUserReference) {
	o.Data = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeAuthorRelationship) MarshalJSON() ([]byte, error) {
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
func (o *IssueStateChangeAuthorRelationship) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Data *IssueUserReference `json:"data"`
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

	hasInvalidField := false
	if all.Data.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Data = *all.Data

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
