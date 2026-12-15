// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleSummary Tag aggregation rule summary.
type MetricTagAggregationRuleSummary struct {
	// Attributes of a tag aggregation rule summary.
	Attributes MetricTagAggregationRuleSummaryAttributes `json:"attributes"`
	// Rule ID.
	Id string `json:"id"`
	// Tag aggregation rule resource type.
	Type MetricTagAggregationRuleType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleSummary instantiates a new MetricTagAggregationRuleSummary object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleSummary(attributes MetricTagAggregationRuleSummaryAttributes, id string, typeVar MetricTagAggregationRuleType) *MetricTagAggregationRuleSummary {
	this := MetricTagAggregationRuleSummary{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewMetricTagAggregationRuleSummaryWithDefaults instantiates a new MetricTagAggregationRuleSummary object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleSummaryWithDefaults() *MetricTagAggregationRuleSummary {
	this := MetricTagAggregationRuleSummary{}
	var typeVar MetricTagAggregationRuleType = METRICTAGAGGREGATIONRULETYPE_METRIC_TAG_AGGREGATION_RULES
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *MetricTagAggregationRuleSummary) GetAttributes() MetricTagAggregationRuleSummaryAttributes {
	if o == nil {
		var ret MetricTagAggregationRuleSummaryAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummary) GetAttributesOk() (*MetricTagAggregationRuleSummaryAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *MetricTagAggregationRuleSummary) SetAttributes(v MetricTagAggregationRuleSummaryAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *MetricTagAggregationRuleSummary) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummary) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *MetricTagAggregationRuleSummary) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *MetricTagAggregationRuleSummary) GetType() MetricTagAggregationRuleType {
	if o == nil {
		var ret MetricTagAggregationRuleType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleSummary) GetTypeOk() (*MetricTagAggregationRuleType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MetricTagAggregationRuleSummary) SetType(v MetricTagAggregationRuleType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleSummary) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleSummary) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *MetricTagAggregationRuleSummaryAttributes `json:"attributes"`
		Id         *string                                    `json:"id"`
		Type       *MetricTagAggregationRuleType              `json:"type"`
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
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = *all.Id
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
