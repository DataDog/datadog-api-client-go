// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserJourneyFunnelQuery User Journey Funnel Query.
type UserJourneyFunnelQuery struct {
	// Aggregation computation configuration.
	Compute UserJourneyFunnelQueryCompute `json:"compute"`
	// Data source for the query.
	DataSource UserJourneyFunnelQueryDataSource `json:"data_source"`
	// Whether to exclude anonymous traffic.
	ExcludeAnonymousTraffic *bool `json:"exclude_anonymous_traffic,omitempty"`
	// Grouping rules for aggregating results.
	GroupBy []UserJourneyGroupBy `json:"group_by,omitempty"`
	// User Journey Funnel Query Sampling.
	Sampling *UserJourneyFunnelQuerySampling `json:"sampling,omitempty"`
	// Formula User Journey Query Search.
	Search FormulaUserJourneyQuerySearch `json:"search"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewUserJourneyFunnelQuery instantiates a new UserJourneyFunnelQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUserJourneyFunnelQuery(compute UserJourneyFunnelQueryCompute, dataSource UserJourneyFunnelQueryDataSource, search FormulaUserJourneyQuerySearch) *UserJourneyFunnelQuery {
	this := UserJourneyFunnelQuery{}
	this.Compute = compute
	this.DataSource = dataSource
	this.Search = search
	return &this
}

// NewUserJourneyFunnelQueryWithDefaults instantiates a new UserJourneyFunnelQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUserJourneyFunnelQueryWithDefaults() *UserJourneyFunnelQuery {
	this := UserJourneyFunnelQuery{}
	return &this
}

// GetCompute returns the Compute field value.
func (o *UserJourneyFunnelQuery) GetCompute() UserJourneyFunnelQueryCompute {
	if o == nil {
		var ret UserJourneyFunnelQueryCompute
		return ret
	}
	return o.Compute
}

// GetComputeOk returns a tuple with the Compute field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetComputeOk() (*UserJourneyFunnelQueryCompute, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Compute, true
}

// SetCompute sets field value.
func (o *UserJourneyFunnelQuery) SetCompute(v UserJourneyFunnelQueryCompute) {
	o.Compute = v
}

// GetDataSource returns the DataSource field value.
func (o *UserJourneyFunnelQuery) GetDataSource() UserJourneyFunnelQueryDataSource {
	if o == nil {
		var ret UserJourneyFunnelQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetDataSourceOk() (*UserJourneyFunnelQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *UserJourneyFunnelQuery) SetDataSource(v UserJourneyFunnelQueryDataSource) {
	o.DataSource = v
}

// GetExcludeAnonymousTraffic returns the ExcludeAnonymousTraffic field value if set, zero value otherwise.
func (o *UserJourneyFunnelQuery) GetExcludeAnonymousTraffic() bool {
	if o == nil || o.ExcludeAnonymousTraffic == nil {
		var ret bool
		return ret
	}
	return *o.ExcludeAnonymousTraffic
}

// GetExcludeAnonymousTrafficOk returns a tuple with the ExcludeAnonymousTraffic field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetExcludeAnonymousTrafficOk() (*bool, bool) {
	if o == nil || o.ExcludeAnonymousTraffic == nil {
		return nil, false
	}
	return o.ExcludeAnonymousTraffic, true
}

// HasExcludeAnonymousTraffic returns a boolean if a field has been set.
func (o *UserJourneyFunnelQuery) HasExcludeAnonymousTraffic() bool {
	return o != nil && o.ExcludeAnonymousTraffic != nil
}

// SetExcludeAnonymousTraffic gets a reference to the given bool and assigns it to the ExcludeAnonymousTraffic field.
func (o *UserJourneyFunnelQuery) SetExcludeAnonymousTraffic(v bool) {
	o.ExcludeAnonymousTraffic = &v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *UserJourneyFunnelQuery) GetGroupBy() []UserJourneyGroupBy {
	if o == nil || o.GroupBy == nil {
		var ret []UserJourneyGroupBy
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetGroupByOk() (*[]UserJourneyGroupBy, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *UserJourneyFunnelQuery) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []UserJourneyGroupBy and assigns it to the GroupBy field.
func (o *UserJourneyFunnelQuery) SetGroupBy(v []UserJourneyGroupBy) {
	o.GroupBy = v
}

// GetSampling returns the Sampling field value if set, zero value otherwise.
func (o *UserJourneyFunnelQuery) GetSampling() UserJourneyFunnelQuerySampling {
	if o == nil || o.Sampling == nil {
		var ret UserJourneyFunnelQuerySampling
		return ret
	}
	return *o.Sampling
}

// GetSamplingOk returns a tuple with the Sampling field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetSamplingOk() (*UserJourneyFunnelQuerySampling, bool) {
	if o == nil || o.Sampling == nil {
		return nil, false
	}
	return o.Sampling, true
}

// HasSampling returns a boolean if a field has been set.
func (o *UserJourneyFunnelQuery) HasSampling() bool {
	return o != nil && o.Sampling != nil
}

// SetSampling gets a reference to the given UserJourneyFunnelQuerySampling and assigns it to the Sampling field.
func (o *UserJourneyFunnelQuery) SetSampling(v UserJourneyFunnelQuerySampling) {
	o.Sampling = &v
}

// GetSearch returns the Search field value.
func (o *UserJourneyFunnelQuery) GetSearch() FormulaUserJourneyQuerySearch {
	if o == nil {
		var ret FormulaUserJourneyQuerySearch
		return ret
	}
	return o.Search
}

// GetSearchOk returns a tuple with the Search field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQuery) GetSearchOk() (*FormulaUserJourneyQuerySearch, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Search, true
}

// SetSearch sets field value.
func (o *UserJourneyFunnelQuery) SetSearch(v FormulaUserJourneyQuerySearch) {
	o.Search = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UserJourneyFunnelQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["compute"] = o.Compute
	toSerialize["data_source"] = o.DataSource
	if o.ExcludeAnonymousTraffic != nil {
		toSerialize["exclude_anonymous_traffic"] = o.ExcludeAnonymousTraffic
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
func (o *UserJourneyFunnelQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Compute                 *UserJourneyFunnelQueryCompute    `json:"compute"`
		DataSource              *UserJourneyFunnelQueryDataSource `json:"data_source"`
		ExcludeAnonymousTraffic *bool                             `json:"exclude_anonymous_traffic,omitempty"`
		GroupBy                 []UserJourneyGroupBy              `json:"group_by,omitempty"`
		Sampling                *UserJourneyFunnelQuerySampling   `json:"sampling,omitempty"`
		Search                  *FormulaUserJourneyQuerySearch    `json:"search"`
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
	o.GroupBy = all.GroupBy
	if all.Sampling != nil && all.Sampling.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sampling = all.Sampling
	o.Search = *all.Search

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
