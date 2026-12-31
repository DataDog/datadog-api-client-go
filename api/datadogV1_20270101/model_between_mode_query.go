// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQuery Journey Map query visualizing paths between two funnel steps.
type BetweenModeQuery struct {
	// Between Mode Query Conversion Type.
	ConversionType *BetweenModeQueryConversionType `json:"conversion_type,omitempty"`
	// Between Mode Query Counting Method.
	CountingMethod *BetweenModeQueryCountingMethod `json:"counting_method,omitempty"`
	// Data source for the query.
	DataSource BetweenModeQueryDataSource `json:"data_source"`
	// Max nodes shown per step
	EntriesPerStep *float64 `json:"entries_per_step,omitempty"`
	// Filters intermediate events by type
	EventFilter *string `json:"event_filter,omitempty"`
	// Expanded prefixes.
	ExpandedPrefixes []BetweenModeQueryExpandedPrefixesItem `json:"expanded_prefixes,omitempty"`
	// Grouping rules for aggregating results.
	GroupBy []JourneyMapGroupBy `json:"group_by,omitempty"`
	// Between Mode Query Sampling.
	Sampling *BetweenModeQuerySampling `json:"sampling,omitempty"`
	// User Journey Search.
	Search UserJourneySearch `json:"search"`
	// Between Mode Query Target.
	Target BetweenModeQueryTarget `json:"target"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewBetweenModeQuery instantiates a new BetweenModeQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBetweenModeQuery(dataSource BetweenModeQueryDataSource, search UserJourneySearch, target BetweenModeQueryTarget) *BetweenModeQuery {
	this := BetweenModeQuery{}
	this.DataSource = dataSource
	this.Search = search
	this.Target = target
	return &this
}

// NewBetweenModeQueryWithDefaults instantiates a new BetweenModeQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBetweenModeQueryWithDefaults() *BetweenModeQuery {
	this := BetweenModeQuery{}
	return &this
}

// GetConversionType returns the ConversionType field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetConversionType() BetweenModeQueryConversionType {
	if o == nil || o.ConversionType == nil {
		var ret BetweenModeQueryConversionType
		return ret
	}
	return *o.ConversionType
}

// GetConversionTypeOk returns a tuple with the ConversionType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetConversionTypeOk() (*BetweenModeQueryConversionType, bool) {
	if o == nil || o.ConversionType == nil {
		return nil, false
	}
	return o.ConversionType, true
}

// HasConversionType returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasConversionType() bool {
	return o != nil && o.ConversionType != nil
}

// SetConversionType gets a reference to the given BetweenModeQueryConversionType and assigns it to the ConversionType field.
func (o *BetweenModeQuery) SetConversionType(v BetweenModeQueryConversionType) {
	o.ConversionType = &v
}

// GetCountingMethod returns the CountingMethod field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetCountingMethod() BetweenModeQueryCountingMethod {
	if o == nil || o.CountingMethod == nil {
		var ret BetweenModeQueryCountingMethod
		return ret
	}
	return *o.CountingMethod
}

// GetCountingMethodOk returns a tuple with the CountingMethod field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetCountingMethodOk() (*BetweenModeQueryCountingMethod, bool) {
	if o == nil || o.CountingMethod == nil {
		return nil, false
	}
	return o.CountingMethod, true
}

// HasCountingMethod returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasCountingMethod() bool {
	return o != nil && o.CountingMethod != nil
}

// SetCountingMethod gets a reference to the given BetweenModeQueryCountingMethod and assigns it to the CountingMethod field.
func (o *BetweenModeQuery) SetCountingMethod(v BetweenModeQueryCountingMethod) {
	o.CountingMethod = &v
}

// GetDataSource returns the DataSource field value.
func (o *BetweenModeQuery) GetDataSource() BetweenModeQueryDataSource {
	if o == nil {
		var ret BetweenModeQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetDataSourceOk() (*BetweenModeQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *BetweenModeQuery) SetDataSource(v BetweenModeQueryDataSource) {
	o.DataSource = v
}

// GetEntriesPerStep returns the EntriesPerStep field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetEntriesPerStep() float64 {
	if o == nil || o.EntriesPerStep == nil {
		var ret float64
		return ret
	}
	return *o.EntriesPerStep
}

// GetEntriesPerStepOk returns a tuple with the EntriesPerStep field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetEntriesPerStepOk() (*float64, bool) {
	if o == nil || o.EntriesPerStep == nil {
		return nil, false
	}
	return o.EntriesPerStep, true
}

// HasEntriesPerStep returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasEntriesPerStep() bool {
	return o != nil && o.EntriesPerStep != nil
}

// SetEntriesPerStep gets a reference to the given float64 and assigns it to the EntriesPerStep field.
func (o *BetweenModeQuery) SetEntriesPerStep(v float64) {
	o.EntriesPerStep = &v
}

// GetEventFilter returns the EventFilter field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetEventFilter() string {
	if o == nil || o.EventFilter == nil {
		var ret string
		return ret
	}
	return *o.EventFilter
}

// GetEventFilterOk returns a tuple with the EventFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetEventFilterOk() (*string, bool) {
	if o == nil || o.EventFilter == nil {
		return nil, false
	}
	return o.EventFilter, true
}

// HasEventFilter returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasEventFilter() bool {
	return o != nil && o.EventFilter != nil
}

// SetEventFilter gets a reference to the given string and assigns it to the EventFilter field.
func (o *BetweenModeQuery) SetEventFilter(v string) {
	o.EventFilter = &v
}

// GetExpandedPrefixes returns the ExpandedPrefixes field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetExpandedPrefixes() []BetweenModeQueryExpandedPrefixesItem {
	if o == nil || o.ExpandedPrefixes == nil {
		var ret []BetweenModeQueryExpandedPrefixesItem
		return ret
	}
	return o.ExpandedPrefixes
}

// GetExpandedPrefixesOk returns a tuple with the ExpandedPrefixes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetExpandedPrefixesOk() (*[]BetweenModeQueryExpandedPrefixesItem, bool) {
	if o == nil || o.ExpandedPrefixes == nil {
		return nil, false
	}
	return &o.ExpandedPrefixes, true
}

// HasExpandedPrefixes returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasExpandedPrefixes() bool {
	return o != nil && o.ExpandedPrefixes != nil
}

// SetExpandedPrefixes gets a reference to the given []BetweenModeQueryExpandedPrefixesItem and assigns it to the ExpandedPrefixes field.
func (o *BetweenModeQuery) SetExpandedPrefixes(v []BetweenModeQueryExpandedPrefixesItem) {
	o.ExpandedPrefixes = v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetGroupBy() []JourneyMapGroupBy {
	if o == nil || o.GroupBy == nil {
		var ret []JourneyMapGroupBy
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetGroupByOk() (*[]JourneyMapGroupBy, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []JourneyMapGroupBy and assigns it to the GroupBy field.
func (o *BetweenModeQuery) SetGroupBy(v []JourneyMapGroupBy) {
	o.GroupBy = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *BetweenModeQuery) GetSampling() BetweenModeQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret BetweenModeQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetSamplingOk() (*BetweenModeQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *BetweenModeQuery) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given BetweenModeQuerySampling and assigns it to the Sampling field.
func (o *BetweenModeQuery) SetSampling(v BetweenModeQuerySampling) {
	o.Sampling = &v
}

// GetSearch returns the Search field value.
func (o *BetweenModeQuery) GetSearch() UserJourneySearch {
	if o == nil {
		var ret UserJourneySearch
		return ret
	}
	return o.Search
}

// GetSearchOk returns a tuple with the Search field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetSearchOk() (*UserJourneySearch, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Search, true
}

// SetSearch sets field value.
func (o *BetweenModeQuery) SetSearch(v UserJourneySearch) {
	o.Search = v
}

// GetTarget returns the Target field value.
func (o *BetweenModeQuery) GetTarget() BetweenModeQueryTarget {
	if o == nil {
		var ret BetweenModeQueryTarget
		return ret
	}
	return o.Target
}

// GetTargetOk returns a tuple with the Target field value
// and a boolean to check if the value has been set.
func (o *BetweenModeQuery) GetTargetOk() (*BetweenModeQueryTarget, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Target, true
}

// SetTarget sets field value.
func (o *BetweenModeQuery) SetTarget(v BetweenModeQueryTarget) {
	o.Target = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BetweenModeQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ConversionType != nil {
		toSerialize["conversion_type"] = o.ConversionType
	}
	if o.CountingMethod != nil {
		toSerialize["counting_method"] = o.CountingMethod
	}
	toSerialize["data_source"] = o.DataSource
	if o.EntriesPerStep != nil {
		toSerialize["entries_per_step"] = o.EntriesPerStep
	}
	if o.EventFilter != nil {
		toSerialize["event_filter"] = o.EventFilter
	}
	if o.ExpandedPrefixes != nil {
		toSerialize["expanded_prefixes"] = o.ExpandedPrefixes
	}
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	if o.Sampling != nil {
		toSerialize["sampling"] = o.Sampling
	}
	toSerialize["search"] = o.Search
	toSerialize["target"] = o.Target
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BetweenModeQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ConversionType   *BetweenModeQueryConversionType        `json:"conversion_type,omitempty"`
		CountingMethod   *BetweenModeQueryCountingMethod        `json:"counting_method,omitempty"`
		DataSource       *BetweenModeQueryDataSource            `json:"data_source"`
		EntriesPerStep   *float64                               `json:"entries_per_step,omitempty"`
		EventFilter      *string                                `json:"event_filter,omitempty"`
		ExpandedPrefixes []BetweenModeQueryExpandedPrefixesItem `json:"expanded_prefixes,omitempty"`
		GroupBy          []JourneyMapGroupBy                    `json:"group_by,omitempty"`
		Sampling         *BetweenModeQuerySampling              `json:"sampling,omitempty"`
		Search           *UserJourneySearch                     `json:"search"`
		Target           *BetweenModeQueryTarget                `json:"target"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.Search == nil {
		return fmt.Errorf("required field search missing")
	}
	if all.Target == nil {
		return fmt.Errorf("required field target missing")
	}

	hasInvalidField := false
	if all.ConversionType != nil && !all.ConversionType.IsValid() {
		hasInvalidField = true
	} else {
		o.ConversionType = all.ConversionType
	}
	if all.CountingMethod != nil && !all.CountingMethod.IsValid() {
		hasInvalidField = true
	} else {
		o.CountingMethod = all.CountingMethod
	}
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.EntriesPerStep = all.EntriesPerStep
	o.EventFilter = all.EventFilter
	o.ExpandedPrefixes = all.ExpandedPrefixes
	o.GroupBy = all.GroupBy
	if all.Sampling != nil && all.Sampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sampling = all.Sampling
	if all.Search.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Search = *all.Search
	if all.Target.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Target = *all.Target

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
