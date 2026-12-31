// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapDataObservabilityLineageQuery Topology Map Data Observability Lineage Query.
type TopologyMapDataObservabilityLineageQuery struct {
	// Data source for the query.
	DataSource TopologyMapDataObservabilityLineageQueryDataSource `json:"data_source"`
	// Max number of downstream hops to render from the anchor. Undefined falls back to the default limit (10 currently).
	DownstreamDepth *float64 `json:"downstream_depth,omitempty"`
	// List of platform/node-type identifiers to hide on the topology map (for example, `"snowflake/database_table"` or `"dbt/dbt_model"`). When omitted, no node types are hidden.
	HiddenPlatformsFilter []string `json:"hidden_platforms_filter,omitempty"`
	// Query string for filtering and anchoring lineage graph nodes.
	QueryString string `json:"query_string"`
	// Node-type schema IDs selected via the Group by control. Undefined means defaults derived from the hierarchy.
	SelectedNodeTypes []string `json:"selected_node_types,omitempty"`
	// Max number of upstream hops to render from the anchor. Undefined falls back to the default limit (10 currently).
	UpstreamDepth *float64 `json:"upstream_depth,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTopologyMapDataObservabilityLineageQuery instantiates a new TopologyMapDataObservabilityLineageQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTopologyMapDataObservabilityLineageQuery(dataSource TopologyMapDataObservabilityLineageQueryDataSource, queryString string) *TopologyMapDataObservabilityLineageQuery {
	this := TopologyMapDataObservabilityLineageQuery{}
	this.DataSource = dataSource
	this.QueryString = queryString
	return &this
}

// NewTopologyMapDataObservabilityLineageQueryWithDefaults instantiates a new TopologyMapDataObservabilityLineageQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTopologyMapDataObservabilityLineageQueryWithDefaults() *TopologyMapDataObservabilityLineageQuery {
	this := TopologyMapDataObservabilityLineageQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *TopologyMapDataObservabilityLineageQuery) GetDataSource() TopologyMapDataObservabilityLineageQueryDataSource {
	if o == nil {
		var ret TopologyMapDataObservabilityLineageQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetDataSourceOk() (*TopologyMapDataObservabilityLineageQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *TopologyMapDataObservabilityLineageQuery) SetDataSource(v TopologyMapDataObservabilityLineageQueryDataSource) {
	o.DataSource = v
}

// GetDownstreamDepth returns the DownstreamDepth field value if set, zero value otherwise.
func (o *TopologyMapDataObservabilityLineageQuery) GetDownstreamDepth() float64 {
	if o == nil || o.DownstreamDepth == nil {
		var ret float64
		return ret
	}
	return *o.DownstreamDepth
}

// GetDownstreamDepthOk returns a tuple with the DownstreamDepth field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetDownstreamDepthOk() (*float64, bool) {
	if o == nil || o.DownstreamDepth == nil {
		return nil, false
	}
	return o.DownstreamDepth, true
}

// HasDownstreamDepth returns a boolean if a field has been set.
func (o *TopologyMapDataObservabilityLineageQuery) HasDownstreamDepth() bool {
	return o != nil && o.DownstreamDepth != nil
}

// SetDownstreamDepth gets a reference to the given float64 and assigns it to the DownstreamDepth field.
func (o *TopologyMapDataObservabilityLineageQuery) SetDownstreamDepth(v float64) {
	o.DownstreamDepth = &v
}

// GetHiddenPlatformsFilter returns the HiddenPlatformsFilter field value if set, zero value otherwise.
func (o *TopologyMapDataObservabilityLineageQuery) GetHiddenPlatformsFilter() []string {
	if o == nil || o.HiddenPlatformsFilter == nil {
		var ret []string
		return ret
	}
	return o.HiddenPlatformsFilter
}

// GetHiddenPlatformsFilterOk returns a tuple with the HiddenPlatformsFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetHiddenPlatformsFilterOk() (*[]string, bool) {
	if o == nil || o.HiddenPlatformsFilter == nil {
		return nil, false
	}
	return &o.HiddenPlatformsFilter, true
}

// HasHiddenPlatformsFilter returns a boolean if a field has been set.
func (o *TopologyMapDataObservabilityLineageQuery) HasHiddenPlatformsFilter() bool {
	return o != nil && o.HiddenPlatformsFilter != nil
}

// SetHiddenPlatformsFilter gets a reference to the given []string and assigns it to the HiddenPlatformsFilter field.
func (o *TopologyMapDataObservabilityLineageQuery) SetHiddenPlatformsFilter(v []string) {
	o.HiddenPlatformsFilter = v
}

// GetQueryString returns the QueryString field value.
func (o *TopologyMapDataObservabilityLineageQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *TopologyMapDataObservabilityLineageQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSelectedNodeTypes returns the SelectedNodeTypes field value if set, zero value otherwise.
func (o *TopologyMapDataObservabilityLineageQuery) GetSelectedNodeTypes() []string {
	if o == nil || o.SelectedNodeTypes == nil {
		var ret []string
		return ret
	}
	return o.SelectedNodeTypes
}

// GetSelectedNodeTypesOk returns a tuple with the SelectedNodeTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetSelectedNodeTypesOk() (*[]string, bool) {
	if o == nil || o.SelectedNodeTypes == nil {
		return nil, false
	}
	return &o.SelectedNodeTypes, true
}

// HasSelectedNodeTypes returns a boolean if a field has been set.
func (o *TopologyMapDataObservabilityLineageQuery) HasSelectedNodeTypes() bool {
	return o != nil && o.SelectedNodeTypes != nil
}

// SetSelectedNodeTypes gets a reference to the given []string and assigns it to the SelectedNodeTypes field.
func (o *TopologyMapDataObservabilityLineageQuery) SetSelectedNodeTypes(v []string) {
	o.SelectedNodeTypes = v
}

// GetUpstreamDepth returns the UpstreamDepth field value if set, zero value otherwise.
func (o *TopologyMapDataObservabilityLineageQuery) GetUpstreamDepth() float64 {
	if o == nil || o.UpstreamDepth == nil {
		var ret float64
		return ret
	}
	return *o.UpstreamDepth
}

// GetUpstreamDepthOk returns a tuple with the UpstreamDepth field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TopologyMapDataObservabilityLineageQuery) GetUpstreamDepthOk() (*float64, bool) {
	if o == nil || o.UpstreamDepth == nil {
		return nil, false
	}
	return o.UpstreamDepth, true
}

// HasUpstreamDepth returns a boolean if a field has been set.
func (o *TopologyMapDataObservabilityLineageQuery) HasUpstreamDepth() bool {
	return o != nil && o.UpstreamDepth != nil
}

// SetUpstreamDepth gets a reference to the given float64 and assigns it to the UpstreamDepth field.
func (o *TopologyMapDataObservabilityLineageQuery) SetUpstreamDepth(v float64) {
	o.UpstreamDepth = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TopologyMapDataObservabilityLineageQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	if o.DownstreamDepth != nil {
		toSerialize["downstream_depth"] = o.DownstreamDepth
	}
	if o.HiddenPlatformsFilter != nil {
		toSerialize["hidden_platforms_filter"] = o.HiddenPlatformsFilter
	}
	toSerialize["query_string"] = o.QueryString
	if o.SelectedNodeTypes != nil {
		toSerialize["selected_node_types"] = o.SelectedNodeTypes
	}
	if o.UpstreamDepth != nil {
		toSerialize["upstream_depth"] = o.UpstreamDepth
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TopologyMapDataObservabilityLineageQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource            *TopologyMapDataObservabilityLineageQueryDataSource `json:"data_source"`
		DownstreamDepth       *float64                                            `json:"downstream_depth,omitempty"`
		HiddenPlatformsFilter []string                                            `json:"hidden_platforms_filter,omitempty"`
		QueryString           *string                                             `json:"query_string"`
		SelectedNodeTypes     []string                                            `json:"selected_node_types,omitempty"`
		UpstreamDepth         *float64                                            `json:"upstream_depth,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.QueryString == nil {
		return fmt.Errorf("required field query_string missing")
	}

	hasInvalidField := false
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.DownstreamDepth = all.DownstreamDepth
	o.HiddenPlatformsFilter = all.HiddenPlatformsFilter
	o.QueryString = *all.QueryString
	o.SelectedNodeTypes = all.SelectedNodeTypes
	o.UpstreamDepth = all.UpstreamDepth

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
