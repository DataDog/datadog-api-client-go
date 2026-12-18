// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsCreateExternalHoldoutV2RequestAttributes Attributes for creating an external holdout served by your own flagging system.
type ExperimentsCreateExternalHoldoutV2RequestAttributes struct {
	// End of the holdout analysis window (RFC 3339). Must be after `analysis_start`.
	AnalysisEnd time.Time `json:"analysis_end"`
	// Shared statistical analysis settings for both holdout phases.
	AnalysisPlan *ExperimentsHoldoutAnalysisPlanV2Attributes `json:"analysis_plan,omitempty"`
	// Start of the holdout analysis window (RFC 3339). Must be at or after `experiment_inclusion_end`.
	AnalysisStart time.Time `json:"analysis_start"`
	// Optional experiment UUIDs to seed on this `EXTERNAL` holdout.
	CoveredExperimentIds []uuid.UUID `json:"covered_experiment_ids,omitempty"`
	// Primary and secondary decision metrics. Exactly one entry must have `is_primary` set to `true`.
	DecisionMetrics []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems `json:"decision_metrics"`
	// End of the experiment inclusion window (RFC 3339). Must be after `experiment_inclusion_start`.
	ExperimentInclusionEnd time.Time `json:"experiment_inclusion_end"`
	// Start of the experiment inclusion window (RFC 3339). May be in the past for an `EXTERNAL` holdout.
	ExperimentInclusionStart time.Time `json:"experiment_inclusion_start"`
	// Exposure SQL model UUID that provides holdout exposures.
	ExposureSqlModelId uuid.UUID `json:"exposure_sql_model_id"`
	// Holdout key logged in the exposure SQL model.
	Key string `json:"key"`
	// Display name of the holdout.
	Name string `json:"name"`
	// Split properties for warehouse-backed holdouts. If provided, the list must be empty.
	SplitByProperties []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
	// Fraction of traffic in the status quo variant of an `EXTERNAL` holdout. Must be greater than 0 and less than 1.
	StatusQuoWeight float64 `json:"status_quo_weight"`
	// UUID of the holdout's subject type.
	SubjectTypeId uuid.UUID `json:"subject_type_id"`
	// Fraction of eligible subjects enrolled in the holdout, greater than 0 and at most 1.
	TrafficAllocation float64 `json:"traffic_allocation"`
	// Set to `false` when your own flagging system serves traffic and Datadog only analyzes exposures.
	UsesDatadogFeatureFlags bool `json:"uses_datadog_feature_flags"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewExperimentsCreateExternalHoldoutV2RequestAttributes instantiates a new ExperimentsCreateExternalHoldoutV2RequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsCreateExternalHoldoutV2RequestAttributes(analysisEnd time.Time, analysisStart time.Time, decisionMetrics []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems, experimentInclusionEnd time.Time, experimentInclusionStart time.Time, exposureSqlModelId uuid.UUID, key string, name string, statusQuoWeight float64, subjectTypeId uuid.UUID, trafficAllocation float64, usesDatadogFeatureFlags bool) *ExperimentsCreateExternalHoldoutV2RequestAttributes {
	this := ExperimentsCreateExternalHoldoutV2RequestAttributes{}
	this.AnalysisEnd = analysisEnd
	this.AnalysisStart = analysisStart
	this.DecisionMetrics = decisionMetrics
	this.ExperimentInclusionEnd = experimentInclusionEnd
	this.ExperimentInclusionStart = experimentInclusionStart
	this.ExposureSqlModelId = exposureSqlModelId
	this.Key = key
	this.Name = name
	this.StatusQuoWeight = statusQuoWeight
	this.SubjectTypeId = subjectTypeId
	this.TrafficAllocation = trafficAllocation
	this.UsesDatadogFeatureFlags = usesDatadogFeatureFlags
	return &this
}

// NewExperimentsCreateExternalHoldoutV2RequestAttributesWithDefaults instantiates a new ExperimentsCreateExternalHoldoutV2RequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsCreateExternalHoldoutV2RequestAttributesWithDefaults() *ExperimentsCreateExternalHoldoutV2RequestAttributes {
	this := ExperimentsCreateExternalHoldoutV2RequestAttributes{}
	return &this
}

// GetAnalysisEnd returns the AnalysisEnd field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisEnd() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.AnalysisEnd
}

// GetAnalysisEndOk returns a tuple with the AnalysisEnd field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisEndOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AnalysisEnd, true
}

// SetAnalysisEnd sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetAnalysisEnd(v time.Time) {
	o.AnalysisEnd = v
}

// GetAnalysisPlan returns the AnalysisPlan field value if set, zero value otherwise.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisPlan() ExperimentsHoldoutAnalysisPlanV2Attributes {
	if o == nil || o.AnalysisPlan == nil {
		var ret ExperimentsHoldoutAnalysisPlanV2Attributes
		return ret
	}
	return *o.AnalysisPlan
}

// GetAnalysisPlanOk returns a tuple with the AnalysisPlan field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisPlanOk() (*ExperimentsHoldoutAnalysisPlanV2Attributes, bool) {
	if o == nil || o.AnalysisPlan == nil {
		return nil, false
	}
	return o.AnalysisPlan, true
}

// HasAnalysisPlan returns a boolean if a field has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) HasAnalysisPlan() bool {
	return o != nil && o.AnalysisPlan != nil
}

// SetAnalysisPlan gets a reference to the given ExperimentsHoldoutAnalysisPlanV2Attributes and assigns it to the AnalysisPlan field.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetAnalysisPlan(v ExperimentsHoldoutAnalysisPlanV2Attributes) {
	o.AnalysisPlan = &v
}

// GetAnalysisStart returns the AnalysisStart field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisStart() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.AnalysisStart
}

// GetAnalysisStartOk returns a tuple with the AnalysisStart field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetAnalysisStartOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AnalysisStart, true
}

// SetAnalysisStart sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetAnalysisStart(v time.Time) {
	o.AnalysisStart = v
}

// GetCoveredExperimentIds returns the CoveredExperimentIds field value if set, zero value otherwise.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetCoveredExperimentIds() []uuid.UUID {
	if o == nil || o.CoveredExperimentIds == nil {
		var ret []uuid.UUID
		return ret
	}
	return o.CoveredExperimentIds
}

// GetCoveredExperimentIdsOk returns a tuple with the CoveredExperimentIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetCoveredExperimentIdsOk() (*[]uuid.UUID, bool) {
	if o == nil || o.CoveredExperimentIds == nil {
		return nil, false
	}
	return &o.CoveredExperimentIds, true
}

// HasCoveredExperimentIds returns a boolean if a field has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) HasCoveredExperimentIds() bool {
	return o != nil && o.CoveredExperimentIds != nil
}

// SetCoveredExperimentIds gets a reference to the given []uuid.UUID and assigns it to the CoveredExperimentIds field.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetCoveredExperimentIds(v []uuid.UUID) {
	o.CoveredExperimentIds = v
}

// GetDecisionMetrics returns the DecisionMetrics field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetDecisionMetrics() []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems {
	if o == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems
		return ret
	}
	return o.DecisionMetrics
}

// GetDecisionMetricsOk returns a tuple with the DecisionMetrics field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetDecisionMetricsOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DecisionMetrics, true
}

// SetDecisionMetrics sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetDecisionMetrics(v []ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems) {
	o.DecisionMetrics = v
}

// GetExperimentInclusionEnd returns the ExperimentInclusionEnd field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExperimentInclusionEnd() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ExperimentInclusionEnd
}

// GetExperimentInclusionEndOk returns a tuple with the ExperimentInclusionEnd field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExperimentInclusionEndOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExperimentInclusionEnd, true
}

// SetExperimentInclusionEnd sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetExperimentInclusionEnd(v time.Time) {
	o.ExperimentInclusionEnd = v
}

// GetExperimentInclusionStart returns the ExperimentInclusionStart field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExperimentInclusionStart() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ExperimentInclusionStart
}

// GetExperimentInclusionStartOk returns a tuple with the ExperimentInclusionStart field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExperimentInclusionStartOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExperimentInclusionStart, true
}

// SetExperimentInclusionStart sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetExperimentInclusionStart(v time.Time) {
	o.ExperimentInclusionStart = v
}

// GetExposureSqlModelId returns the ExposureSqlModelId field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExposureSqlModelId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.ExposureSqlModelId
}

// GetExposureSqlModelIdOk returns a tuple with the ExposureSqlModelId field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetExposureSqlModelIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ExposureSqlModelId, true
}

// SetExposureSqlModelId sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetExposureSqlModelId(v uuid.UUID) {
	o.ExposureSqlModelId = v
}

// GetKey returns the Key field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Key
}

// GetKeyOk returns a tuple with the Key field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Key, true
}

// SetKey sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetKey(v string) {
	o.Key = v
}

// GetName returns the Name field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetName(v string) {
	o.Name = v
}

// GetSplitByProperties returns the SplitByProperties field value if set, zero value otherwise.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetSplitByProperties() []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems {
	if o == nil || o.SplitByProperties == nil {
		var ret []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems
		return ret
	}
	return o.SplitByProperties
}

// GetSplitByPropertiesOk returns a tuple with the SplitByProperties field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetSplitByPropertiesOk() (*[]ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems, bool) {
	if o == nil || o.SplitByProperties == nil {
		return nil, false
	}
	return &o.SplitByProperties, true
}

// HasSplitByProperties returns a boolean if a field has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) HasSplitByProperties() bool {
	return o != nil && o.SplitByProperties != nil
}

// SetSplitByProperties gets a reference to the given []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems and assigns it to the SplitByProperties field.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetSplitByProperties(v []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems) {
	o.SplitByProperties = v
}

// GetStatusQuoWeight returns the StatusQuoWeight field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetStatusQuoWeight() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.StatusQuoWeight
}

// GetStatusQuoWeightOk returns a tuple with the StatusQuoWeight field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetStatusQuoWeightOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StatusQuoWeight, true
}

// SetStatusQuoWeight sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetStatusQuoWeight(v float64) {
	o.StatusQuoWeight = v
}

// GetSubjectTypeId returns the SubjectTypeId field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetSubjectTypeId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.SubjectTypeId
}

// GetSubjectTypeIdOk returns a tuple with the SubjectTypeId field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetSubjectTypeIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SubjectTypeId, true
}

// SetSubjectTypeId sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetSubjectTypeId(v uuid.UUID) {
	o.SubjectTypeId = v
}

// GetTrafficAllocation returns the TrafficAllocation field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetTrafficAllocation() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.TrafficAllocation
}

// GetTrafficAllocationOk returns a tuple with the TrafficAllocation field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetTrafficAllocationOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TrafficAllocation, true
}

// SetTrafficAllocation sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetTrafficAllocation(v float64) {
	o.TrafficAllocation = v
}

// GetUsesDatadogFeatureFlags returns the UsesDatadogFeatureFlags field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetUsesDatadogFeatureFlags() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.UsesDatadogFeatureFlags
}

// GetUsesDatadogFeatureFlagsOk returns a tuple with the UsesDatadogFeatureFlags field value
// and a boolean to check if the value has been set.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) GetUsesDatadogFeatureFlagsOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UsesDatadogFeatureFlags, true
}

// SetUsesDatadogFeatureFlags sets field value.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) SetUsesDatadogFeatureFlags(v bool) {
	o.UsesDatadogFeatureFlags = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsCreateExternalHoldoutV2RequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AnalysisEnd.Nanosecond() == 0 {
		toSerialize["analysis_end"] = o.AnalysisEnd.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["analysis_end"] = o.AnalysisEnd.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.AnalysisPlan != nil {
		toSerialize["analysis_plan"] = o.AnalysisPlan
	}
	if o.AnalysisStart.Nanosecond() == 0 {
		toSerialize["analysis_start"] = o.AnalysisStart.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["analysis_start"] = o.AnalysisStart.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.CoveredExperimentIds != nil {
		toSerialize["covered_experiment_ids"] = o.CoveredExperimentIds
	}
	toSerialize["decision_metrics"] = o.DecisionMetrics
	if o.ExperimentInclusionEnd.Nanosecond() == 0 {
		toSerialize["experiment_inclusion_end"] = o.ExperimentInclusionEnd.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["experiment_inclusion_end"] = o.ExperimentInclusionEnd.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.ExperimentInclusionStart.Nanosecond() == 0 {
		toSerialize["experiment_inclusion_start"] = o.ExperimentInclusionStart.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["experiment_inclusion_start"] = o.ExperimentInclusionStart.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["exposure_sql_model_id"] = o.ExposureSqlModelId
	toSerialize["key"] = o.Key
	toSerialize["name"] = o.Name
	if o.SplitByProperties != nil {
		toSerialize["split_by_properties"] = o.SplitByProperties
	}
	toSerialize["status_quo_weight"] = o.StatusQuoWeight
	toSerialize["subject_type_id"] = o.SubjectTypeId
	toSerialize["traffic_allocation"] = o.TrafficAllocation
	toSerialize["uses_datadog_feature_flags"] = o.UsesDatadogFeatureFlags
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsCreateExternalHoldoutV2RequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AnalysisEnd              *time.Time                                                                 `json:"analysis_end"`
		AnalysisPlan             *ExperimentsHoldoutAnalysisPlanV2Attributes                                `json:"analysis_plan,omitempty"`
		AnalysisStart            *time.Time                                                                 `json:"analysis_start"`
		CoveredExperimentIds     []uuid.UUID                                                                `json:"covered_experiment_ids,omitempty"`
		DecisionMetrics          *[]ExperimentsCreateExperimentV2RequestDataAttributesDecisionMetricsItems  `json:"decision_metrics"`
		ExperimentInclusionEnd   *time.Time                                                                 `json:"experiment_inclusion_end"`
		ExperimentInclusionStart *time.Time                                                                 `json:"experiment_inclusion_start"`
		ExposureSqlModelId       *uuid.UUID                                                                 `json:"exposure_sql_model_id"`
		Key                      *string                                                                    `json:"key"`
		Name                     *string                                                                    `json:"name"`
		SplitByProperties        []ExperimentsCreateExperimentV2RequestDataAttributesSplitByPropertiesItems `json:"split_by_properties,omitempty"`
		StatusQuoWeight          *float64                                                                   `json:"status_quo_weight"`
		SubjectTypeId            *uuid.UUID                                                                 `json:"subject_type_id"`
		TrafficAllocation        *float64                                                                   `json:"traffic_allocation"`
		UsesDatadogFeatureFlags  *bool                                                                      `json:"uses_datadog_feature_flags"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AnalysisEnd == nil {
		return fmt.Errorf("required field analysis_end missing")
	}
	if all.AnalysisStart == nil {
		return fmt.Errorf("required field analysis_start missing")
	}
	if all.DecisionMetrics == nil {
		return fmt.Errorf("required field decision_metrics missing")
	}
	if all.ExperimentInclusionEnd == nil {
		return fmt.Errorf("required field experiment_inclusion_end missing")
	}
	if all.ExperimentInclusionStart == nil {
		return fmt.Errorf("required field experiment_inclusion_start missing")
	}
	if all.ExposureSqlModelId == nil {
		return fmt.Errorf("required field exposure_sql_model_id missing")
	}
	if all.Key == nil {
		return fmt.Errorf("required field key missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.StatusQuoWeight == nil {
		return fmt.Errorf("required field status_quo_weight missing")
	}
	if all.SubjectTypeId == nil {
		return fmt.Errorf("required field subject_type_id missing")
	}
	if all.TrafficAllocation == nil {
		return fmt.Errorf("required field traffic_allocation missing")
	}
	if all.UsesDatadogFeatureFlags == nil {
		return fmt.Errorf("required field uses_datadog_feature_flags missing")
	}

	hasInvalidField := false
	o.AnalysisEnd = *all.AnalysisEnd
	if all.AnalysisPlan != nil && all.AnalysisPlan.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.AnalysisPlan = all.AnalysisPlan
	o.AnalysisStart = *all.AnalysisStart
	o.CoveredExperimentIds = all.CoveredExperimentIds
	o.DecisionMetrics = *all.DecisionMetrics
	o.ExperimentInclusionEnd = *all.ExperimentInclusionEnd
	o.ExperimentInclusionStart = *all.ExperimentInclusionStart
	o.ExposureSqlModelId = *all.ExposureSqlModelId
	o.Key = *all.Key
	o.Name = *all.Name
	o.SplitByProperties = all.SplitByProperties
	o.StatusQuoWeight = *all.StatusQuoWeight
	o.SubjectTypeId = *all.SubjectTypeId
	o.TrafficAllocation = *all.TrafficAllocation
	o.UsesDatadogFeatureFlags = *all.UsesDatadogFeatureFlags

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
