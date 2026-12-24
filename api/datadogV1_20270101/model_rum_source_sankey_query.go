// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumSourceSankeyQuery When only the source is set, we can customize the number of steps of the sankey.
type RumSourceSankeyQuery struct {
	// Audience Filters.
	AudienceFilters *AudienceFilters `json:"audience_filters,omitempty"`
	// Data source for the query.
	DataSource RumSourceSankeyQueryDataSource `json:"data_source"`
	// Entries per step.
	EntriesPerStep *float64 `json:"entries_per_step,omitempty"`
	// Event filter.
	EventFilter *string `json:"event_filter,omitempty"`
	// Rum Source Sankey Query Join Keys.
	JoinKeys *RumSourceSankeyQueryJoinKeys `json:"join_keys,omitempty"`
	// Display or operating mode.
	Mode RumSourceSankeyQueryMode `json:"mode"`
	// Maximum number of steps after the source. Default is 5 in the backend.
	NumberOfSteps *float64 `json:"number_of_steps,omitempty"`
	// Occurrence Filter.
	Occurrences *OccurrenceFilter `json:"occurrences,omitempty"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Rum Source Sankey Query Sampling.
	Sampling *RumSourceSankeyQuerySampling `json:"sampling,omitempty"`
	// Determines the start of the sankey
	Source string `json:"source"`
	// Subquery id.
	SubqueryId *string `json:"subquery_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewRumSourceSankeyQuery instantiates a new RumSourceSankeyQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRumSourceSankeyQuery(dataSource RumSourceSankeyQueryDataSource, mode RumSourceSankeyQueryMode, queryString string, source string) *RumSourceSankeyQuery {
	this := RumSourceSankeyQuery{}
	this.DataSource = dataSource
	this.Mode = mode
	this.QueryString = queryString
	this.Source = source
	return &this
}

// NewRumSourceSankeyQueryWithDefaults instantiates a new RumSourceSankeyQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRumSourceSankeyQueryWithDefaults() *RumSourceSankeyQuery {
	this := RumSourceSankeyQuery{}
	return &this
}

// GetAudienceFilters returns the AudienceFilters field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetAudienceFilters() AudienceFilters {
	if o == nil || o.AudienceFilters == nil {
		var ret AudienceFilters
		return ret
	}
	return *o.AudienceFilters
}

// GetAudienceFiltersOk returns a tuple with the AudienceFilters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetAudienceFiltersOk() (*AudienceFilters, bool) {
	if o == nil || o.AudienceFilters == nil {
		return nil, false
	}
	return o.AudienceFilters, true
}

// HasAudienceFilters returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasAudienceFilters() bool {
	return o != nil && o.AudienceFilters != nil
}

// SetAudienceFilters gets a reference to the given AudienceFilters and assigns it to the AudienceFilters field.
func (o *RumSourceSankeyQuery) SetAudienceFilters(v AudienceFilters) {
	o.AudienceFilters = &v
}

// GetDataSource returns the DataSource field value.
func (o *RumSourceSankeyQuery) GetDataSource() RumSourceSankeyQueryDataSource {
	if o == nil {
		var ret RumSourceSankeyQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetDataSourceOk() (*RumSourceSankeyQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *RumSourceSankeyQuery) SetDataSource(v RumSourceSankeyQueryDataSource) {
	o.DataSource = v
}

// GetEntriesPerStep returns the EntriesPerStep field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetEntriesPerStep() float64 {
	if o == nil || o.EntriesPerStep == nil {
		var ret float64
		return ret
	}
	return *o.EntriesPerStep
}

// GetEntriesPerStepOk returns a tuple with the EntriesPerStep field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetEntriesPerStepOk() (*float64, bool) {
	if o == nil || o.EntriesPerStep == nil {
		return nil, false
	}
	return o.EntriesPerStep, true
}

// HasEntriesPerStep returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasEntriesPerStep() bool {
	return o != nil && o.EntriesPerStep != nil
}

// SetEntriesPerStep gets a reference to the given float64 and assigns it to the EntriesPerStep field.
func (o *RumSourceSankeyQuery) SetEntriesPerStep(v float64) {
	o.EntriesPerStep = &v
}

// GetEventFilter returns the EventFilter field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetEventFilter() string {
	if o == nil || o.EventFilter == nil {
		var ret string
		return ret
	}
	return *o.EventFilter
}

// GetEventFilterOk returns a tuple with the EventFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetEventFilterOk() (*string, bool) {
	if o == nil || o.EventFilter == nil {
		return nil, false
	}
	return o.EventFilter, true
}

// HasEventFilter returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasEventFilter() bool {
	return o != nil && o.EventFilter != nil
}

// SetEventFilter gets a reference to the given string and assigns it to the EventFilter field.
func (o *RumSourceSankeyQuery) SetEventFilter(v string) {
	o.EventFilter = &v
}

// GetJoinKeys returns the JoinKeys field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetJoinKeys() RumSourceSankeyQueryJoinKeys {
	if o == nil || o.JoinKeys == nil {
		var ret RumSourceSankeyQueryJoinKeys
		return ret
	}
	return *o.JoinKeys
}

// GetJoinKeysOk returns a tuple with the JoinKeys field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetJoinKeysOk() (*RumSourceSankeyQueryJoinKeys, bool) {
	if o == nil || o.JoinKeys == nil {
		return nil, false
	}
	return o.JoinKeys, true
}

