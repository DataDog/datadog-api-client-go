// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsHoldoutV2DTODataAttributes Attributes of a holdout record.
type ExperimentsHoldoutV2DTODataAttributes struct {
	// End of the holdout analysis window.
	AnalysisEnd *time.Time `json:"analysis_end,omitempty"`
	// Start of the holdout analysis window.
	AnalysisStart *time.Time `json:"analysis_start,omitempty"`
	// Writable metric groups and split properties returned when `include=configuration` is requested.
	Configuration *ExperimentsHoldoutConfigurationV2 `json:"configuration,omitempty"`
	// End of the experiment inclusion window.
	ExperimentInclusionEnd *time.Time `json:"experiment_inclusion_end,omitempty"`
	// Start of the experiment inclusion window.
	ExperimentInclusionStart *time.Time `json:"experiment_inclusion_start,omitempty"`
	// Exposure SQL model UUID for warehouse-backed holdouts. Null for Datadog-logged holdouts.
	ExposureSqlModelId datadog.NullableUUID `json:"exposure_sql_model_id,omitempty"`
	// How Datadog serves a MANAGED holdout. GLOBAL holdouts apply to every eligible experiment of a subject type. SELECTIVE holdouts apply only to the experiments attached to them. Null for EXTERNAL holdouts.
	HoldoutType NullableExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType `json:"holdout_type,omitempty"`
	// Unique key of the holdout.
	Key *string `json:"key,omitempty"`
	// Display name of the holdout.
	Name *string `json:"name,omitempty"`
	// Lifecycle phase of the holdout.
	State *ExperimentsHoldoutV2DTODataAttributesState `json:"state,omitempty"`
	// Read-only after creation. Fraction of traffic in the status quo variant of an `EXTERNAL` holdout. Returned only when `include=configuration` is requested.
	StatusQuoWeight *float64 `json:"status_quo_weight,omitempty"`
	// UUID of the holdout's subject type.
	SubjectTypeId *uuid.UUID `json:"subject_type_id,omitempty"`
	// Fraction of eligible subjects enrolled in the holdout, from 0 to 1.
	TrafficAllocation *float64 `json:"traffic_allocation,omitempty"`
	// Whether Datadog serves this holdout through its feature flags. When false, your flagging system serves the holdout and Datadog analyzes its exposures.
	UsesDatadogFeatureFlags *bool `json:"uses_datadog_feature_flags,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewExperimentsHoldoutV2DTODataAttributes instantiates a new ExperimentsHoldoutV2DTODataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewExperimentsHoldoutV2DTODataAttributes() *ExperimentsHoldoutV2DTODataAttributes {
	this := ExperimentsHoldoutV2DTODataAttributes{}
	return &this
}

// NewExperimentsHoldoutV2DTODataAttributesWithDefaults instantiates a new ExperimentsHoldoutV2DTODataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewExperimentsHoldoutV2DTODataAttributesWithDefaults() *ExperimentsHoldoutV2DTODataAttributes {
	this := ExperimentsHoldoutV2DTODataAttributes{}
	return &this
}

// GetAnalysisEnd returns the AnalysisEnd field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetAnalysisEnd() time.Time {
	if o == nil || o.AnalysisEnd == nil {
		var ret time.Time
		return ret
	}
	return *o.AnalysisEnd
}

// GetAnalysisEndOk returns a tuple with the AnalysisEnd field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetAnalysisEndOk() (*time.Time, bool) {
	if o == nil || o.AnalysisEnd == nil {
		return nil, false
	}
	return o.AnalysisEnd, true
}

// HasAnalysisEnd returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasAnalysisEnd() bool {
	return o != nil && o.AnalysisEnd != nil
}

// SetAnalysisEnd gets a reference to the given time.Time and assigns it to the AnalysisEnd field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetAnalysisEnd(v time.Time) {
	o.AnalysisEnd = &v
}

// GetAnalysisStart returns the AnalysisStart field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetAnalysisStart() time.Time {
	if o == nil || o.AnalysisStart == nil {
		var ret time.Time
		return ret
	}
	return *o.AnalysisStart
}

// GetAnalysisStartOk returns a tuple with the AnalysisStart field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetAnalysisStartOk() (*time.Time, bool) {
	if o == nil || o.AnalysisStart == nil {
		return nil, false
	}
	return o.AnalysisStart, true
}

// HasAnalysisStart returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasAnalysisStart() bool {
	return o != nil && o.AnalysisStart != nil
}

// SetAnalysisStart gets a reference to the given time.Time and assigns it to the AnalysisStart field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetAnalysisStart(v time.Time) {
	o.AnalysisStart = &v
}

// GetConfiguration returns the Configuration field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetConfiguration() ExperimentsHoldoutConfigurationV2 {
	if o == nil || o.Configuration == nil {
		var ret ExperimentsHoldoutConfigurationV2
		return ret
	}
	return *o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetConfigurationOk() (*ExperimentsHoldoutConfigurationV2, bool) {
	if o == nil || o.Configuration == nil {
		return nil, false
	}
	return o.Configuration, true
}

// HasConfiguration returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasConfiguration() bool {
	return o != nil && o.Configuration != nil
}

// SetConfiguration gets a reference to the given ExperimentsHoldoutConfigurationV2 and assigns it to the Configuration field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetConfiguration(v ExperimentsHoldoutConfigurationV2) {
	o.Configuration = &v
}

// GetExperimentInclusionEnd returns the ExperimentInclusionEnd field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExperimentInclusionEnd() time.Time {
	if o == nil || o.ExperimentInclusionEnd == nil {
		var ret time.Time
		return ret
	}
	return *o.ExperimentInclusionEnd
}

// GetExperimentInclusionEndOk returns a tuple with the ExperimentInclusionEnd field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExperimentInclusionEndOk() (*time.Time, bool) {
	if o == nil || o.ExperimentInclusionEnd == nil {
		return nil, false
	}
	return o.ExperimentInclusionEnd, true
}

// HasExperimentInclusionEnd returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasExperimentInclusionEnd() bool {
	return o != nil && o.ExperimentInclusionEnd != nil
}

// SetExperimentInclusionEnd gets a reference to the given time.Time and assigns it to the ExperimentInclusionEnd field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetExperimentInclusionEnd(v time.Time) {
	o.ExperimentInclusionEnd = &v
}

// GetExperimentInclusionStart returns the ExperimentInclusionStart field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExperimentInclusionStart() time.Time {
	if o == nil || o.ExperimentInclusionStart == nil {
		var ret time.Time
		return ret
	}
	return *o.ExperimentInclusionStart
}

// GetExperimentInclusionStartOk returns a tuple with the ExperimentInclusionStart field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExperimentInclusionStartOk() (*time.Time, bool) {
	if o == nil || o.ExperimentInclusionStart == nil {
		return nil, false
	}
	return o.ExperimentInclusionStart, true
}

// HasExperimentInclusionStart returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasExperimentInclusionStart() bool {
	return o != nil && o.ExperimentInclusionStart != nil
}

// SetExperimentInclusionStart gets a reference to the given time.Time and assigns it to the ExperimentInclusionStart field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetExperimentInclusionStart(v time.Time) {
	o.ExperimentInclusionStart = &v
}

// GetExposureSqlModelId returns the ExposureSqlModelId field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExposureSqlModelId() uuid.UUID {
	if o == nil || o.ExposureSqlModelId.Get() == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.ExposureSqlModelId.Get()
}

// GetExposureSqlModelIdOk returns a tuple with the ExposureSqlModelId field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetExposureSqlModelIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return o.ExposureSqlModelId.Get(), o.ExposureSqlModelId.IsSet()
}

// HasExposureSqlModelId returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasExposureSqlModelId() bool {
	return o != nil && o.ExposureSqlModelId.IsSet()
}

// SetExposureSqlModelId gets a reference to the given datadog.NullableUUID and assigns it to the ExposureSqlModelId field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetExposureSqlModelId(v uuid.UUID) {
	o.ExposureSqlModelId.Set(&v)
}

// SetExposureSqlModelIdNil sets the value for ExposureSqlModelId to be an explicit nil.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetExposureSqlModelIdNil() {
	o.ExposureSqlModelId.Set(nil)
}

// UnsetExposureSqlModelId ensures that no value is present for ExposureSqlModelId, not even an explicit nil.
func (o *ExperimentsHoldoutV2DTODataAttributes) UnsetExposureSqlModelId() {
	o.ExposureSqlModelId.Unset()
}

// GetHoldoutType returns the HoldoutType field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *ExperimentsHoldoutV2DTODataAttributes) GetHoldoutType() ExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType {
	if o == nil || o.HoldoutType.Get() == nil {
		var ret ExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType
		return ret
	}
	return *o.HoldoutType.Get()
}

// GetHoldoutTypeOk returns a tuple with the HoldoutType field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetHoldoutTypeOk() (*ExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType, bool) {
	if o == nil {
		return nil, false
	}
	return o.HoldoutType.Get(), o.HoldoutType.IsSet()
}

// HasHoldoutType returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasHoldoutType() bool {
	return o != nil && o.HoldoutType.IsSet()
}

// SetHoldoutType gets a reference to the given NullableExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType and assigns it to the HoldoutType field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetHoldoutType(v ExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType) {
	o.HoldoutType.Set(&v)
}

// SetHoldoutTypeNil sets the value for HoldoutType to be an explicit nil.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetHoldoutTypeNil() {
	o.HoldoutType.Set(nil)
}

// UnsetHoldoutType ensures that no value is present for HoldoutType, not even an explicit nil.
func (o *ExperimentsHoldoutV2DTODataAttributes) UnsetHoldoutType() {
	o.HoldoutType.Unset()
}

// GetKey returns the Key field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetKey() string {
	if o == nil || o.Key == nil {
		var ret string
		return ret
	}
	return *o.Key
}

// GetKeyOk returns a tuple with the Key field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetKeyOk() (*string, bool) {
	if o == nil || o.Key == nil {
		return nil, false
	}
	return o.Key, true
}

// HasKey returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasKey() bool {
	return o != nil && o.Key != nil
}

// SetKey gets a reference to the given string and assigns it to the Key field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetKey(v string) {
	o.Key = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetName(v string) {
	o.Name = &v
}

// GetState returns the State field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetState() ExperimentsHoldoutV2DTODataAttributesState {
	if o == nil || o.State == nil {
		var ret ExperimentsHoldoutV2DTODataAttributesState
		return ret
	}
	return *o.State
}

// GetStateOk returns a tuple with the State field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetStateOk() (*ExperimentsHoldoutV2DTODataAttributesState, bool) {
	if o == nil || o.State == nil {
		return nil, false
	}
	return o.State, true
}

// HasState returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasState() bool {
	return o != nil && o.State != nil
}

// SetState gets a reference to the given ExperimentsHoldoutV2DTODataAttributesState and assigns it to the State field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetState(v ExperimentsHoldoutV2DTODataAttributesState) {
	o.State = &v
}

// GetStatusQuoWeight returns the StatusQuoWeight field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetStatusQuoWeight() float64 {
	if o == nil || o.StatusQuoWeight == nil {
		var ret float64
		return ret
	}
	return *o.StatusQuoWeight
}

// GetStatusQuoWeightOk returns a tuple with the StatusQuoWeight field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetStatusQuoWeightOk() (*float64, bool) {
	if o == nil || o.StatusQuoWeight == nil {
		return nil, false
	}
	return o.StatusQuoWeight, true
}

// HasStatusQuoWeight returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasStatusQuoWeight() bool {
	return o != nil && o.StatusQuoWeight != nil
}

// SetStatusQuoWeight gets a reference to the given float64 and assigns it to the StatusQuoWeight field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetStatusQuoWeight(v float64) {
	o.StatusQuoWeight = &v
}

// GetSubjectTypeId returns the SubjectTypeId field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetSubjectTypeId() uuid.UUID {
	if o == nil || o.SubjectTypeId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.SubjectTypeId
}

// GetSubjectTypeIdOk returns a tuple with the SubjectTypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetSubjectTypeIdOk() (*uuid.UUID, bool) {
	if o == nil || o.SubjectTypeId == nil {
		return nil, false
	}
	return o.SubjectTypeId, true
}

// HasSubjectTypeId returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasSubjectTypeId() bool {
	return o != nil && o.SubjectTypeId != nil
}

// SetSubjectTypeId gets a reference to the given uuid.UUID and assigns it to the SubjectTypeId field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetSubjectTypeId(v uuid.UUID) {
	o.SubjectTypeId = &v
}

// GetTrafficAllocation returns the TrafficAllocation field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetTrafficAllocation() float64 {
	if o == nil || o.TrafficAllocation == nil {
		var ret float64
		return ret
	}
	return *o.TrafficAllocation
}

// GetTrafficAllocationOk returns a tuple with the TrafficAllocation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetTrafficAllocationOk() (*float64, bool) {
	if o == nil || o.TrafficAllocation == nil {
		return nil, false
	}
	return o.TrafficAllocation, true
}

// HasTrafficAllocation returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasTrafficAllocation() bool {
	return o != nil && o.TrafficAllocation != nil
}

// SetTrafficAllocation gets a reference to the given float64 and assigns it to the TrafficAllocation field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetTrafficAllocation(v float64) {
	o.TrafficAllocation = &v
}

// GetUsesDatadogFeatureFlags returns the UsesDatadogFeatureFlags field value if set, zero value otherwise.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetUsesDatadogFeatureFlags() bool {
	if o == nil || o.UsesDatadogFeatureFlags == nil {
		var ret bool
		return ret
	}
	return *o.UsesDatadogFeatureFlags
}

// GetUsesDatadogFeatureFlagsOk returns a tuple with the UsesDatadogFeatureFlags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) GetUsesDatadogFeatureFlagsOk() (*bool, bool) {
	if o == nil || o.UsesDatadogFeatureFlags == nil {
		return nil, false
	}
	return o.UsesDatadogFeatureFlags, true
}

// HasUsesDatadogFeatureFlags returns a boolean if a field has been set.
func (o *ExperimentsHoldoutV2DTODataAttributes) HasUsesDatadogFeatureFlags() bool {
	return o != nil && o.UsesDatadogFeatureFlags != nil
}

// SetUsesDatadogFeatureFlags gets a reference to the given bool and assigns it to the UsesDatadogFeatureFlags field.
func (o *ExperimentsHoldoutV2DTODataAttributes) SetUsesDatadogFeatureFlags(v bool) {
	o.UsesDatadogFeatureFlags = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ExperimentsHoldoutV2DTODataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AnalysisEnd != nil {
		if o.AnalysisEnd.Nanosecond() == 0 {
			toSerialize["analysis_end"] = o.AnalysisEnd.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["analysis_end"] = o.AnalysisEnd.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.AnalysisStart != nil {
		if o.AnalysisStart.Nanosecond() == 0 {
			toSerialize["analysis_start"] = o.AnalysisStart.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["analysis_start"] = o.AnalysisStart.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Configuration != nil {
		toSerialize["configuration"] = o.Configuration
	}
	if o.ExperimentInclusionEnd != nil {
		if o.ExperimentInclusionEnd.Nanosecond() == 0 {
			toSerialize["experiment_inclusion_end"] = o.ExperimentInclusionEnd.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["experiment_inclusion_end"] = o.ExperimentInclusionEnd.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.ExperimentInclusionStart != nil {
		if o.ExperimentInclusionStart.Nanosecond() == 0 {
			toSerialize["experiment_inclusion_start"] = o.ExperimentInclusionStart.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["experiment_inclusion_start"] = o.ExperimentInclusionStart.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.ExposureSqlModelId.IsSet() {
		toSerialize["exposure_sql_model_id"] = o.ExposureSqlModelId.Get()
	}
	if o.HoldoutType.IsSet() {
		toSerialize["holdout_type"] = o.HoldoutType.Get()
	}
	if o.Key != nil {
		toSerialize["key"] = o.Key
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.State != nil {
		toSerialize["state"] = o.State
	}
	if o.StatusQuoWeight != nil {
		toSerialize["status_quo_weight"] = o.StatusQuoWeight
	}
	if o.SubjectTypeId != nil {
		toSerialize["subject_type_id"] = o.SubjectTypeId
	}
	if o.TrafficAllocation != nil {
		toSerialize["traffic_allocation"] = o.TrafficAllocation
	}
	if o.UsesDatadogFeatureFlags != nil {
		toSerialize["uses_datadog_feature_flags"] = o.UsesDatadogFeatureFlags
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ExperimentsHoldoutV2DTODataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AnalysisEnd              *time.Time                                                         `json:"analysis_end,omitempty"`
		AnalysisStart            *time.Time                                                         `json:"analysis_start,omitempty"`
		Configuration            *ExperimentsHoldoutConfigurationV2                                 `json:"configuration,omitempty"`
		ExperimentInclusionEnd   *time.Time                                                         `json:"experiment_inclusion_end,omitempty"`
		ExperimentInclusionStart *time.Time                                                         `json:"experiment_inclusion_start,omitempty"`
		ExposureSqlModelId       datadog.NullableUUID                                               `json:"exposure_sql_model_id,omitempty"`
		HoldoutType              NullableExperimentsExperimentHoldoutV2DTODataAttributesHoldoutType `json:"holdout_type,omitempty"`
		Key                      *string                                                            `json:"key,omitempty"`
		Name                     *string                                                            `json:"name,omitempty"`
		State                    *ExperimentsHoldoutV2DTODataAttributesState                        `json:"state,omitempty"`
		StatusQuoWeight          *float64                                                           `json:"status_quo_weight,omitempty"`
		SubjectTypeId            *uuid.UUID                                                         `json:"subject_type_id,omitempty"`
		TrafficAllocation        *float64                                                           `json:"traffic_allocation,omitempty"`
		UsesDatadogFeatureFlags  *bool                                                              `json:"uses_datadog_feature_flags,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"analysis_end", "analysis_start", "configuration", "experiment_inclusion_end", "experiment_inclusion_start", "exposure_sql_model_id", "holdout_type", "key", "name", "state", "status_quo_weight", "subject_type_id", "traffic_allocation", "uses_datadog_feature_flags"})
	} else {
		return err
	}

	hasInvalidField := false
	o.AnalysisEnd = all.AnalysisEnd
	o.AnalysisStart = all.AnalysisStart
	if all.Configuration != nil && all.Configuration.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Configuration = all.Configuration
	o.ExperimentInclusionEnd = all.ExperimentInclusionEnd
	o.ExperimentInclusionStart = all.ExperimentInclusionStart
	o.ExposureSqlModelId = all.ExposureSqlModelId
	if all.HoldoutType.Get() != nil && !all.HoldoutType.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.HoldoutType = all.HoldoutType
	}
	o.Key = all.Key
	o.Name = all.Name
	if all.State != nil && !all.State.IsValid() {
		hasInvalidField = true
	} else {
		o.State = all.State
	}
	o.StatusQuoWeight = all.StatusQuoWeight
	o.SubjectTypeId = all.SubjectTypeId
	o.TrafficAllocation = all.TrafficAllocation
	o.UsesDatadogFeatureFlags = all.UsesDatadogFeatureFlags

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
