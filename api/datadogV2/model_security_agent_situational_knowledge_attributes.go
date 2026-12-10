// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeAttributes Attributes of a situational knowledge entry response.
type SecurityAgentSituationalKnowledgeAttributes struct {
	// A situational knowledge entry.
	Entry SecurityAgentSituationalKnowledgeEntry `json:"entry"`
	// The maximum length of an entry's `content`, in bytes.
	MaxContentsLength int64 `json:"max_contents_length"`
	// The maximum length of an entry's `title`, in bytes.
	MaxTitleLength int64 `json:"max_title_length"`
	// The organization ID.
	OrgId int64 `json:"org_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeAttributes instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeAttributes(entry SecurityAgentSituationalKnowledgeEntry, maxContentsLength int64, maxTitleLength int64, orgId int64) *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	this.Entry = entry
	this.MaxContentsLength = maxContentsLength
	this.MaxTitleLength = maxTitleLength
	this.OrgId = orgId
	return &this
}

// NewSecurityAgentSituationalKnowledgeAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeAttributesWithDefaults() *SecurityAgentSituationalKnowledgeAttributes {
	this := SecurityAgentSituationalKnowledgeAttributes{}
	return &this
}

// GetEntry returns the Entry field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetEntry() SecurityAgentSituationalKnowledgeEntry {
	if o == nil {
		var ret SecurityAgentSituationalKnowledgeEntry
		return ret
	}
	return o.Entry
}

// GetEntryOk returns a tuple with the Entry field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetEntryOk() (*SecurityAgentSituationalKnowledgeEntry, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entry, true
}

// SetEntry sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetEntry(v SecurityAgentSituationalKnowledgeEntry) {
	o.Entry = v
}

// GetMaxContentsLength returns the MaxContentsLength field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetMaxContentsLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxContentsLength
}

// GetMaxContentsLengthOk returns a tuple with the MaxContentsLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetMaxContentsLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxContentsLength, true
}

// SetMaxContentsLength sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetMaxContentsLength(v int64) {
	o.MaxContentsLength = v
}

// GetMaxTitleLength returns the MaxTitleLength field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetMaxTitleLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxTitleLength
}

// GetMaxTitleLengthOk returns a tuple with the MaxTitleLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetMaxTitleLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxTitleLength, true
}

// SetMaxTitleLength sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetMaxTitleLength(v int64) {
	o.MaxTitleLength = v
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentSituationalKnowledgeAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entry"] = o.Entry
	toSerialize["max_contents_length"] = o.MaxContentsLength
	toSerialize["max_title_length"] = o.MaxTitleLength
	toSerialize["org_id"] = o.OrgId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entry             *SecurityAgentSituationalKnowledgeEntry `json:"entry"`
		MaxContentsLength *int64                                  `json:"max_contents_length"`
		MaxTitleLength    *int64                                  `json:"max_title_length"`
		OrgId             *int64                                  `json:"org_id"`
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
	if all.MaxTitleLength == nil {
		return fmt.Errorf("required field max_title_length missing")
	}
	if all.OrgId == nil {
		return fmt.Errorf("required field org_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entry", "max_contents_length", "max_title_length", "org_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Entry.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Entry = *all.Entry
	o.MaxContentsLength = *all.MaxContentsLength
	o.MaxTitleLength = *all.MaxTitleLength
	o.OrgId = *all.OrgId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
