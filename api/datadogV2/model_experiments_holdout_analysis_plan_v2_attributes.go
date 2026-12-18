// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutAnalysisPlanV2Attributes Shared statistical analysis settings for both holdout phases.
type ExperimentsHoldoutAnalysisPlanV2Attributes struct {
	// Parameters of the prior distribution to use for Bayesian analysis.
	BayesianPrior *ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior `json:"bayesian_prior,omitempty"`
	// Statistical method used to calculate the experiment results.
	ConfidenceIntervalMethod *ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod `json:"confidence_interval_method,omitempty"`
	// Statistical confidence level, greater than 0.5 and less than 1.
	ConfidenceLevel *float64 `json:"confidence_level,omitempty"`
	// Whether CUPED variance reduction is enabled.
	IsCupedEnabled *bool `json:"is_cuped_enabled,omitempty"`
	// Whether preferential Bonferroni multiple testing correction is enabled.
	IsMultipleTestingCorrectionEnabled *bool `json:"is_multiple_testing_correction_enabled,omitempty"`
	// Weight assigned to the primary metric for preferential Bonferroni correction, greater than 0 and less than 1.
	PreferentialBonferroniPrimaryMetricWeight *float64 `json:"preferential_bonferroni_primary_metric_weight,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutAnalysisPlanV2Attributes instantiates a new ExperimentsHoldoutAnalysisPlanV2Attributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutAnalysisPlanV2Attributes() *ExperimentsHoldoutAnalysisPlanV2Attributes {
	this := ExperimentsHoldoutAnalysisPlanV2Attributes{}
	return &this
}

// NewExperimentsHoldoutAnalysisPlanV2AttributesWithDefaults instantiates a new ExperimentsHoldoutAnalysisPlanV2Attributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutAnalysisPlanV2AttributesWithDefaults() *ExperimentsHoldoutAnalysisPlanV2Attributes {
	this := ExperimentsHoldoutAnalysisPlanV2Attributes{}
	return &this
}

// GetBayesianPrior returns the BayesianPrior field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetBayesianPrior() ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior {
	if o == nil || o.BayesianPrior == nil {
		var ret ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior
		return ret
	}
	return *o.BayesianPrior
}

// GetBayesianPriorOk returns a tuple with the BayesianPrior field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetBayesianPriorOk() (*ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior, bool) {
	if o == nil || o.BayesianPrior == nil {
		return nil, false
	}
	return o.BayesianPrior, true
}

// HasBayesianPrior returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasBayesianPrior() bool {
	return o != nil && o.BayesianPrior != nil
}

// SetBayesianPrior gets a reference to the given ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior and assigns it to the BayesianPrior field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetBayesianPrior(v ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior) {
	o.BayesianPrior = &v
}

// GetConfidenceIntervalMethod returns the ConfidenceIntervalMethod field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetConfidenceIntervalMethod() ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod {
	if o == nil || o.ConfidenceIntervalMethod == nil {
		var ret ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod
		return ret
	}
	return *o.ConfidenceIntervalMethod
}

// GetConfidenceIntervalMethodOk returns a tuple with the ConfidenceIntervalMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetConfidenceIntervalMethodOk() (*ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod, bool) {
	if o == nil || o.ConfidenceIntervalMethod == nil {
		return nil, false
	}
	return o.ConfidenceIntervalMethod, true
}

// HasConfidenceIntervalMethod returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasConfidenceIntervalMethod() bool {
	return o != nil && o.ConfidenceIntervalMethod != nil
}

// SetConfidenceIntervalMethod gets a reference to the given ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod and assigns it to the ConfidenceIntervalMethod field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetConfidenceIntervalMethod(v ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod) {
	o.ConfidenceIntervalMethod = &v
}

// GetConfidenceLevel returns the ConfidenceLevel field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetConfidenceLevel() float64 {
	if o == nil || o.ConfidenceLevel == nil {
		var ret float64
		return ret
	}
	return *o.ConfidenceLevel
}

// GetConfidenceLevelOk returns a tuple with the ConfidenceLevel field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetConfidenceLevelOk() (*float64, bool) {
	if o == nil || o.ConfidenceLevel == nil {
		return nil, false
	}
	return o.ConfidenceLevel, true
}

// HasConfidenceLevel returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasConfidenceLevel() bool {
	return o != nil && o.ConfidenceLevel != nil
}

// SetConfidenceLevel gets a reference to the given float64 and assigns it to the ConfidenceLevel field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetConfidenceLevel(v float64) {
	o.ConfidenceLevel = &v
}

// GetIsCupedEnabled returns the IsCupedEnabled field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetIsCupedEnabled() bool {
	if o == nil || o.IsCupedEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsCupedEnabled
}

// GetIsCupedEnabledOk returns a tuple with the IsCupedEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetIsCupedEnabledOk() (*bool, bool) {
	if o == nil || o.IsCupedEnabled == nil {
		return nil, false
	}
	return o.IsCupedEnabled, true
}

// HasIsCupedEnabled returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasIsCupedEnabled() bool {
	return o != nil && o.IsCupedEnabled != nil
}

// SetIsCupedEnabled gets a reference to the given bool and assigns it to the IsCupedEnabled field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetIsCupedEnabled(v bool) {
	o.IsCupedEnabled = &v
}

// GetIsMultipleTestingCorrectionEnabled returns the IsMultipleTestingCorrectionEnabled field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetIsMultipleTestingCorrectionEnabled() bool {
	if o == nil || o.IsMultipleTestingCorrectionEnabled == nil {
		var ret bool
		return ret
	}
	return *o.IsMultipleTestingCorrectionEnabled
}

// GetIsMultipleTestingCorrectionEnabledOk returns a tuple with the IsMultipleTestingCorrectionEnabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetIsMultipleTestingCorrectionEnabledOk() (*bool, bool) {
	if o == nil || o.IsMultipleTestingCorrectionEnabled == nil {
		return nil, false
	}
	return o.IsMultipleTestingCorrectionEnabled, true
}

// HasIsMultipleTestingCorrectionEnabled returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasIsMultipleTestingCorrectionEnabled() bool {
	return o != nil && o.IsMultipleTestingCorrectionEnabled != nil
}

// SetIsMultipleTestingCorrectionEnabled gets a reference to the given bool and assigns it to the IsMultipleTestingCorrectionEnabled field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetIsMultipleTestingCorrectionEnabled(v bool) {
	o.IsMultipleTestingCorrectionEnabled = &v
}

// GetPreferentialBonferroniPrimaryMetricWeight returns the PreferentialBonferroniPrimaryMetricWeight field value if set, zero value otherwise.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetPreferentialBonferroniPrimaryMetricWeight() float64 {
	if o == nil || o.PreferentialBonferroniPrimaryMetricWeight == nil {
		var ret float64
		return ret
	}
	return *o.PreferentialBonferroniPrimaryMetricWeight
}

// GetPreferentialBonferroniPrimaryMetricWeightOk returns a tuple with the PreferentialBonferroniPrimaryMetricWeight field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) GetPreferentialBonferroniPrimaryMetricWeightOk() (*float64, bool) {
	if o == nil || o.PreferentialBonferroniPrimaryMetricWeight == nil {
		return nil, false
	}
	return o.PreferentialBonferroniPrimaryMetricWeight, true
}

// HasPreferentialBonferroniPrimaryMetricWeight returns a boolean if a field has been set.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) HasPreferentialBonferroniPrimaryMetricWeight() bool {
	return o != nil && o.PreferentialBonferroniPrimaryMetricWeight != nil
}

// SetPreferentialBonferroniPrimaryMetricWeight gets a reference to the given float64 and assigns it to the PreferentialBonferroniPrimaryMetricWeight field.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) SetPreferentialBonferroniPrimaryMetricWeight(v float64) {
	o.PreferentialBonferroniPrimaryMetricWeight = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutAnalysisPlanV2Attributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.BayesianPrior != nil {
		toSerialize["bayesian_prior"] = o.BayesianPrior
	}
	if o.ConfidenceIntervalMethod != nil {
		toSerialize["confidence_interval_method"] = o.ConfidenceIntervalMethod
	}
	if o.ConfidenceLevel != nil {
		toSerialize["confidence_level"] = o.ConfidenceLevel
	}
	if o.IsCupedEnabled != nil {
		toSerialize["is_cuped_enabled"] = o.IsCupedEnabled
	}
	if o.IsMultipleTestingCorrectionEnabled != nil {
		toSerialize["is_multiple_testing_correction_enabled"] = o.IsMultipleTestingCorrectionEnabled
	}
	if o.PreferentialBonferroniPrimaryMetricWeight != nil {
		toSerialize["preferential_bonferroni_primary_metric_weight"] = o.PreferentialBonferroniPrimaryMetricWeight
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutAnalysisPlanV2Attributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		BayesianPrior                             *ExperimentsAnalysisPlanWriteV2RequestDataAttributesBayesianPrior   `json:"bayesian_prior,omitempty"`
		ConfidenceIntervalMethod                  *ExperimentsAnalysisPlanV2DTODataAttributesConfidenceIntervalMethod `json:"confidence_interval_method,omitempty"`
		ConfidenceLevel                           *float64                                                            `json:"confidence_level,omitempty"`
		IsCupedEnabled                            *bool                                                               `json:"is_cuped_enabled,omitempty"`
		IsMultipleTestingCorrectionEnabled        *bool                                                               `json:"is_multiple_testing_correction_enabled,omitempty"`
		PreferentialBonferroniPrimaryMetricWeight *float64                                                            `json:"preferential_bonferroni_primary_metric_weight,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"bayesian_prior", "confidence_interval_method", "confidence_level", "is_cuped_enabled", "is_multiple_testing_correction_enabled", "preferential_bonferroni_primary_metric_weight"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.BayesianPrior != nil && all.BayesianPrior.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.BayesianPrior = all.BayesianPrior
	if all.ConfidenceIntervalMethod != nil && !all.ConfidenceIntervalMethod.IsValid() {
		hasInvalidField = true
	} else {
		o.ConfidenceIntervalMethod = all.ConfidenceIntervalMethod
	}
	o.ConfidenceLevel = all.ConfidenceLevel
	o.IsCupedEnabled = all.IsCupedEnabled
	o.IsMultipleTestingCorrectionEnabled = all.IsMultipleTestingCorrectionEnabled
	o.PreferentialBonferroniPrimaryMetricWeight = all.PreferentialBonferroniPrimaryMetricWeight

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
