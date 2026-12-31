// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumTargetSankeyQuery When only the target is set, we can customize the number of steps of the sankey.
type RumTargetSankeyQuery struct {
	// Audience Filters.
	AudienceFilters *AudienceFilters `json:"audience_filters,omitempty"`
	// Data source for the query.
	DataSource RumTargetSankeyQueryDataSource `json:"data_source"`
	// Entries per step.
	EntriesPerStep *float64 `json:"entries_per_step,omitempty"`
	// Event filter.
	EventFilter *string `json:"event_filter,omitempty"`
	// Rum Target Sankey Query Join Keys.
	JoinKeys *RumTargetSankeyQueryJoinKeys `json:"join_keys,omitempty"`
	// Display or operating mode.
	Mode RumTargetSankeyQueryMode `json:"mode"`
	// Maximum number of steps before the target. Default is 5 in the backend.
	NumberOfSteps *float64 `json:"number_of_steps,omitempty"`
	// Occurrence Filter.
	Occurrences *OccurrenceFilter `json:"occurrences,omitempty"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Rum Target Sankey Query Sampling.
	Sampling *RumTargetSankeyQuerySampling `json:"sampling,omitempty"`
	// Subquery id.
	SubqueryId *string `json:"subquery_id,omitempty"`
	// Determines the end of the sankey
	Target string `json:"target"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewRumTargetSankeyQuery instantiates a new RumTargetSankeyQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRumTargetSankeyQuery(dataSource RumTargetSankeyQueryDataSource, mode RumTargetSankeyQueryMode, queryString string, target string) *RumTargetSankeyQuery {
	this := RumTargetSankeyQuery{}
	this.DataSource = dataSource
	this.Mode = mode
	this.QueryString = queryString
	this.Target = target
	return &this
}

// NewRumTargetSankeyQueryWithDefaults instantiates a new RumTargetSankeyQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRumTargetSankeyQueryWithDefaults() *RumTargetSankeyQuery {
	this := RumTargetSankeyQuery{}
	return &this
}

// GetAudienceFilters returns the AudienceFilters field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetAudienceFilters() AudienceFilters {
	if o == nil || o.AudienceFilters == nil {
		var ret AudienceFilters
		return ret
	}
	return *o.AudienceFilters
}

// GetAudienceFiltersOk returns a tuple with the AudienceFilters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetAudienceFiltersOk() (*AudienceFilters, bool) {
	if o == nil || o.AudienceFilters == nil {
		return nil, false
	}
	return o.AudienceFilters, true
}

// HasAudienceFilters returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasAudienceFilters() bool {
	return o != nil && o.AudienceFilters != nil
}

// SetAudienceFilters gets a reference to the given AudienceFilters and assigns it to the AudienceFilters field.
func (o *RumTargetSankeyQuery) SetAudienceFilters(v AudienceFilters) {
	o.AudienceFilters = &v
}

// GetDataSource returns the DataSource field value.
func (o *RumTargetSankeyQuery) GetDataSource() RumTargetSankeyQueryDataSource {
	if o == nil {
		var ret RumTargetSankeyQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetDataSourceOk() (*RumTargetSankeyQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *RumTargetSankeyQuery) SetDataSource(v RumTargetSankeyQueryDataSource) {
	o.DataSource = v
}

// GetEntriesPerStep returns the EntriesPerStep field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetEntriesPerStep() float64 {
	if o == nil || o.EntriesPerStep == nil {
		var ret float64
		return ret
	}
	return *o.EntriesPerStep
}

// GetEntriesPerStepOk returns a tuple with the EntriesPerStep field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetEntriesPerStepOk() (*float64, bool) {
	if o == nil || o.EntriesPerStep == nil {
		return nil, false
	}
	return o.EntriesPerStep, true
}

// HasEntriesPerStep returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasEntriesPerStep() bool {
	return o != nil && o.EntriesPerStep != nil
}

// SetEntriesPerStep gets a reference to the given float64 and assigns it to the EntriesPerStep field.
func (o *RumTargetSankeyQuery) SetEntriesPerStep(v float64) {
	o.EntriesPerStep = &v
}

