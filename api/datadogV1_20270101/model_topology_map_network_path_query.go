// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapNetworkPathQuery Topology Map Network Path Query.
type TopologyMapNetworkPathQuery struct {
	// Data source for the query.
	DataSource TopologyMapNetworkPathQueryDataSource `json:"data_source"`
	// Group bys.
	GroupBys []string `json:"group_bys"`
	// Latency thresholds for coloring edges by latency
	// Currently supported values are [warning, critical]
	LatencyThresholds []float64 `json:"latency_thresholds"`
	// Events syntax query string used for topology map data fetching.
	// At read time, the topology map combines this value with a query built
	// from any pinned `test_ids`.
	QueryString string `json:"query_string"`
	// Test ids.
	TestIds []TopologyMapNetworkPathQueryTestIdsItem `json:"test_ids,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTopologyMapNetworkPathQuery instantiates a new TopologyMapNetworkPathQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTopologyMapNetworkPathQuery(dataSource TopologyMapNetworkPathQueryDataSource, groupBys []string, latencyThresholds []float64, queryString string) *TopologyMapNetworkPathQuery {
	this := TopologyMapNetworkPathQuery{}
	this.DataSource = dataSource
	this.GroupBys = groupBys
	this.LatencyThresholds = latencyThresholds
	this.QueryString = queryString
	return &this
}

// NewTopologyMapNetworkPathQueryWithDefaults instantiates a new TopologyMapNetworkPathQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTopologyMapNetworkPathQueryWithDefaults() *TopologyMapNetworkPathQuery {
	this := TopologyMapNetworkPathQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *TopologyMapNetworkPathQuery) GetDataSource() TopologyMapNetworkPathQueryDataSource {
	if o == nil {
		var ret TopologyMapNetworkPathQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQuery) GetDataSourceOk() (*TopologyMapNetworkPathQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *TopologyMapNetworkPathQuery) SetDataSource(v TopologyMapNetworkPathQueryDataSource) {
	o.DataSource = v
}

// GetGroupBys returns the GroupBys field value.
func (o *TopologyMapNetworkPathQuery) GetGroupBys() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.GroupBys
}

// GetGroupBysOk returns a tuple with the GroupBys field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQuery) GetGroupBysOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupBys, true
}

// SetGroupBys sets field value.
func (o *TopologyMapNetworkPathQuery) SetGroupBys(v []string) {
	o.GroupBys = v
}

// GetLatencyThresholds returns the LatencyThresholds field value.
func (o *TopologyMapNetworkPathQuery) GetLatencyThresholds() []float64 {
	if o == nil {
		var ret []float64
		return ret
	}
	return o.LatencyThresholds
}

// GetLatencyThresholdsOk returns a tuple with the LatencyThresholds field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQuery) GetLatencyThresholdsOk() (*[]float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LatencyThresholds, true
}

// SetLatencyThresholds sets field value.
func (o *TopologyMapNetworkPathQuery) SetLatencyThresholds(v []float64) {
	o.LatencyThresholds = v
}

// GetQueryString returns the QueryString field value.
func (o *TopologyMapNetworkPathQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *TopologyMapNetworkPathQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetTestIds returns the TestIds field value if set, zero value otherwise.
func (o *TopologyMapNetworkPathQuery) GetTestIds() []TopologyMapNetworkPathQueryTestIdsItem {
	if o == nil || o.TestIds == nil {
		var ret []TopologyMapNetworkPathQueryTestIdsItem
		return ret
	}
	return o.TestIds
}

// GetTestIdsOk returns a tuple with the TestIds field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TopologyMapNetworkPathQuery) GetTestIdsOk() (*[]TopologyMapNetworkPathQueryTestIdsItem, bool) {
	if o == nil || o.TestIds == nil {
		return nil, false
	}
	return &o.TestIds, true
}

// HasTestIds returns a boolean if a field has been set.
func (o *TopologyMapNetworkPathQuery) HasTestIds() bool {
	return o != nil && o.TestIds != nil
}

// SetTestIds gets a reference to the given []TopologyMapNetworkPathQueryTestIdsItem and assigns it to the TestIds field.
func (o *TopologyMapNetworkPathQuery) SetTestIds(v []TopologyMapNetworkPathQueryTestIdsItem) {
	o.TestIds = v
}

// MarshalJSON serializes the struct using spec logic.
func (o TopologyMapNetworkPathQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	toSerialize["group_bys"] = o.GroupBys
	toSerialize["latency_thresholds"] = o.LatencyThresholds
	toSerialize["query_string"] = o.QueryString
	if o.TestIds != nil {
		toSerialize["test_ids"] = o.TestIds
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TopologyMapNetworkPathQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource        *TopologyMapNetworkPathQueryDataSource   `json:"data_source"`
		GroupBys          *[]string                                `json:"group_bys"`
		LatencyThresholds *[]float64                               `json:"latency_thresholds"`
		QueryString       *string                                  `json:"query_string"`
		TestIds           []TopologyMapNetworkPathQueryTestIdsItem `json:"test_ids,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.GroupBys == nil {
		return fmt.Errorf("required field group_bys missing")
	}
	if all.LatencyThresholds == nil {
		return fmt.Errorf("required field latency_thresholds missing")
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
	o.GroupBys = *all.GroupBys
	o.LatencyThresholds = *all.LatencyThresholds
	o.QueryString = *all.QueryString
	o.TestIds = all.TestIds

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
