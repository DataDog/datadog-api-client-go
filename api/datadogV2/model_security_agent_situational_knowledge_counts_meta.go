// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSituationalKnowledgeCountsMeta Metadata of situational knowledge entry counts.
type SecurityAgentSituationalKnowledgeCountsMeta struct {
	// The number of groups returned.
	GroupCount int64 `json:"group_count"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSituationalKnowledgeCountsMeta instantiates a new SecurityAgentSituationalKnowledgeCountsMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSituationalKnowledgeCountsMeta(groupCount int64) *SecurityAgentSituationalKnowledgeCountsMeta {
	this := SecurityAgentSituationalKnowledgeCountsMeta{}
	this.GroupCount = groupCount
	return &this
}

// NewSecurityAgentSituationalKnowledgeCountsMetaWithDefaults instantiates a new SecurityAgentSituationalKnowledgeCountsMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSituationalKnowledgeCountsMetaWithDefaults() *SecurityAgentSituationalKnowledgeCountsMeta {
	this := SecurityAgentSituationalKnowledgeCountsMeta{}
	return &this
}

// GetGroupCount returns the GroupCount field value.
func (o *SecurityAgentSituationalKnowledgeCountsMeta) GetGroupCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.GroupCount
}

// GetGroupCountOk returns a tuple with the GroupCount field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSituationalKnowledgeCountsMeta) GetGroupCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupCount, true
}

// SetGroupCount sets field value.
func (o *SecurityAgentSituationalKnowledgeCountsMeta) SetGroupCount(v int64) {
	o.GroupCount = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSituationalKnowledgeCountsMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["group_count"] = o.GroupCount

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSituationalKnowledgeCountsMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		GroupCount *int64 `json:"group_count"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.GroupCount == nil {
		return fmt.Errorf("required field group_count missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"group_count"})
	} else {
		return err
	}
	o.GroupCount = *all.GroupCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
