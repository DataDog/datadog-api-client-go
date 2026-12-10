// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentProceduralKnowledgeAttributes Attributes of a procedural knowledge entry response.
type SecurityAgentProceduralKnowledgeAttributes struct {
	// A procedure.
	Entry SecurityAgentProceduralKnowledgeEntry `json:"entry"`
	// The maximum length of a procedure's `content`, in Unicode code points.
	MaxContentsLength int64 `json:"max_contents_length"`
	// The maximum length of a procedure's `name`, in bytes.
	MaxNameLength int64 `json:"max_name_length"`
	// The organization ID.
	OrgId int64 `json:"org_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentProceduralKnowledgeAttributes instantiates a new SecurityAgentProceduralKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentProceduralKnowledgeAttributes(entry SecurityAgentProceduralKnowledgeEntry, maxContentsLength int64, maxNameLength int64, orgId int64) *SecurityAgentProceduralKnowledgeAttributes {
	this := SecurityAgentProceduralKnowledgeAttributes{}
	this.Entry = entry
	this.MaxContentsLength = maxContentsLength
	this.MaxNameLength = maxNameLength
	this.OrgId = orgId
	return &this
}

// NewSecurityAgentProceduralKnowledgeAttributesWithDefaults instantiates a new SecurityAgentProceduralKnowledgeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentProceduralKnowledgeAttributesWithDefaults() *SecurityAgentProceduralKnowledgeAttributes {
	this := SecurityAgentProceduralKnowledgeAttributes{}
	return &this
}

// GetEntry returns the Entry field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetEntry() SecurityAgentProceduralKnowledgeEntry {
	if o == nil {
		var ret SecurityAgentProceduralKnowledgeEntry
		return ret
	}
	return o.Entry
}

// GetEntryOk returns a tuple with the Entry field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetEntryOk() (*SecurityAgentProceduralKnowledgeEntry, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entry, true
}

// SetEntry sets field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) SetEntry(v SecurityAgentProceduralKnowledgeEntry) {
	o.Entry = v
}

// GetMaxContentsLength returns the MaxContentsLength field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetMaxContentsLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxContentsLength
}

// GetMaxContentsLengthOk returns a tuple with the MaxContentsLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetMaxContentsLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxContentsLength, true
}

// SetMaxContentsLength sets field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) SetMaxContentsLength(v int64) {
	o.MaxContentsLength = v
}

// GetMaxNameLength returns the MaxNameLength field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetMaxNameLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxNameLength
}

// GetMaxNameLengthOk returns a tuple with the MaxNameLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetMaxNameLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxNameLength, true
}

// SetMaxNameLength sets field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) SetMaxNameLength(v int64) {
	o.MaxNameLength = v
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentProceduralKnowledgeAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentProceduralKnowledgeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entry"] = o.Entry
	toSerialize["max_contents_length"] = o.MaxContentsLength
	toSerialize["max_name_length"] = o.MaxNameLength
	toSerialize["org_id"] = o.OrgId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentProceduralKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entry             *SecurityAgentProceduralKnowledgeEntry `json:"entry"`
		MaxContentsLength *int64                                 `json:"max_contents_length"`
		MaxNameLength     *int64                                 `json:"max_name_length"`
		OrgId             *int64                                 `json:"org_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Entry == nil {
		return fmt.Errorf("required field entry missing")
	}
	if all.MaxContentsLength == nil {
		return fmt.Errorf("required field max_contents_length missing")
	}
	if all.MaxNameLength == nil {
		return fmt.Errorf("required field max_name_length missing")
	}
	if all.OrgId == nil {
		return fmt.Errorf("required field org_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entry", "max_contents_length", "max_name_length", "org_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Entry.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Entry = *all.Entry
	o.MaxContentsLength = *all.MaxContentsLength
	o.MaxNameLength = *all.MaxNameLength
	o.OrgId = *all.OrgId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
