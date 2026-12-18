// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsUpdateHoldoutV2RequestDataAttributes Fields to update on a holdout. Omitted fields do not change; supplied lists replace their contents.
type ExperimentsUpdateHoldoutV2RequestDataAttributes struct {
	// Non-decision metric groups to set on the holdout.
	AdditionalMetricGroups []ExperimentsHoldoutMetricGroupV2 `json:"additional_metric_groups,omitempty"`
	// Primary and secondary decision metrics. Exactly one entry must have `is_primary` set to `true`.
	DecisionMetrics []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems `json:"decision_metrics,omitempty"`
	// Display name of the holdout.
	Name *string `json:"name,omitempty"`
	// Datadog split-by properties. Omit or supply an empty list for warehouse-backed holdouts.
	SplitByProperties []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsUpdateHoldoutV2RequestDataAttributes instantiates a new ExperimentsUpdateHoldoutV2RequestDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsUpdateHoldoutV2RequestDataAttributes() *ExperimentsUpdateHoldoutV2RequestDataAttributes {
	this := ExperimentsUpdateHoldoutV2RequestDataAttributes{}
	return &this
}

// NewExperimentsUpdateHoldoutV2RequestDataAttributesWithDefaults instantiates a new ExperimentsUpdateHoldoutV2RequestDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsUpdateHoldoutV2RequestDataAttributesWithDefaults() *ExperimentsUpdateHoldoutV2RequestDataAttributes {
	this := ExperimentsUpdateHoldoutV2RequestDataAttributes{}
	return &this
}

// GetAdditionalMetricGroups returns the AdditionalMetricGroups field value if set, zero value otherwise.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetAdditionalMetricGroups() []ExperimentsHoldoutMetricGroupV2 {
	if o == nil || o.AdditionalMetricGroups == nil {
		var ret []ExperimentsHoldoutMetricGroupV2
		return ret
	}
	return o.AdditionalMetricGroups
}

// GetAdditionalMetricGroupsOk returns a tuple with the AdditionalMetricGroups field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetAdditionalMetricGroupsOk() (*[]ExperimentsHoldoutMetricGroupV2, bool) {
	if o == nil || o.AdditionalMetricGroups == nil {
		return nil, false
	}
	return &o.AdditionalMetricGroups, true
}

// HasAdditionalMetricGroups returns a boolean if a field has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) HasAdditionalMetricGroups() bool {
	return o != nil && o.AdditionalMetricGroups != nil
}

// SetAdditionalMetricGroups gets a reference to the given []ExperimentsHoldoutMetricGroupV2 and assigns it to the AdditionalMetricGroups field.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) SetAdditionalMetricGroups(v []ExperimentsHoldoutMetricGroupV2) {
	o.AdditionalMetricGroups = v
}

// GetDecisionMetrics returns the DecisionMetrics field value if set, zero value otherwise.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetDecisionMetrics() []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems {
	if o == nil || o.DecisionMetrics == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems
		return ret
	}
	return o.DecisionMetrics
}

// GetDecisionMetricsOk returns a tuple with the DecisionMetrics field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetDecisionMetricsOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems, bool) {
	if o == nil || o.DecisionMetrics == nil {
		return nil, false
	}
	return &o.DecisionMetrics, true
}

// HasDecisionMetrics returns a boolean if a field has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) HasDecisionMetrics() bool {
	return o != nil && o.DecisionMetrics != nil
}

// SetDecisionMetrics gets a reference to the given []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems and assigns it to the DecisionMetrics field.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) SetDecisionMetrics(v []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems) {
	o.DecisionMetrics = v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) SetName(v string) {
	o.Name = &v
}

// GetSplitByProperties returns the SplitByProperties field value if set, zero value otherwise.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetSplitByProperties() []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems {
	if o == nil || o.SplitByProperties == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems
		return ret
	}
	return o.SplitByProperties
}

// GetSplitByPropertiesOk returns a tuple with the SplitByProperties field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) GetSplitByPropertiesOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems, bool) {
	if o == nil || o.SplitByProperties == nil {
		return nil, false
	}
	return &o.SplitByProperties, true
}

// HasSplitByProperties returns a boolean if a field has been set.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) HasSplitByProperties() bool {
	return o != nil && o.SplitByProperties != nil
}

// SetSplitByProperties gets a reference to the given []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems and assigns it to the SplitByProperties field.
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) SetSplitByProperties(v []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems) {
	o.SplitByProperties = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsUpdateHoldoutV2RequestDataAttributes) MarshalJSON() ([]byte, error) {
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
	if o.Name != nil {
		toSerialize["name"] = o.Name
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
func (o *ExperimentsUpdateHoldoutV2RequestDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AdditionalMetricGroups []ExperimentsHoldoutMetricGroupV2                                          `json:"additional_metric_groups,omitempty"`
		DecisionMetrics        []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems   `json:"decision_metrics,omitempty"`
		Name                   *string                                                                    `json:"name,omitempty"`
		SplitByProperties      []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"additional_metric_groups", "decision_metrics", "name", "split_by_properties"})
	} else {
		return err
	}
	o.AdditionalMetricGroups = all.AdditionalMetricGroups
	o.DecisionMetrics = all.DecisionMetrics
	o.Name = all.Name
	o.SplitByProperties = all.SplitByProperties

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
