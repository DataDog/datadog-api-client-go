// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricAgentFilteringRuleSummary Agent filtering rule summary.
type MetricAgentFilteringRuleSummary struct {
	// Attributes of an Agent filtering rule summary.
	Attributes MetricAgentFilteringRuleSummaryAttributes `json:"attributes"`
	// Rule ID.
	Id string `json:"id"`
	// Links of a filtering rule resource.
	Links MetricFilteringRuleLinks `json:"links"`
	// Agent filtering rule resource type.
	Type MetricAgentFilteringRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricAgentFilteringRuleSummary instantiates a new MetricAgentFilteringRuleSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricAgentFilteringRuleSummary(attributes MetricAgentFilteringRuleSummaryAttributes, id string, links MetricFilteringRuleLinks, typeVar MetricAgentFilteringRuleType) *MetricAgentFilteringRuleSummary {
	this := MetricAgentFilteringRuleSummary{}
	this.Attributes = attributes
	this.Id = id
	this.Links = links
	this.Type = typeVar
	return &this
}

// NewMetricAgentFilteringRuleSummaryWithDefaults instantiates a new MetricAgentFilteringRuleSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricAgentFilteringRuleSummaryWithDefaults() *MetricAgentFilteringRuleSummary {
	this := MetricAgentFilteringRuleSummary{}
	var typeVar MetricAgentFilteringRuleType = METRICAGENTFILTERINGRULETYPE_METRIC_AGENT_FILTERING_RULES
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *MetricAgentFilteringRuleSummary) GetAttributes() MetricAgentFilteringRuleSummaryAttributes {
	if o == nil {
		var ret MetricAgentFilteringRuleSummaryAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummary) GetAttributesOk() (*MetricAgentFilteringRuleSummaryAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *MetricAgentFilteringRuleSummary) SetAttributes(v MetricAgentFilteringRuleSummaryAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *MetricAgentFilteringRuleSummary) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummary) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *MetricAgentFilteringRuleSummary) SetId(v string) {
	o.Id = v
}

// GetLinks returns the Links field value.
func (o *MetricAgentFilteringRuleSummary) GetLinks() MetricFilteringRuleLinks {
	if o == nil {
		var ret MetricFilteringRuleLinks
		return ret
	}
	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummary) GetLinksOk() (*MetricFilteringRuleLinks, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value.
func (o *MetricAgentFilteringRuleSummary) SetLinks(v MetricFilteringRuleLinks) {
	o.Links = v
}

// GetType returns the Type field value.
func (o *MetricAgentFilteringRuleSummary) GetType() MetricAgentFilteringRuleType {
	if o == nil {
		var ret MetricAgentFilteringRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MetricAgentFilteringRuleSummary) GetTypeOk() (*MetricAgentFilteringRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MetricAgentFilteringRuleSummary) SetType(v MetricAgentFilteringRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricAgentFilteringRuleSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["links"] = o.Links
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricAgentFilteringRuleSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *MetricAgentFilteringRuleSummaryAttributes `json:"attributes"`
		Id         *string                                    `json:"id"`
		Links      *MetricFilteringRuleLinks                  `json:"links"`
		Type       *MetricAgentFilteringRuleType              `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Links == nil {
		return fmt.Errorf("required field links missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "links", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
	if all.Links.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Links = *all.Links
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
