// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeListAttributes Attributes of a page of situational knowledge entries.
type SecurityAgentSituationalKnowledgeListAttributes struct {
	// The entries of the page.
	Entries []SecurityAgentSituationalKnowledgeEntry `json:"entries"`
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

// NewSecurityAgentSituationalKnowledgeListAttributes instantiates a new SecurityAgentSituationalKnowledgeListAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeListAttributes(entries []SecurityAgentSituationalKnowledgeEntry, maxContentsLength int64, maxTitleLength int64, orgId int64) *SecurityAgentSituationalKnowledgeListAttributes {
	this := SecurityAgentSituationalKnowledgeListAttributes{}
	this.Entries = entries
	this.MaxContentsLength = maxContentsLength
	this.MaxTitleLength = maxTitleLength
	this.OrgId = orgId
	return &this
}

// NewSecurityAgentSituationalKnowledgeListAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeListAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeListAttributesWithDefaults() *SecurityAgentSituationalKnowledgeListAttributes {
	this := SecurityAgentSituationalKnowledgeListAttributes{}
	return &this
}

// GetEntries returns the Entries field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetEntries() []SecurityAgentSituationalKnowledgeEntry {
	if o == nil {
		var ret []SecurityAgentSituationalKnowledgeEntry
		return ret
	}
	return o.Entries
}

// GetEntriesOk returns a tuple with the Entries field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetEntriesOk() (*[]SecurityAgentSituationalKnowledgeEntry, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entries, true
}

// SetEntries sets field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) SetEntries(v []SecurityAgentSituationalKnowledgeEntry) {
	o.Entries = v
}

// GetMaxContentsLength returns the MaxContentsLength field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetMaxContentsLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxContentsLength
}

// GetMaxContentsLengthOk returns a tuple with the MaxContentsLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetMaxContentsLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxContentsLength, true
}

// SetMaxContentsLength sets field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) SetMaxContentsLength(v int64) {
	o.MaxContentsLength = v
}

// GetMaxTitleLength returns the MaxTitleLength field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetMaxTitleLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxTitleLength
}

// GetMaxTitleLengthOk returns a tuple with the MaxTitleLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetMaxTitleLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxTitleLength, true
}

// SetMaxTitleLength sets field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) SetMaxTitleLength(v int64) {
	o.MaxTitleLength = v
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeListAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentSituationalKnowledgeListAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeListAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entries"] = o.Entries
	toSerialize["max_contents_length"] = o.MaxContentsLength
	toSerialize["max_title_length"] = o.MaxTitleLength
	toSerialize["org_id"] = o.OrgId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeListAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entries           *[]SecurityAgentSituationalKnowledgeEntry `json:"entries"`
		MaxContentsLength *int64                                    `json:"max_contents_length"`
		MaxTitleLength    *int64                                    `json:"max_title_length"`
		OrgId             *int64                                    `json:"org_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Entries == nil {
		return fmt.Errorf("required field entries missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"entries", "max_contents_length", "max_title_length", "org_id"})
	} else {
		return err
	}
	o.Entries = *all.Entries
	o.MaxContentsLength = *all.MaxContentsLength
	o.MaxTitleLength = *all.MaxTitleLength
	o.OrgId = *all.OrgId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