// HasJoinKeys returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasJoinKeys() bool {
	return o != nil && o.JoinKeys != nil
}

// SetJoinKeys gets a reference to the given RumSourceSankeyQueryJoinKeys and assigns it to the JoinKeys field.
func (o *RumSourceSankeyQuery) SetJoinKeys(v RumSourceSankeyQueryJoinKeys) {
	o.JoinKeys = &v
}

// GetMode returns the Mode field value.
func (o *RumSourceSankeyQuery) GetMode() RumSourceSankeyQueryMode {
	if o == nil {
		var ret RumSourceSankeyQueryMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetModeOk() (*RumSourceSankeyQueryMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *RumSourceSankeyQuery) SetMode(v RumSourceSankeyQueryMode) {
	o.Mode = v
}

// GetNumberOfSteps returns the NumberOfSteps field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetNumberOfSteps() float64 {
	if o == nil || o.NumberOfSteps == nil {
		var ret float64
		return ret
	}
	return *o.NumberOfSteps
}

// GetNumberOfStepsOk returns a tuple with the NumberOfSteps field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetNumberOfStepsOk() (*float64, bool) {
	if o == nil || o.NumberOfSteps == nil {
		return nil, false
	}
	return o.NumberOfSteps, true
}

// HasNumberOfSteps returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasNumberOfSteps() bool {
	return o != nil && o.NumberOfSteps != nil
}

// SetNumberOfSteps gets a reference to the given float64 and assigns it to the NumberOfSteps field.
func (o *RumSourceSankeyQuery) SetNumberOfSteps(v float64) {
	o.NumberOfSteps = &v
}

// GetOccurrences returns the Occurrences field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetOccurrences() OccurrenceFilter {
	if o == nil || o.Occurrences == nil {
		var ret OccurrenceFilter
		return ret
	}
	return *o.Occurrences
}

// GetOccurrencesOk returns a tuple with the Occurrences field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetOccurrencesOk() (*OccurrenceFilter, bool) {
	if o == nil || o.Occurrences == nil {
		return nil, false
	}
	return o.Occurrences, true
}

// HasOccurrences returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasOccurrences() bool {
	return o != nil && o.Occurrences != nil
}

// SetOccurrences gets a reference to the given OccurrenceFilter and assigns it to the Occurrences field.
func (o *RumSourceSankeyQuery) SetOccurrences(v OccurrenceFilter) {
	o.Occurrences = &v
}

// GetQueryString returns the QueryString field value.
func (o *RumSourceSankeyQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *RumSourceSankeyQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetSampling() RumSourceSankeyQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret RumSourceSankeyQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetSamplingOk() (*RumSourceSankeyQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given RumSourceSankeyQuerySampling and assigns it to the Sampling field.
func (o *RumSourceSankeyQuery) SetSampling(v RumSourceSankeyQuerySampling) {
	o.Sampling = &v
}

// GetSource returns the Source field value.
func (o *RumSourceSankeyQuery) GetSource() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Source
}

// GetSourceOk returns a tuple with the Source field value
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetSourceOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Source, true
}

// SetSource sets field value.
func (o *RumSourceSankeyQuery) SetSource(v string) {
	o.Source = v
}

// GetSubqueryId returns the SubqueryId field value if set, zero value otherwise.
func (o *RumSourceSankeyQuery) GetSubqueryId() string {
	if o == nil || o.SubqueryId == nil {
		var ret string
		return ret
	}
	return *o.SubqueryId
}

// GetSubqueryIdOk returns a tuple with the SubqueryId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RumSourceSankeyQuery) GetSubqueryIdOk() (*string, bool) {
	if o == nil || o.SubqueryId == nil {
		return nil, false
	}
	return o.SubqueryId, true
}

// HasSubqueryId returns a boolean if a field has been set.
func (o *RumSourceSankeyQuery) HasSubqueryId() bool {
	return o != nil && o.SubqueryId != nil
}

// SetSubqueryId gets a reference to the given string and assigns it to the SubqueryId field.
func (o *RumSourceSankeyQuery) SetSubqueryId(v string) {
	o.SubqueryId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RumSourceSankeyQuery) MarshalJSON() ([]byte, error) {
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
	toSerialize["source"] = o.Source
	if o.SubqueryId != nil {
		toSerialize["subquery_id"] = o.SubqueryId
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RumSourceSankeyQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AudienceFilters *AudienceFilters                `json:"audience_filters,omitempty"`
		DataSource      *RumSourceSankeyQueryDataSource `json:"data_source"`
		EntriesPerStep  *float64                        `json:"entries_per_step,omitempty"`
		EventFilter     *string                         `json:"event_filter,omitempty"`
		JoinKeys        *RumSourceSankeyQueryJoinKeys   `json:"join_keys,omitempty"`
		Mode            *RumSourceSankeyQueryMode       `json:"mode"`
		NumberOfSteps   *float64                        `json:"number_of_steps,omitempty"`
		Occurrences     *OccurrenceFilter               `json:"occurrences,omitempty"`
		QueryString     *string                         `json:"query_string"`
		Sampling        *RumSourceSankeyQuerySampling   `json:"sampling,omitempty"`
		Source          *string                         `json:"source"`
		SubqueryId      *string                         `json:"subquery_id,omitempty"`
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
	if all.Source == nil {
		return fmt.Errorf("required field source missing")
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
	o.Source = *all.Source
	o.SubqueryId = all.SubqueryId

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
