// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BackendRetentionGridQuery Backend Retention Grid Query.
type BackendRetentionGridQuery struct {
	// Retention Query Computation Scope.
	ComputationScope *RetentionQueryComputationScope `json:"computation_scope,omitempty"`
	// Retention Compute.
	Compute RetentionCompute `json:"compute"`
	// Data source for the query.
	DataSource BackendRetentionGridQueryDataSource `json:"data_source"`
	// Whether to exclude anonymous traffic.
	ExcludeAnonymousTraffic *bool `json:"exclude_anonymous_traffic,omitempty"`
	// Retention Search Filters.
	Filters *RetentionSearchFilters `json:"filters,omitempty"`
	// Retention Group By.
	GroupBy []RetentionGroupByItem `json:"group_by,omitempty"`
	// Backend Retention Grid Query Sampling.
	Sampling *BackendRetentionGridQuerySampling `json:"sampling,omitempty"`
	// Retention Search.
	Search RetentionSearch `json:"search"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewBackendRetentionGridQuery instantiates a new BackendRetentionGridQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewBackendRetentionGridQuery(compute RetentionCompute, dataSource BackendRetentionGridQueryDataSource, search RetentionSearch) *BackendRetentionGridQuery {
	this := BackendRetentionGridQuery{}
	this.Compute = compute
	this.DataSource = dataSource
	this.Search = search
	return &this
}

// NewBackendRetentionGridQueryWithDefaults instantiates a new BackendRetentionGridQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewBackendRetentionGridQueryWithDefaults() *BackendRetentionGridQuery {
	this := BackendRetentionGridQuery{}
	return &this
}

// GetComputationScope returns the ComputationScope field value if set, zero value otherwise.
func (o *BackendRetentionGridQuery) GetComputationScope() RetentionQueryComputationScope {
	if o == nil || o.ComputationScope == nil {
		var ret RetentionQueryComputationScope
		return ret
	}
	return *o.ComputationScope
}

// GetComputationScopeOk returns a tuple with the ComputationScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetComputationScopeOk() (*RetentionQueryComputationScope, bool) {
	if o == nil || o.ComputationScope == nil {
		return nil, false
	}
	return o.ComputationScope, true
}

// HasComputationScope returns a boolean if a field has been set.
func (o *BackendRetentionGridQuery) HasComputationScope() bool {
	return o != nil && o.ComputationScope != nil
}

// SetComputationScope gets a reference to the given RetentionQueryComputationScope and assigns it to the ComputationScope field.
func (o *BackendRetentionGridQuery) SetComputationScope(v RetentionQueryComputationScope) {
	o.ComputationScope = &v
}

// GetCompute returns the Compute field value.
func (o *BackendRetentionGridQuery) GetCompute() RetentionCompute {
	if o == nil {
		var ret RetentionCompute
		return ret
	}
	return o.Compute
}

// GetComputeOk returns a tuple with the Compute field value
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetComputeOk() (*RetentionCompute, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Compute, true
}

// SetCompute sets field value.
func (o *BackendRetentionGridQuery) SetCompute(v RetentionCompute) {
	o.Compute = v
}

// GetDataSource returns the DataSource field value.
func (o *BackendRetentionGridQuery) GetDataSource() BackendRetentionGridQueryDataSource {
	if o == nil {
		var ret BackendRetentionGridQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetDataSourceOk() (*BackendRetentionGridQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *BackendRetentionGridQuery) SetDataSource(v BackendRetentionGridQueryDataSource) {
	o.DataSource = v
}

// GetExcludeAnonymousTraffic returns the ExcludeAnonymousTraffic field value if set, zero value otherwise.
func (o *BackendRetentionGridQuery) GetExcludeAnonymousTraffic() bool {
	if o == nil || o.ExcludeAnonymousTraffic == nil {
		var ret bool
		return ret
	}
	return *o.ExcludeAnonymousTraffic
}

// GetExcludeAnonymousTrafficOk returns a tuple with the ExcludeAnonymousTraffic field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetExcludeAnonymousTrafficOk() (*bool, bool) {
	if o == nil || o.ExcludeAnonymousTraffic == nil {
		return nil, false
	}
	return o.ExcludeAnonymousTraffic, true
}

// HasExcludeAnonymousTraffic returns a boolean if a field has been set.
func (o *BackendRetentionGridQuery) HasExcludeAnonymousTraffic() bool {
	return o != nil && o.ExcludeAnonymousTraffic != nil
}

// SetExcludeAnonymousTraffic gets a reference to the given bool and assigns it to the ExcludeAnonymousTraffic field.
func (o *BackendRetentionGridQuery) SetExcludeAnonymousTraffic(v bool) {
	o.ExcludeAnonymousTraffic = &v
}

// GetFilters returns the Filters field value if set, zero value otherwise.
func (o *BackendRetentionGridQuery) GetFilters() RetentionSearchFilters {
	if o == nil || o.Filters == nil {
		var ret RetentionSearchFilters
		return ret
	}
	return *o.Filters
}

// GetFiltersOk returns a tuple with the Filters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetFiltersOk() (*RetentionSearchFilters, bool) {
	if o == nil || o.Filters == nil {
		return nil, false
	}
	return o.Filters, true
}

// HasFilters returns a boolean if a field has been set.
func (o *BackendRetentionGridQuery) HasFilters() bool {
	return o != nil && o.Filters != nil
}

// SetFilters gets a reference to the given RetentionSearchFilters and assigns it to the Filters field.
func (o *BackendRetentionGridQuery) SetFilters(v RetentionSearchFilters) {
	o.Filters = &v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *BackendRetentionGridQuery) GetGroupBy() []RetentionGroupByItem {
	if o == nil || o.GroupBy == nil {
		var ret []RetentionGroupByItem
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetGroupByOk() (*[]RetentionGroupByItem, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *BackendRetentionGridQuery) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []RetentionGroupByItem and assigns it to the GroupBy field.
func (o *BackendRetentionGridQuery) SetGroupBy(v []RetentionGroupByItem) {
	o.GroupBy = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *BackendRetentionGridQuery) GetSampling() BackendRetentionGridQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret BackendRetentionGridQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetSamplingOk() (*BackendRetentionGridQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *BackendRetentionGridQuery) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given BackendRetentionGridQuerySampling and assigns it to the Sampling field.
func (o *BackendRetentionGridQuery) SetSampling(v BackendRetentionGridQuerySampling) {
	o.Sampling = &v
}

// GetSearch returns the Search field value.
func (o *BackendRetentionGridQuery) GetSearch() RetentionSearch {
	if o == nil {
		var ret RetentionSearch
		return ret
	}
	return o.Search
}

// GetSearchOk returns a tuple with the Search field value
// and a boolean to check if the value has been set.
func (o *BackendRetentionGridQuery) GetSearchOk() (*RetentionSearch, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Search, true
}

// SetSearch sets field value.
func (o *BackendRetentionGridQuery) SetSearch(v RetentionSearch) {
	o.Search = v
}

// MarshalJSON serializes the struct using spec logic.
func (o BackendRetentionGridQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ComputationScope != nil {
		toSerialize["computation_scope"] = o.ComputationScope
	}
	toSerialize["compute"] = o.Compute
	toSerialize["data_source"] = o.DataSource
	if o.ExcludeAnonymousTraffic != nil {
		toSerialize["exclude_anonymous_traffic"] = o.ExcludeAnonymousTraffic
	}
	if o.Filters != nil {
		toSerialize["filters"] = o.Filters
	}
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	if o.Sampling != nil {
		toSerialize["sampling"] = o.Sampling
	}
	toSerialize["search"] = o.Search
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *BackendRetentionGridQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ComputationScope        *RetentionQueryComputationScope      `json:"computation_scope,omitempty"`
		Compute                 *RetentionCompute                    `json:"compute"`
		DataSource              *BackendRetentionGridQueryDataSource `json:"data_source"`
		ExcludeAnonymousTraffic *bool                                `json:"exclude_anonymous_traffic,omitempty"`
		Filters                 *RetentionSearchFilters              `json:"filters,omitempty"`
		GroupBy                 []RetentionGroupByItem               `json:"group_by,omitempty"`
		Sampling                *BackendRetentionGridQuerySampling   `json:"sampling,omitempty"`
		Search                  *RetentionSearch                     `json:"search"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Compute == nil {
		return fmt.Errorf("required field compute missing")
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.Search == nil {
		return fmt.Errorf("required field search missing")
	}

	hasInvalidField := false
	o.ComputationScope = all.ComputationScope
	if all.Compute.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Compute = *all.Compute
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.ExcludeAnonymousTraffic = all.ExcludeAnonymousTraffic
	if all.Filters != nil && all.Filters.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Filters = all.Filters
	o.GroupBy = all.GroupBy
	if all.Sampling != nil && all.Sampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sampling = all.Sampling
	if all.Search.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Search = *all.Search

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
