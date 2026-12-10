// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCountsAttributes Attributes of situational knowledge entry counts.
type SecurityAgentSituationalKnowledgeCountsAttributes struct {
	// One count per group, largest first.
	Entries []SecurityAgentSituationalKnowledgeCount `json:"entries"`
	// The organization ID.
	OrgId int64 `json:"org_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeCountsAttributes instantiates a new SecurityAgentSituationalKnowledgeCountsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCountsAttributes(entries []SecurityAgentSituationalKnowledgeCount, orgId int64) *SecurityAgentSituationalKnowledgeCountsAttributes {
	this := SecurityAgentSituationalKnowledgeCountsAttributes{}
	this.Entries = entries
	this.OrgId = orgId
	return &this
}

// NewSecurityAgentSituationalKnowledgeCountsAttributesWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCountsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCountsAttributesWithDefaults() *SecurityAgentSituationalKnowledgeCountsAttributes {
	this := SecurityAgentSituationalKnowledgeCountsAttributes{}
	return &this
}

// GetEntries returns the Entries field value.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) GetEntries() []SecurityAgentSituationalKnowledgeCount {
	if o == nil {
		var ret []SecurityAgentSituationalKnowledgeCount
		return ret
	}
	return o.Entries
}

// GetEntriesOk returns a tuple with the Entries field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) GetEntriesOk() (*[]SecurityAgentSituationalKnowledgeCount, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Entries, true
}

// SetEntries sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) SetEntries(v []SecurityAgentSituationalKnowledgeCount) {
	o.Entries = v
}

// GetOrgId returns the OrgId field value.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) GetOrgId() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.OrgId
}

// GetOrgIdOk returns a tuple with the OrgId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) GetOrgIdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OrgId, true
}

// SetOrgId sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) SetOrgId(v int64) {
	o.OrgId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeCountsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["entries"] = o.Entries
	toSerialize["org_id"] = o.OrgId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeCountsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entries *[]SecurityAgentSituationalKnowledgeCount `json:"entries"`
		OrgId   *int64                                    `json:"org_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Entries == nil {
		return fmt.Errorf("required field entries missing")
	}
	if all.OrgId == nil {
		return fmt.Errorf("required field org_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entries", "org_id"})
	} else {
		return err
	}
	o.Entries = *all.Entries
	o.OrgId = *all.OrgId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
