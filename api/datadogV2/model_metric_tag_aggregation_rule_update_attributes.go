// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricTagAggregationRuleUpdateAttributes Tag aggregation rule update attributes.
type MetricTagAggregationRuleUpdateAttributes struct {
	// Names of the metrics to add. Metrics already in the rule are ignored; the others are skipped as on create.
	MetricsToAdd []string `json:"metrics_to_add,omitempty"`
	// Names of the metrics to remove.
	MetricsToRemove []string `json:"metrics_to_remove,omitempty"`
	// New name of the tag aggregation rule. The name is kept when omitted or empty.
	RuleName *string `json:"rule_name,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMetricTagAggregationRuleUpdateAttributes instantiates a new MetricTagAggregationRuleUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricTagAggregationRuleUpdateAttributes() *MetricTagAggregationRuleUpdateAttributes {
	this := MetricTagAggregationRuleUpdateAttributes{}
	return &this
}

// NewMetricTagAggregationRuleUpdateAttributesWithDefaults instantiates a new MetricTagAggregationRuleUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricTagAggregationRuleUpdateAttributesWithDefaults() *MetricTagAggregationRuleUpdateAttributes {
	this := MetricTagAggregationRuleUpdateAttributes{}
	return &this
}

// GetMetricsToAdd returns the MetricsToAdd field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleUpdateAttributes) GetMetricsToAdd() []string {
	if o == nil || o.MetricsToAdd == nil {
		var ret []string
		return ret
	}
	return o.MetricsToAdd
}

// GetMetricsToAddOk returns a tuple with the MetricsToAdd field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) GetMetricsToAddOk() (*[]string, bool) {
	if o == nil || o.MetricsToAdd == nil {
		return nil, false
	}
	return &o.MetricsToAdd, true
}

// HasMetricsToAdd returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) HasMetricsToAdd() bool {
	return o != nil && o.MetricsToAdd != nil
}

// SetMetricsToAdd gets a reference to the given []string and assigns it to the MetricsToAdd field.
func (o *MetricTagAggregationRuleUpdateAttributes) SetMetricsToAdd(v []string) {
	o.MetricsToAdd = v
}

// GetMetricsToRemove returns the MetricsToRemove field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleUpdateAttributes) GetMetricsToRemove() []string {
	if o == nil || o.MetricsToRemove == nil {
		var ret []string
		return ret
	}
	return o.MetricsToRemove
}

// GetMetricsToRemoveOk returns a tuple with the MetricsToRemove field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) GetMetricsToRemoveOk() (*[]string, bool) {
	if o == nil || o.MetricsToRemove == nil {
		return nil, false
	}
	return &o.MetricsToRemove, true
}

// HasMetricsToRemove returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) HasMetricsToRemove() bool {
	return o != nil && o.MetricsToRemove != nil
}

// SetMetricsToRemove gets a reference to the given []string and assigns it to the MetricsToRemove field.
func (o *MetricTagAggregationRuleUpdateAttributes) SetMetricsToRemove(v []string) {
	o.MetricsToRemove = v
}

// GetRuleName returns the RuleName field value if set, zero value otherwise.
func (o *MetricTagAggregationRuleUpdateAttributes) GetRuleName() string {
	if o == nil || o.RuleName == nil {
		var ret string
		return ret
	}
	return *o.RuleName
}

// GetRuleNameOk returns a tuple with the RuleName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) GetRuleNameOk() (*string, bool) {
	if o == nil || o.RuleName == nil {
		return nil, false
	}
	return o.RuleName, true
}

// HasRuleName returns a boolean if a field has been set.
func (o *MetricTagAggregationRuleUpdateAttributes) HasRuleName() bool {
	return o != nil && o.RuleName != nil
}

// SetRuleName gets a reference to the given string and assigns it to the RuleName field.
func (o *MetricTagAggregationRuleUpdateAttributes) SetRuleName(v string) {
	o.RuleName = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricTagAggregationRuleUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.MetricsToAdd != nil {
		toSerialize["metrics_to_add"] = o.MetricsToAdd
	}
	if o.MetricsToRemove != nil {
		toSerialize["metrics_to_remove"] = o.MetricsToRemove
	}
	if o.RuleName != nil {
		toSerialize["rule_name"] = o.RuleName
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricTagAggregationRuleUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		MetricsToAdd    []string `json:"metrics_to_add,omitempty"`
		MetricsToRemove []string `json:"metrics_to_remove,omitempty"`
		RuleName        *string  `json:"rule_name,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"metrics_to_add", "metrics_to_remove", "rule_name"})
	} else {
		return err
	}
	o.MetricsToAdd = all.MetricsToAdd
	o.MetricsToRemove = all.MetricsToRemove
	o.RuleName = all.RuleName

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
