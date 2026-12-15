// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueStateChangeRelationships Relationship between the state change and other resources.
type IssueStateChangeRelationships struct {
	// The user who changed the state. Its `user` resource is included when the caller has the `user_access_read`
	// permission and the user exists.
	// Absent when Error Tracking changed the state: `reason` says why.
	Author *IssueStateChangeAuthorRelationship `json:"author,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueStateChangeRelationships instantiates a new IssueStateChangeRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueStateChangeRelationships() *IssueStateChangeRelationships {
	this := IssueStateChangeRelationships{}
	return &this
}

// NewIssueStateChangeRelationshipsWithDefaults instantiates a new IssueStateChangeRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueStateChangeRelationshipsWithDefaults() *IssueStateChangeRelationships {
	this := IssueStateChangeRelationships{}
	return &this
}

// GetAuthor returns the Author field value if set, zero value otherwise.
func (o *IssueStateChangeRelationships) GetAuthor() IssueStateChangeAuthorRelationship {
	if o == nil || o.Author == nil {
		var ret IssueStateChangeAuthorRelationship
		return ret
	}
	return *o.Author
}

// GetAuthorOk returns a tuple with the Author field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueStateChangeRelationships) GetAuthorOk() (*IssueStateChangeAuthorRelationship, bool) {
	if o == nil || o.Author == nil {
		return nil, false
	}
	return o.Author, true
}

// HasAuthor returns a boolean if a field has been set.
func (o *IssueStateChangeRelationships) HasAuthor() bool {
	return o != nil && o.Author != nil
}

// SetAuthor gets a reference to the given IssueStateChangeAuthorRelationship and assigns it to the Author field.
func (o *IssueStateChangeRelationships) SetAuthor(v IssueStateChangeAuthorRelationship) {
	o.Author = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueStateChangeRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Author != nil {
		toSerialize["author"] = o.Author
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueStateChangeRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Author *IssueStateChangeAuthorRelationship `json:"author,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"author"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Author != nil && all.Author.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Author = all.Author

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
