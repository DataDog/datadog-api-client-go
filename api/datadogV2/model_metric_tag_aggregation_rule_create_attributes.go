// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleCreateAttributes Tag aggregation rule create attributes.
type MetricTagAggregationRuleCreateAttributes struct {
	// Names of the metrics to aggregate. Only distributions and rates submitted through the Datadog Agent, with a tag configuration, are added; the others are skipped and counted in the response.
	MetricNames []string `json:"metric_names"`
	// Name of the tag aggregation rule.
	RuleName string `json:"rule_name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleCreateAttributes instantiates a new MetricTagAggregationRuleCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleCreateAttributes(metricNames []string, ruleName string) *MetricTagAggregationRuleCreateAttributes {
	this := MetricTagAggregationRuleCreateAttributes{}
	this.MetricNames = metricNames
	this.RuleName = ruleName
	return &this
}

// NewMetricTagAggregationRuleCreateAttributesWithDefaults instantiates a new MetricTagAggregationRuleCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleCreateAttributesWithDefaults() *MetricTagAggregationRuleCreateAttributes {
	this := MetricTagAggregationRuleCreateAttributes{}
	return &this
}

// GetMetricNames returns the MetricNames field value.
func (o *MetricTagAggregationRuleCreateAttributes) GetMetricNames() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.MetricNames
}

// GetMetricNamesOk returns a tuple with the MetricNames field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleCreateAttributes) GetMetricNamesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MetricNames, true
}

// SetMetricNames sets field value.
func (o *MetricTagAggregationRuleCreateAttributes) SetMetricNames(v []string) {
	o.MetricNames = v
}

// GetRuleName returns the RuleName field value.
func (o *MetricTagAggregationRuleCreateAttributes) GetRuleName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.RuleName
}

// GetRuleNameOk returns a tuple with the RuleName field value
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleCreateAttributes) GetRuleNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RuleName, true
}

// SetRuleName sets field value.
func (o *MetricTagAggregationRuleCreateAttributes) SetRuleName(v string) {
	o.RuleName = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["metric_names"] = o.MetricNames
	toSerialize["rule_name"] = o.RuleName

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MetricNames *[]string `json:"metric_names"`
		RuleName    *string   `json:"rule_name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.MetricNames == nil {
		return fmt.Errorf("required field metric_names missing")
	}
	if all.RuleName == nil {
		return fmt.Errorf("required field rule_name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"metric_names", "rule_name"})
	} else {
		return err
	}
	o.MetricNames = *all.MetricNames
	o.RuleName = *all.RuleName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
