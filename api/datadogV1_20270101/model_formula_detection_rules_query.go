// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FormulaDetectionRulesQuery Formula Detection Rules Query.
type FormulaDetectionRulesQuery struct {
	// Formula And Function Event Query Definition Compute.
	Compute FormulaAndFunctionEventQueryDefinitionCompute `json:"compute"`
	// Data source for the query.
	DataSource FormulaDetectionRulesQueryDataSource `json:"data_source"`
	// Formula And Function Event Query Group By Config.
	GroupBy *FormulaAndFunctionEventQueryGroupByConfig `json:"group_by,omitempty"`
	// the variable name that will be used in a formula
	Name string `json:"name"`
	// Search query configuration for events-platform queries.
	Search FormulaAndFunctionEventQueryDefinitionSearch `json:"search"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFormulaDetectionRulesQuery instantiates a new FormulaDetectionRulesQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFormulaDetectionRulesQuery(compute FormulaAndFunctionEventQueryDefinitionCompute, dataSource FormulaDetectionRulesQueryDataSource, name string, search FormulaAndFunctionEventQueryDefinitionSearch) *FormulaDetectionRulesQuery {
	this := FormulaDetectionRulesQuery{}
	this.Compute = compute
	this.DataSource = dataSource
	this.Name = name
	this.Search = search
	return &this
}

// NewFormulaDetectionRulesQueryWithDefaults instantiates a new FormulaDetectionRulesQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFormulaDetectionRulesQueryWithDefaults() *FormulaDetectionRulesQuery {
	this := FormulaDetectionRulesQuery{}
	return &this
}

// GetCompute returns the Compute field value.
func (o *FormulaDetectionRulesQuery) GetCompute() FormulaAndFunctionEventQueryDefinitionCompute {
	if o == nil {
		var ret FormulaAndFunctionEventQueryDefinitionCompute
		return ret
	}
	return o.Compute
}

// GetComputeOk returns a tuple with the Compute field value
// and a boolean to check if the value has been set.
func (o *FormulaDetectionRulesQuery) GetComputeOk() (*FormulaAndFunctionEventQueryDefinitionCompute, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Compute, true
}

// SetCompute sets field value.
func (o *FormulaDetectionRulesQuery) SetCompute(v FormulaAndFunctionEventQueryDefinitionCompute) {
	o.Compute = v
}

// GetDataSource returns the DataSource field value.
func (o *FormulaDetectionRulesQuery) GetDataSource() FormulaDetectionRulesQueryDataSource {
	if o == nil {
		var ret FormulaDetectionRulesQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *FormulaDetectionRulesQuery) GetDataSourceOk() (*FormulaDetectionRulesQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *FormulaDetectionRulesQuery) SetDataSource(v FormulaDetectionRulesQueryDataSource) {
	o.DataSource = v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *FormulaDetectionRulesQuery) GetGroupBy() FormulaAndFunctionEventQueryGroupByConfig {
	if o == nil || o.GroupBy == nil {
		var ret FormulaAndFunctionEventQueryGroupByConfig
		return ret
	}
	return *o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FormulaDetectionRulesQuery) GetGroupByOk() (*FormulaAndFunctionEventQueryGroupByConfig, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *FormulaDetectionRulesQuery) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given FormulaAndFunctionEventQueryGroupByConfig and assigns it to the GroupBy field.
func (o *FormulaDetectionRulesQuery) SetGroupBy(v FormulaAndFunctionEventQueryGroupByConfig) {
	o.GroupBy = &v
}

// GetName returns the Name field value.
func (o *FormulaDetectionRulesQuery) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FormulaDetectionRulesQuery) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FormulaDetectionRulesQuery) SetName(v string) {
	o.Name = v
}

// GetSearch returns the Search field value.
func (o *FormulaDetectionRulesQuery) GetSearch() FormulaAndFunctionEventQueryDefinitionSearch {
	if o == nil {
		var ret FormulaAndFunctionEventQueryDefinitionSearch
		return ret
	}
	return o.Search
}

// GetSearchOk returns a tuple with the Search field value
// and a boolean to check if the value has been set.
func (o *FormulaDetectionRulesQuery) GetSearchOk() (*FormulaAndFunctionEventQueryDefinitionSearch, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Search, true
}

// SetSearch sets field value.
func (o *FormulaDetectionRulesQuery) SetSearch(v FormulaAndFunctionEventQueryDefinitionSearch) {
	o.Search = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FormulaDetectionRulesQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["compute"] = o.Compute
	toSerialize["data_source"] = o.DataSource
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	toSerialize["name"] = o.Name
	toSerialize["search"] = o.Search
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FormulaDetectionRulesQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Compute    *FormulaAndFunctionEventQueryDefinitionCompute `json:"compute"`
		DataSource *FormulaDetectionRulesQueryDataSource          `json:"data_source"`
		GroupBy    *FormulaAndFunctionEventQueryGroupByConfig     `json:"group_by,omitempty"`
		Name       *string                                        `json:"name"`
		Search     *FormulaAndFunctionEventQueryDefinitionSearch  `json:"search"`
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
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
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
	o.GroupBy = all.GroupBy
	o.Name = *all.Name
	if all.Search.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Search = *all.Search

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
