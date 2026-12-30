// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CampaignMeta Counts for the campaign, returned with `include_meta=true`. Counts can lag a few minutes behind a change to the campaign or its rules.
type CampaignMeta struct {
	// The number of entities in the campaign.
	EntityCount *int64 `json:"entity_count,omitempty"`
	// The number of rules in the campaign.
	RuleCount *int64 `json:"rule_count,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCampaignMeta instantiates a new CampaignMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCampaignMeta() *CampaignMeta {
	this := CampaignMeta{}
	return &this
}

// NewCampaignMetaWithDefaults instantiates a new CampaignMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCampaignMetaWithDefaults() *CampaignMeta {
	this := CampaignMeta{}
	return &this
}

// GetEntityCount returns the EntityCount field value if set, zero value otherwise.
func (o *CampaignMeta) GetEntityCount() int64 {
	if o == nil || o.EntityCount == nil {
		var ret int64
		return ret
	}
	return *o.EntityCount
}

// GetEntityCountOk returns a tuple with the EntityCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignMeta) GetEntityCountOk() (*int64, bool) {
	if o == nil || o.EntityCount == nil {
		return nil, false
	}
	return o.EntityCount, true
}

// HasEntityCount returns a boolean if a field has been set.
func (o *CampaignMeta) HasEntityCount() bool {
	return o != nil && o.EntityCount != nil
}

// SetEntityCount gets a reference to the given int64 and assigns it to the EntityCount field.
func (o *CampaignMeta) SetEntityCount(v int64) {
	o.EntityCount = &v
}

// GetRuleCount returns the RuleCount field value if set, zero value otherwise.
func (o *CampaignMeta) GetRuleCount() int64 {
	if o == nil || o.RuleCount == nil {
		var ret int64
		return ret
	}
	return *o.RuleCount
}

// GetRuleCountOk returns a tuple with the RuleCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignMeta) GetRuleCountOk() (*int64, bool) {
	if o == nil || o.RuleCount == nil {
		return nil, false
	}
	return o.RuleCount, true
}

// HasRuleCount returns a boolean if a field has been set.
func (o *CampaignMeta) HasRuleCount() bool {
	return o != nil && o.RuleCount != nil
}

// SetRuleCount gets a reference to the given int64 and assigns it to the RuleCount field.
func (o *CampaignMeta) SetRuleCount(v int64) {
	o.RuleCount = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CampaignMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EntityCount != nil {
		toSerialize["entity_count"] = o.EntityCount
	}
	if o.RuleCount != nil {
		toSerialize["rule_count"] = o.RuleCount
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CampaignMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EntityCount *int64 `json:"entity_count,omitempty"`
		RuleCount   *int64 `json:"rule_count,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entity_count", "rule_count"})
	} else {
		return err
	}
	o.EntityCount = all.EntityCount
	o.RuleCount = all.RuleCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
