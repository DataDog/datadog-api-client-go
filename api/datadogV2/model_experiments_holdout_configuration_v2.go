// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutConfigurationV2 Writable metric groups and split properties returned when `include=configuration` is requested.
type ExperimentsHoldoutConfigurationV2 struct {
	// Non-decision metric groups configured on the holdout.
	AdditionalMetricGroups []ExperimentsHoldoutMetricGroupV2 `json:"additional_metric_groups,omitempty"`
	// Primary and secondary decision metrics. Omitted when the holdout has no decision metric group.
	DecisionMetrics []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems `json:"decision_metrics,omitempty"`
	// Datadog split-by properties configured on the holdout.
	SplitByProperties []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutConfigurationV2 instantiates a new ExperimentsHoldoutConfigurationV2 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutConfigurationV2() *ExperimentsHoldoutConfigurationV2 {
	this := ExperimentsHoldoutConfigurationV2{}
	return &this
}

// NewExperimentsHoldoutConfigurationV2WithDefaults instantiates a new ExperimentsHoldoutConfigurationV2 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutConfigurationV2WithDefaults() *ExperimentsHoldoutConfigurationV2 {
	this := ExperimentsHoldoutConfigurationV2{}
	return &this
}

// GetAdditionalMetricGroups returns the AdditionalMetricGroups field value if set, zero value otherwise.
func (o *ExperimentsHoldoutConfigurationV2) GetAdditionalMetricGroups() []ExperimentsHoldoutMetricGroupV2 {
	if o == nil || o.AdditionalMetricGroups == nil {
		var ret []ExperimentsHoldoutMetricGroupV2
		return ret
	}
	return o.AdditionalMetricGroups
}

// GetAdditionalMetricGroupsOk returns a tuple with the AdditionalMetricGroups field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutConfigurationV2) GetAdditionalMetricGroupsOk() (*[]ExperimentsHoldoutMetricGroupV2, bool) {
	if o == nil || o.AdditionalMetricGroups == nil {
		return nil, false
	}
	return &o.AdditionalMetricGroups, true
}

// HasAdditionalMetricGroups returns a boolean if a field has been set.
func (o *ExperimentsHoldoutConfigurationV2) HasAdditionalMetricGroups() bool {
	return o != nil && o.AdditionalMetricGroups != nil
}

// SetAdditionalMetricGroups gets a reference to the given []ExperimentsHoldoutMetricGroupV2 and assigns it to the AdditionalMetricGroups field.
func (o *ExperimentsHoldoutConfigurationV2) SetAdditionalMetricGroups(v []ExperimentsHoldoutMetricGroupV2) {
	o.AdditionalMetricGroups = v
}

// GetDecisionMetrics returns the DecisionMetrics field value if set, zero value otherwise.
func (o *ExperimentsHoldoutConfigurationV2) GetDecisionMetrics() []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems {
	if o == nil || o.DecisionMetrics == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems
		return ret
	}
	return o.DecisionMetrics
}

// GetDecisionMetricsOk returns a tuple with the DecisionMetrics field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutConfigurationV2) GetDecisionMetricsOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems, bool) {
	if o == nil || o.DecisionMetrics == nil {
		return nil, false
	}
	return &o.DecisionMetrics, true
}

// HasDecisionMetrics returns a boolean if a field has been set.
func (o *ExperimentsHoldoutConfigurationV2) HasDecisionMetrics() bool {
	return o != nil && o.DecisionMetrics != nil
}

// SetDecisionMetrics gets a reference to the given []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems and assigns it to the DecisionMetrics field.
func (o *ExperimentsHoldoutConfigurationV2) SetDecisionMetrics(v []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems) {
	o.DecisionMetrics = v
}

// GetSplitByProperties returns the SplitByProperties field value if set, zero value otherwise.
func (o *ExperimentsHoldoutConfigurationV2) GetSplitByProperties() []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems {
	if o == nil || o.SplitByProperties == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems
		return ret
	}
	return o.SplitByProperties
}

// GetSplitByPropertiesOk returns a tuple with the SplitByProperties field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutConfigurationV2) GetSplitByPropertiesOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems, bool) {
	if o == nil || o.SplitByProperties == nil {
		return nil, false
	}
	return &o.SplitByProperties, true
}

// HasSplitByProperties returns a boolean if a field has been set.
func (o *ExperimentsHoldoutConfigurationV2) HasSplitByProperties() bool {
	return o != nil && o.SplitByProperties != nil
}

// SetSplitByProperties gets a reference to the given []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems and assigns it to the SplitByProperties field.
func (o *ExperimentsHoldoutConfigurationV2) SetSplitByProperties(v []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems) {
	o.SplitByProperties = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutConfigurationV2) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AdditionalMetricGroups != nil {
		toSerialize["additional_metric_groups"] = o.AdditionalMetricGroups
	}
	if o.DecisionMetrics != nil {
		toSerialize["decision_metrics"] = o.DecisionMetrics
	}
	if o.SplitByProperties != nil {
		toSerialize["split_by_properties"] = o.SplitByProperties
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutConfigurationV2) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AdditionalMetricGroups []ExperimentsHoldoutMetricGroupV2                                          `json:"additional_metric_groups,omitempty"`
		DecisionMetrics        []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems   `json:"decision_metrics,omitempty"`
		SplitByProperties      []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"additional_metric_groups", "decision_metrics", "split_by_properties"})
	} else {
		return err
	}
	o.AdditionalMetricGroups = all.AdditionalMetricGroups
	o.DecisionMetrics = all.DecisionMetrics
	o.SplitByProperties = all.SplitByProperties

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
