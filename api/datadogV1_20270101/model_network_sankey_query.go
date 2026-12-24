// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyQuery Network Sankey Query.
type NetworkSankeyQuery struct {
	// Aggregation computation configuration.
	Compute *NetworkSankeyQueryCompute `json:"compute,omitempty"`
	// Network data sources, used in NDM and CNM products respectively
	DataSource NetworkSankeyQueryDataSource `json:"data_source"`
	// Grouping rules for aggregating results.
	GroupBy []string `json:"group_by"`
	// Limit.
	Limit float64 `json:"limit"`
	// Display or operating mode.
	Mode NetworkSankeyQueryMode `json:"mode"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Should exclude missing.
	ShouldExcludeMissing *bool `json:"should_exclude_missing,omitempty"`
	// Sorting configuration for the results.
	Sort *NetworkSankeyQuerySort `json:"sort,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewNetworkSankeyQuery instantiates a new NetworkSankeyQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewNetworkSankeyQuery(dataSource NetworkSankeyQueryDataSource, groupBy []string, limit float64, mode NetworkSankeyQueryMode, queryString string) *NetworkSankeyQuery {
	this := NetworkSankeyQuery{}
	this.DataSource = dataSource
	this.GroupBy = groupBy
	this.Limit = limit
	this.Mode = mode
	this.QueryString = queryString
	return &this
}

// NewNetworkSankeyQueryWithDefaults instantiates a new NetworkSankeyQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewNetworkSankeyQueryWithDefaults() *NetworkSankeyQuery {
	this := NetworkSankeyQuery{}
	return &this
}

// GetCompute returns the Compute field value if set, zero value otherwise.
func (o *NetworkSankeyQuery) GetCompute() NetworkSankeyQueryCompute {
	if o == nil || o.Compute == nil {
		var ret NetworkSankeyQueryCompute
		return ret
	}
	return *o.Compute
}

// GetComputeOk returns a tuple with the Compute field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetComputeOk() (*NetworkSankeyQueryCompute, bool) {
	if o == nil || o.Compute == nil {
		return nil, false
	}
	return o.Compute, true
}

// HasCompute returns a boolean if a field has been set.
func (o *NetworkSankeyQuery) HasCompute() bool {
	return o != nil && o.Compute != nil
}

// SetCompute gets a reference to the given NetworkSankeyQueryCompute and assigns it to the Compute field.
func (o *NetworkSankeyQuery) SetCompute(v NetworkSankeyQueryCompute) {
	o.Compute = &v
}

// GetDataSource returns the DataSource field value.
func (o *NetworkSankeyQuery) GetDataSource() NetworkSankeyQueryDataSource {
	if o == nil {
		var ret NetworkSankeyQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetDataSourceOk() (*NetworkSankeyQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *NetworkSankeyQuery) SetDataSource(v NetworkSankeyQueryDataSource) {
	o.DataSource = v
}

// GetGroupBy returns the GroupBy field value.
func (o *NetworkSankeyQuery) GetGroupBy() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetGroupByOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// SetGroupBy sets field value.
func (o *NetworkSankeyQuery) SetGroupBy(v []string) {
	o.GroupBy = v
}

// GetLimit returns the Limit field value.
func (o *NetworkSankeyQuery) GetLimit() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Limit
}

// GetLimitOk returns a tuple with the Limit field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetLimitOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Limit, true
}

// SetLimit sets field value.
func (o *NetworkSankeyQuery) SetLimit(v float64) {
	o.Limit = v
}

// GetMode returns the Mode field value.
func (o *NetworkSankeyQuery) GetMode() NetworkSankeyQueryMode {
	if o == nil {
		var ret NetworkSankeyQueryMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetModeOk() (*NetworkSankeyQueryMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *NetworkSankeyQuery) SetMode(v NetworkSankeyQueryMode) {
	o.Mode = v
}

// GetQueryString returns the QueryString field value.
func (o *NetworkSankeyQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *NetworkSankeyQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetShouldExcludeMissing returns the ShouldExcludeMissing field value if set, zero value otherwise.
func (o *NetworkSankeyQuery) GetShouldExcludeMissing() bool {
	if o == nil || o.ShouldExcludeMissing == nil {
		var ret bool
		return ret
	}
	return *o.ShouldExcludeMissing
}

// GetShouldExcludeMissingOk returns a tuple with the ShouldExcludeMissing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetShouldExcludeMissingOk() (*bool, bool) {
	if o == nil || o.ShouldExcludeMissing == nil {
		return nil, false
	}
	return o.ShouldExcludeMissing, true
}

// HasShouldExcludeMissing returns a boolean if a field has been set.
func (o *NetworkSankeyQuery) HasShouldExcludeMissing() bool {
	return o != nil && o.ShouldExcludeMissing != nil
}

// SetShouldExcludeMissing gets a reference to the given bool and assigns it to the ShouldExcludeMissing field.
func (o *NetworkSankeyQuery) SetShouldExcludeMissing(v bool) {
	o.ShouldExcludeMissing = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *NetworkSankeyQuery) GetSort() NetworkSankeyQuerySort {
	if o == nil || o.Sort == nil {
		var ret NetworkSankeyQuerySort
		return ret
	}
	return *o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *NetworkSankeyQuery) GetSortOk() (*NetworkSankeyQuerySort, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *NetworkSankeyQuery) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given NetworkSankeyQuerySort and assigns it to the Sort field.
func (o *NetworkSankeyQuery) SetSort(v NetworkSankeyQuerySort) {
	o.Sort = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o NetworkSankeyQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Compute != nil {
		toSerialize["compute"] = o.Compute
	}
	toSerialize["data_source"] = o.DataSource
	toSerialize["group_by"] = o.GroupBy
	toSerialize["limit"] = o.Limit
	toSerialize["mode"] = o.Mode
	toSerialize["query_string"] = o.QueryString
	if o.ShouldExcludeMissing != nil {
		toSerialize["should_exclude_missing"] = o.ShouldExcludeMissing
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *NetworkSankeyQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Compute              *NetworkSankeyQueryCompute    `json:"compute,omitempty"`
		DataSource           *NetworkSankeyQueryDataSource `json:"data_source"`
		GroupBy              *[]string                     `json:"group_by"`
		Limit                *float64                      `json:"limit"`
		Mode                 *NetworkSankeyQueryMode       `json:"mode"`
		QueryString          *string                       `json:"query_string"`
		ShouldExcludeMissing *bool                         `json:"should_exclude_missing,omitempty"`
		Sort                 *NetworkSankeyQuerySort       `json:"sort,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.GroupBy == nil {
		return fmt.Errorf("required field group_by missing")
	}
	if all.Limit == nil {
		return fmt.Errorf("required field limit missing")
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.QueryString == nil {
		return fmt.Errorf("required field query_string missing")
	}

	hasInvalidField := false
	if all.Compute != nil && all.Compute.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Compute = all.Compute
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.GroupBy = *all.GroupBy
	o.Limit = *all.Limit
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	o.QueryString = *all.QueryString
	o.ShouldExcludeMissing = all.ShouldExcludeMissing
	if all.Sort != nil && all.Sort.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sort = all.Sort

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