// GetEventFilter returns the EventFilter field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetEventFilter() string {
	if o == nil || o.EventFilter == nil {
		var ret string
		return ret
	}
	return *o.EventFilter
}

// GetEventFilterOk returns a tuple with the EventFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetEventFilterOk() (*string, bool) {
	if o == nil || o.EventFilter == nil {
		return nil, false
	}
	return o.EventFilter, true
}

// HasEventFilter returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasEventFilter() bool {
	return o != nil && o.EventFilter != nil
}

// SetEventFilter gets a reference to the given string and assigns it to the EventFilter field.
func (o *RumTargetSankeyQuery) SetEventFilter(v string) {
	o.EventFilter = &v
}

// GetJoinKeys returns the JoinKeys field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetJoinKeys() RumTargetSankeyQueryJoinKeys {
	if o == nil || o.JoinKeys == nil {
		var ret RumTargetSankeyQueryJoinKeys
		return ret
	}
	return *o.JoinKeys
}

// GetJoinKeysOk returns a tuple with the JoinKeys field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetJoinKeysOk() (*RumTargetSankeyQueryJoinKeys, bool) {
	if o == nil || o.JoinKeys == nil {
		return nil, false
	}
	return o.JoinKeys, true
}

// HasJoinKeys returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasJoinKeys() bool {
	return o != nil && o.JoinKeys != nil
}

// SetJoinKeys gets a reference to the given RumTargetSankeyQueryJoinKeys and assigns it to the JoinKeys field.
func (o *RumTargetSankeyQuery) SetJoinKeys(v RumTargetSankeyQueryJoinKeys) {
	o.JoinKeys = &v
}

// GetMode returns the Mode field value.
func (o *RumTargetSankeyQuery) GetMode() RumTargetSankeyQueryMode {
	if o == nil {
		var ret RumTargetSankeyQueryMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetModeOk() (*RumTargetSankeyQueryMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *RumTargetSankeyQuery) SetMode(v RumTargetSankeyQueryMode) {
	o.Mode = v
}

// GetNumberOfSteps returns the NumberOfSteps field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetNumberOfSteps() float64 {
	if o == nil || o.NumberOfSteps == nil {
		var ret float64
		return ret
	}
	return *o.NumberOfSteps
}

// GetNumberOfStepsOk returns a tuple with the NumberOfSteps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetNumberOfStepsOk() (*float64, bool) {
	if o == nil || o.NumberOfSteps == nil {
		return nil, false
	}
	return o.NumberOfSteps, true
}

// HasNumberOfSteps returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasNumberOfSteps() bool {
	return o != nil && o.NumberOfSteps != nil
}

// SetNumberOfSteps gets a reference to the given float64 and assigns it to the NumberOfSteps field.
func (o *RumTargetSankeyQuery) SetNumberOfSteps(v float64) {
	o.NumberOfSteps = &v
}

// GetOccurrences returns the Occurrences field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetOccurrences() OccurrenceFilter {
	if o == nil || o.Occurrences == nil {
		var ret OccurrenceFilter
		return ret
	}
	return *o.Occurrences
}

// GetOccurrencesOk returns a tuple with the Occurrences field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetOccurrencesOk() (*OccurrenceFilter, bool) {
	if o == nil || o.Occurrences == nil {
		return nil, false
	}
	return o.Occurrences, true
}

// HasOccurrences returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasOccurrences() bool {
	return o != nil && o.Occurrences != nil
}

// SetOccurrences gets a reference to the given OccurrenceFilter and assigns it to the Occurrences field.
func (o *RumTargetSankeyQuery) SetOccurrences(v OccurrenceFilter) {
	o.Occurrences = &v
}

