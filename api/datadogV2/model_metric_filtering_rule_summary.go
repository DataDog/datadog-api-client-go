// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricFilteringRuleSummary Agent or Server filtering rule summary.
type MetricFilteringRuleSummary struct {
	// Attributes of a combined filtering rule summary.
	Attributes MetricFilteringRuleSummaryAttributes `json:"attributes"`
	// Rule ID.
	Id string `json:"id"`
	// Links of a filtering rule resource.
	Links MetricFilteringRuleLinks `json:"links"`
	// Filtering rule resource type.
	Type MetricFilteringRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricFilteringRuleSummary instantiates a new MetricFilteringRuleSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricFilteringRuleSummary(attributes MetricFilteringRuleSummaryAttributes, id string, links MetricFilteringRuleLinks, typeVar MetricFilteringRuleType) *MetricFilteringRuleSummary {
	this := MetricFilteringRuleSummary{}
	this.Attributes = attributes
	this.Id = id
	this.Links = links
	this.Type = typeVar
	return &this
}

// NewMetricFilteringRuleSummaryWithDefaults instantiates a new MetricFilteringRuleSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricFilteringRuleSummaryWithDefaults() *MetricFilteringRuleSummary {
	this := MetricFilteringRuleSummary{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *MetricFilteringRuleSummary) GetAttributes() MetricFilteringRuleSummaryAttributes {
	if o == nil {
		var ret MetricFilteringRuleSummaryAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleSummary) GetAttributesOk() (*MetricFilteringRuleSummaryAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *MetricFilteringRuleSummary) SetAttributes(v MetricFilteringRuleSummaryAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *MetricFilteringRuleSummary) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleSummary) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *MetricFilteringRuleSummary) SetId(v string) {
	o.Id = v
}

// GetLinks returns the Links field value.
func (o *MetricFilteringRuleSummary) GetLinks() MetricFilteringRuleLinks {
	if o == nil {
		var ret MetricFilteringRuleLinks
		return ret
	}
	return o.Links
}

// GetLinksOk returns a tuple with the Links field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleSummary) GetLinksOk() (*MetricFilteringRuleLinks, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Links, true
}

// SetLinks sets field value.
func (o *MetricFilteringRuleSummary) SetLinks(v MetricFilteringRuleLinks) {
	o.Links = v
}

// GetType returns the Type field value.
func (o *MetricFilteringRuleSummary) GetType() MetricFilteringRuleType {
	if o == nil {
		var ret MetricFilteringRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MetricFilteringRuleSummary) GetTypeOk() (*MetricFilteringRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MetricFilteringRuleSummary) SetType(v MetricFilteringRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricFilteringRuleSummary) MarshalJSON() ([]byte, error) {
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
func (o *MetricFilteringRuleSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *MetricFilteringRuleSummaryAttributes `json:"attributes"`
		Id         *string                               `json:"id"`
		Links      *MetricFilteringRuleLinks             `json:"links"`
		Type       *MetricFilteringRuleType              `json:"type"`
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
