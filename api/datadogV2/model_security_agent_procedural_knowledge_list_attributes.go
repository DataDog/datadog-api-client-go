// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentProceduralKnowledgeListAttributes Attributes of the organization's procedures.
type SecurityAgentProceduralKnowledgeListAttributes struct {
	// The procedures.
	Entries []SecurityAgentProceduralKnowledgeEntry `json:"entries"`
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

// NewSecurityAgentProceduralKnowledgeListAttributes instantiates a new SecurityAgentProceduralKnowledgeListAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentProceduralKnowledgeListAttributes(entries []SecurityAgentProceduralKnowledgeEntry, maxContentsLength int64, maxNameLength int64, orgId int64) *SecurityAgentProceduralKnowledgeListAttributes {
	this := SecurityAgentProceduralKnowledgeListAttributes{}
	this.Entries = entries
	this.MaxContentsLength = maxContentsLength
	this.MaxNameLength = maxNameLength
	this.OrgId = orgId
	return &this
}

// NewSecurityAgentProceduralKnowledgeListAttributesWithDefaults instantiates a new SecurityAgentProceduralKnowledgeListAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentProceduralKnowledgeListAttributesWithDefaults() *SecurityAgentProceduralKnowledgeListAttributes {
	this := SecurityAgentProceduralKnowledgeListAttributes{}
	return &this
}

// GetEntries returns the Entries field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetEntries() []SecurityAgentProceduralKnowledgeEntry {
	if o == nil {
		var ret []SecurityAgentProceduralKnowledgeEntry
		return ret
	}
	return o.Entries
}

// GetEntriesOk returns a tuple with the Entries field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetEntriesOk() (*[]SecurityAgentProceduralKnowledgeEntry, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entries, true
}

// SetEntries sets field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) SetEntries(v []SecurityAgentProceduralKnowledgeEntry) {
	o.Entries = v
}

// GetMaxContentsLength returns the MaxContentsLength field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetMaxContentsLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxContentsLength
}

// GetMaxContentsLengthOk returns a tuple with the MaxContentsLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetMaxContentsLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxContentsLength, true
}

// SetMaxContentsLength sets field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) SetMaxContentsLength(v int64) {
	o.MaxContentsLength = v
}

// GetMaxNameLength returns the MaxNameLength field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetMaxNameLength() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxNameLength
}

// GetMaxNameLengthOk returns a tuple with the MaxNameLength field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetMaxNameLengthOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxNameLength, true
}

// SetMaxNameLength sets field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) SetMaxNameLength(v int64) {
	o.MaxNameLength = v
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentProceduralKnowledgeListAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentProceduralKnowledgeListAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentProceduralKnowledgeListAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entries"] = o.Entries
	toSerialize["max_contents_length"] = o.MaxContentsLength
	toSerialize["max_name_length"] = o.MaxNameLength
	toSerialize["org_id"] = o.OrgId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentProceduralKnowledgeListAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entries           *[]SecurityAgentProceduralKnowledgeEntry `json:"entries"`
		MaxContentsLength *int64                                   `json:"max_contents_length"`
		MaxNameLength     *int64                                   `json:"max_name_length"`
		OrgId             *int64                                   `json:"org_id"`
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
	if all.MaxNameLength == nil {
		return fmt.Errorf("required field max_name_length missing")
	}
	if all.OrgId == nil {
		return fmt.Errorf("required field org_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entries", "max_contents_length", "max_name_length", "org_id"})
	} else {
		return err
	}
	o.Entries = *all.Entries
	o.MaxContentsLength = *all.MaxContentsLength
	o.MaxNameLength = *all.MaxNameLength
	o.OrgId = *all.OrgId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
