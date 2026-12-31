// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricsHistogramQuery Metrics query configuration for histogram requests.
type MetricsHistogramQuery struct {
	// Widget Aggregator.
	Aggregator *WidgetAggregator `json:"aggregator,omitempty"`
	// Identifier of the BYOC (Bring Your Own Cloud) data plane to route this query to.
	// The value is a customer-defined data plane ID (e.g. `'dp-eu-central-1'`), sourced from
	// `GET /api/v2/byoc/dataplanes`. When undefined, the query is served by Datadog's default storage.
	ByocCluster *string `json:"byoc_cluster,omitempty"`
	// UUIDs of orgs to query, used when querying a different org than the one doing the querying (cross-org queries)
	CrossOrgUuids []string `json:"cross_org_uuids,omitempty"`
	// Formula And Function Metric Data Source.
	DataSource FormulaAndFunctionMetricDataSource `json:"data_source"`
	// Indicates which mode to use for a metrics histogram query
	// 'distribution_metric' - the underlying metric is a distribution-type metric, which are stored in the backend as sketches. This is used by our Distribution Metrics feature: https://docs.datadoghq.com/graphing/metrics/distributions/
	// 'pre_binned_metric' - the underlying metric is a count-type metric, whose values contain counts of data points, and the metric is tagged with information about the value boundaries for each histogram bin. This form is used by some OTel distribution metrics integrations, for example.
	HistogramMode *HistogramMode `json:"histogram_mode,omitempty"`
	// Name of the query for use in formulas.
	Name string `json:"name"`
	// Query.
	Query string `json:"query"`
	// Semantic mode for metrics queries.
	// - `native`: Only include data matching the metric name specified in the query.
	// - `combined`: Include data for the named metric as well as equivalent metrics from other naming schemes (such as OpenTelemetry).
	SemanticMode *FormulaSemanticMode `json:"semantic_mode,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewMetricsHistogramQuery instantiates a new MetricsHistogramQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMetricsHistogramQuery(dataSource FormulaAndFunctionMetricDataSource, name string, query string) *MetricsHistogramQuery {
	this := MetricsHistogramQuery{}
	this.DataSource = dataSource
	this.Name = name
	this.Query = query
	return &this
}

// NewMetricsHistogramQueryWithDefaults instantiates a new MetricsHistogramQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMetricsHistogramQueryWithDefaults() *MetricsHistogramQuery {
	this := MetricsHistogramQuery{}
	return &this
}

// GetAggregator returns the Aggregator field value if set, zero value otherwise.
func (o *MetricsHistogramQuery) GetAggregator() WidgetAggregator {
	if o == nil || o.Aggregator == nil {
		var ret WidgetAggregator
		return ret
	}
	return *o.Aggregator
}

// GetAggregatorOk returns a tuple with the Aggregator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetAggregatorOk() (*WidgetAggregator, bool) {
	if o == nil || o.Aggregator == nil {
		return nil, false
	}
	return o.Aggregator, true
}

// HasAggregator returns a boolean if a field has been set.
func (o *MetricsHistogramQuery) HasAggregator() bool {
	return o != nil && o.Aggregator != nil
}

// SetAggregator gets a reference to the given WidgetAggregator and assigns it to the Aggregator field.
func (o *MetricsHistogramQuery) SetAggregator(v WidgetAggregator) {
	o.Aggregator = &v
}

// GetByocCluster returns the ByocCluster field value if set, zero value otherwise.
func (o *MetricsHistogramQuery) GetByocCluster() string {
	if o == nil || o.ByocCluster == nil {
		var ret string
		return ret
	}
	return *o.ByocCluster
}

// GetByocClusterOk returns a tuple with the ByocCluster field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetByocClusterOk() (*string, bool) {
	if o == nil || o.ByocCluster == nil {
		return nil, false
	}
	return o.ByocCluster, true
}

// HasByocCluster returns a boolean if a field has been set.
func (o *MetricsHistogramQuery) HasByocCluster() bool {
	return o != nil && o.ByocCluster != nil
}

// SetByocCluster gets a reference to the given string and assigns it to the ByocCluster field.
func (o *MetricsHistogramQuery) SetByocCluster(v string) {
	o.ByocCluster = &v
}

// GetCrossOrgUuids returns the CrossOrgUuids field value if set, zero value otherwise.
func (o *MetricsHistogramQuery) GetCrossOrgUuids() []string {
	if o == nil || o.CrossOrgUuids == nil {
		var ret []string
		return ret
	}
	return o.CrossOrgUuids
}

// GetCrossOrgUuidsOk returns a tuple with the CrossOrgUuids field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetCrossOrgUuidsOk() (*[]string, bool) {
	if o == nil || o.CrossOrgUuids == nil {
		return nil, false
	}
	return &o.CrossOrgUuids, true
}

// HasCrossOrgUuids returns a boolean if a field has been set.
func (o *MetricsHistogramQuery) HasCrossOrgUuids() bool {
	return o != nil && o.CrossOrgUuids != nil
}

// SetCrossOrgUuids gets a reference to the given []string and assigns it to the CrossOrgUuids field.
func (o *MetricsHistogramQuery) SetCrossOrgUuids(v []string) {
	o.CrossOrgUuids = v
}

// GetDataSource returns the DataSource field value.
func (o *MetricsHistogramQuery) GetDataSource() FormulaAndFunctionMetricDataSource {
	if o == nil {
		var ret FormulaAndFunctionMetricDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetDataSourceOk() (*FormulaAndFunctionMetricDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *MetricsHistogramQuery) SetDataSource(v FormulaAndFunctionMetricDataSource) {
	o.DataSource = v
}

// GetHistogramMode returns the HistogramMode field value if set, zero value otherwise.
func (o *MetricsHistogramQuery) GetHistogramMode() HistogramMode {
	if o == nil || o.HistogramMode == nil {
		var ret HistogramMode
		return ret
	}
	return *o.HistogramMode
}

// GetHistogramModeOk returns a tuple with the HistogramMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetHistogramModeOk() (*HistogramMode, bool) {
	if o == nil || o.HistogramMode == nil {
		return nil, false
	}
	return o.HistogramMode, true
}

// HasHistogramMode returns a boolean if a field has been set.
func (o *MetricsHistogramQuery) HasHistogramMode() bool {
	return o != nil && o.HistogramMode != nil
}

// SetHistogramMode gets a reference to the given HistogramMode and assigns it to the HistogramMode field.
func (o *MetricsHistogramQuery) SetHistogramMode(v HistogramMode) {
	o.HistogramMode = &v
}

// GetName returns the Name field value.
func (o *MetricsHistogramQuery) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *MetricsHistogramQuery) SetName(v string) {
	o.Name = v
}

// GetQuery returns the Query field value.
func (o *MetricsHistogramQuery) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *MetricsHistogramQuery) SetQuery(v string) {
	o.Query = v
}

// GetSemanticMode returns the SemanticMode field value if set, zero value otherwise.
func (o *MetricsHistogramQuery) GetSemanticMode() FormulaSemanticMode {
	if o == nil || o.SemanticMode == nil {
		var ret FormulaSemanticMode
		return ret
	}
	return *o.SemanticMode
}

// GetSemanticModeOk returns a tuple with the SemanticMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MetricsHistogramQuery) GetSemanticModeOk() (*FormulaSemanticMode, bool) {
	if o == nil || o.SemanticMode == nil {
		return nil, false
	}
	return o.SemanticMode, true
}

// HasSemanticMode returns a boolean if a field has been set.
func (o *MetricsHistogramQuery) HasSemanticMode() bool {
	return o != nil && o.SemanticMode != nil
}

// SetSemanticMode gets a reference to the given FormulaSemanticMode and assigns it to the SemanticMode field.
func (o *MetricsHistogramQuery) SetSemanticMode(v FormulaSemanticMode) {
	o.SemanticMode = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o MetricsHistogramQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Aggregator != nil {
		toSerialize["aggregator"] = o.Aggregator
	}
	if o.ByocCluster != nil {
		toSerialize["byoc_cluster"] = o.ByocCluster
	}
	if o.CrossOrgUuids != nil {
		toSerialize["cross_org_uuids"] = o.CrossOrgUuids
	}
	toSerialize["data_source"] = o.DataSource
	if o.HistogramMode != nil {
		toSerialize["histogram_mode"] = o.HistogramMode
	}
	toSerialize["name"] = o.Name
	toSerialize["query"] = o.Query
	if o.SemanticMode != nil {
		toSerialize["semantic_mode"] = o.SemanticMode
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MetricsHistogramQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregator    *WidgetAggregator                   `json:"aggregator,omitempty"`
		ByocCluster   *string                             `json:"byoc_cluster,omitempty"`
		CrossOrgUuids []string                            `json:"cross_org_uuids,omitempty"`
		DataSource    *FormulaAndFunctionMetricDataSource `json:"data_source"`
		HistogramMode *HistogramMode                      `json:"histogram_mode,omitempty"`
		Name          *string                             `json:"name"`
		Query         *string                             `json:"query"`
		SemanticMode  *FormulaSemanticMode                `json:"semantic_mode,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}

	hasInvalidField := false
	if all.Aggregator != nil && !all.Aggregator.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregator = all.Aggregator
	}
	o.ByocCluster = all.ByocCluster
	o.CrossOrgUuids = all.CrossOrgUuids
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	if all.HistogramMode != nil && !all.HistogramMode.IsValid() {
		hasInvalidField = true
	} else {
		o.HistogramMode = all.HistogramMode
	}
	o.Name = *all.Name
	o.Query = *all.Query
	if all.SemanticMode != nil && !all.SemanticMode.IsValid() {
		hasInvalidField = true
	} else {
		o.SemanticMode = all.SemanticMode
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