// GetQueryString returns the QueryString field value.
func (o *RumTargetSankeyQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *RumTargetSankeyQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetSampling() RumTargetSankeyQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret RumTargetSankeyQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetSamplingOk() (*RumTargetSankeyQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given RumTargetSankeyQuerySampling and assigns it to the Sampling field.
func (o *RumTargetSankeyQuery) SetSampling(v RumTargetSankeyQuerySampling) {
	o.Sampling = &v
}

// GetSubqueryId returns the SubqueryId field value if set, zero value otherwise.
func (o *RumTargetSankeyQuery) GetSubqueryId() string {
	if o == nil || o.SubqueryId == nil {
		var ret string
		return ret
	}
	return *o.SubqueryId
}

// GetSubqueryIdOk returns a tuple with the SubqueryId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetSubqueryIdOk() (*string, bool) {
	if o == nil || o.SubqueryId == nil {
		return nil, false
	}
	return o.SubqueryId, true
}

// HasSubqueryId returns a boolean if a field has been set.
func (o *RumTargetSankeyQuery) HasSubqueryId() bool {
	return o != nil && o.SubqueryId != nil
}

// SetSubqueryId gets a reference to the given string and assigns it to the SubqueryId field.
func (o *RumTargetSankeyQuery) SetSubqueryId(v string) {
	o.SubqueryId = &v
}

// GetTarget returns the Target field value.
func (o *RumTargetSankeyQuery) GetTarget() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *RumTargetSankeyQuery) GetTargetOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *RumTargetSankeyQuery) SetTarget(v string) {
	o.Target = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RumTargetSankeyQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AudienceFilters != nil {
		toSerialize["audience_filters"] = o.AudienceFilters
	}
	toSerialize["data_source"] = o.DataSource
	if o.EntriesPerStep != nil {
		toSerialize["entries_per_step"] = o.EntriesPerStep
	}
	if o.EventFilter != nil {
		toSerialize["event_filter"] = o.EventFilter
	}
	if o.JoinKeys != nil {
		toSerialize["join_keys"] = o.JoinKeys
	}
	toSerialize["mode"] = o.Mode
	if o.NumberOfSteps != nil {
		toSerialize["number_of_steps"] = o.NumberOfSteps
	}
	if o.Occurrences != nil {
		toSerialize["occurrences"] = o.Occurrences
	}
	toSerialize["query_string"] = o.QueryString
	if o.Sampling != nil {
		toSerialize["sampling"] = o.Sampling
	}
	if o.SubqueryId != nil {
		toSerialize["subquery_id"] = o.SubqueryId
	}
	toSerialize["target"] = o.Target
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RumTargetSankeyQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AudienceFilters *AudienceFilters                `json:"audience_filters,omitempty"`
		DataSource      *RumTargetSankeyQueryDataSource `json:"data_source"`
		EntriesPerStep  *float64                        `json:"entries_per_step,omitempty"`
		EventFilter     *string                         `json:"event_filter,omitempty"`
		JoinKeys        *RumTargetSankeyQueryJoinKeys   `json:"join_keys,omitempty"`
		Mode            *RumTargetSankeyQueryMode       `json:"mode"`
		NumberOfSteps   *float64                        `json:"number_of_steps,omitempty"`
		Occurrences     *OccurrenceFilter               `json:"occurrences,omitempty"`
		QueryString     *string                         `json:"query_string"`
		Sampling        *RumTargetSankeyQuerySampling   `json:"sampling,omitempty"`
		SubqueryId      *string                         `json:"subquery_id,omitempty"`
		Target          *string                         `json:"target"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.QueryString == nil {
		return fmt.Errorf("required field query_string missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}

	hasInvalidField := false
	if all.AudienceFilters != nil && all.AudienceFilters.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.AudienceFilters = all.AudienceFilters
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.EntriesPerStep = all.EntriesPerStep
	o.EventFilter = all.EventFilter
	if all.JoinKeys != nil && all.JoinKeys.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.JoinKeys = all.JoinKeys
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	o.NumberOfSteps = all.NumberOfSteps
	if all.Occurrences != nil && all.Occurrences.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Occurrences = all.Occurrences
	o.QueryString = *all.QueryString
	if all.Sampling != nil && all.Sampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sampling = all.Sampling
	o.SubqueryId = all.SubqueryId
	o.Target = *all.Target

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
