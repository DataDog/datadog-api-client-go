// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IssueTeamReference A team that owns the issue.
type IssueTeamReference struct {
	// Team identifier.
	Id string `json:"id"`
	// Details of the team's ownership of the issue.
	Meta *IssueTeamReferenceMeta `json:"meta,omitempty"`
	// Type of the object.
	Type IssueTeamType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIssueTeamReference instantiates a new IssueTeamReference object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIssueTeamReference(id string, typeVar IssueTeamType) *IssueTeamReference {
	this := IssueTeamReference{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewIssueTeamReferenceWithDefaults instantiates a new IssueTeamReference object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIssueTeamReferenceWithDefaults() *IssueTeamReference {
	this := IssueTeamReference{}
	return &this
}

// GetId returns the Id field value.
func (o *IssueTeamReference) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IssueTeamReference) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IssueTeamReference) SetId(v string) {
	o.Id = v
}

// GetMeta returns the Meta field value if set, zero value otherwise.
func (o *IssueTeamReference) GetMeta() IssueTeamReferenceMeta {
	if o == nil || o.Meta == nil {
		var ret IssueTeamReferenceMeta
		return ret
	}
	return *o.Meta
}

// GetMetaOk returns a tuple with the Meta field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IssueTeamReference) GetMetaOk() (*IssueTeamReferenceMeta, bool) {
	if o == nil || o.Meta == nil {
		return nil, false
	}
	return o.Meta, true
}

// HasMeta returns a boolean if a field has been set.
func (o *IssueTeamReference) HasMeta() bool {
	return o != nil && o.Meta != nil
}

// SetMeta gets a reference to the given IssueTeamReferenceMeta and assigns it to the Meta field.
func (o *IssueTeamReference) SetMeta(v IssueTeamReferenceMeta) {
	o.Meta = &v
}

// GetType returns the Type field value.
func (o *IssueTeamReference) GetType() IssueTeamType {
	if o == nil {
		var ret IssueTeamType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *IssueTeamReference) GetTypeOk() (*IssueTeamType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *IssueTeamReference) SetType(v IssueTeamType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IssueTeamReference) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	if o.Meta != nil {
		toSerialize["meta"] = o.Meta
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IssueTeamReference) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *string                 `json:"id"`
		Meta *IssueTeamReferenceMeta `json:"meta,omitempty"`
		Type *IssueTeamType          `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"id", "meta", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
	if all.Meta != nil && all.Meta.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Meta = all.Meta
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
