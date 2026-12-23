// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorFormulaAndFunctionApmMetricQueryDefinition A formula and functions APM metric query.
type MonitorFormulaAndFunctionApmMetricQueryDefinition struct {
	// Data source for APM metric queries.
	DataSource MonitorFormulaAndFunctionApmMetricDataSource `json:"data_source"`
	// List of tags to group by.
	GroupBy []string `json:"group_by,omitempty"`
	// Name of the query for use in formulas.
	Name string `json:"name"`
	// Operation mode used for aggregate operation values.
	OperationMode *MonitorFormulaAndFunctionApmMetricOperationMode `json:"operation_mode,omitempty"`
	// Name of the operation on the service. Must not be set when `operation_mode` is set.
	OperationName *string `json:"operation_name,omitempty"`
	// Query filter to apply to the APM metric query.
	QueryFilter *string `json:"query_filter,omitempty"`
	// Hash of the resource name. Use this field to identify the resource instead of `resource_name`.
	ResourceHash *string `json:"resource_hash,omitempty"`
	// Name of the APM resource to query.
	ResourceName *string `json:"resource_name,omitempty"`
	// Name of the APM service to query.
	Service *string `json:"service,omitempty"`
	// Span kind to query. Required when `operation_mode` is `union`. Must not be set when `operation_mode` is `primary`.
	SpanKind *MonitorFormulaAndFunctionApmMetricSpanKind `json:"span_kind,omitempty"`
	// Statistic to compute for an APM metric query.
	Stat MonitorFormulaAndFunctionApmMetricStat `json:"stat"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewMonitorFormulaAndFunctionApmMetricQueryDefinition instantiates a new MonitorFormulaAndFunctionApmMetricQueryDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMonitorFormulaAndFunctionApmMetricQueryDefinition(dataSource MonitorFormulaAndFunctionApmMetricDataSource, name string, stat MonitorFormulaAndFunctionApmMetricStat) *MonitorFormulaAndFunctionApmMetricQueryDefinition {
	this := MonitorFormulaAndFunctionApmMetricQueryDefinition{}
	this.DataSource = dataSource
	this.Name = name
	this.Stat = stat
	return &this
}

// NewMonitorFormulaAndFunctionApmMetricQueryDefinitionWithDefaults instantiates a new MonitorFormulaAndFunctionApmMetricQueryDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMonitorFormulaAndFunctionApmMetricQueryDefinitionWithDefaults() *MonitorFormulaAndFunctionApmMetricQueryDefinition {
	this := MonitorFormulaAndFunctionApmMetricQueryDefinition{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetDataSource() MonitorFormulaAndFunctionApmMetricDataSource {
	if o == nil {
		var ret MonitorFormulaAndFunctionApmMetricDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetDataSourceOk() (*MonitorFormulaAndFunctionApmMetricDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetDataSource(v MonitorFormulaAndFunctionApmMetricDataSource) {
	o.DataSource = v
}

// GetGroupBy returns the GroupBy field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetGroupBy() []string {
	if o == nil || o.GroupBy == nil {
		var ret []string
		return ret
	}
	return o.GroupBy
}

// GetGroupByOk returns a tuple with the GroupBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetGroupByOk() (*[]string, bool) {
	if o == nil || o.GroupBy == nil {
		return nil, false
	}
	return &o.GroupBy, true
}

// HasGroupBy returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasGroupBy() bool {
	return o != nil && o.GroupBy != nil
}

// SetGroupBy gets a reference to the given []string and assigns it to the GroupBy field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetGroupBy(v []string) {
	o.GroupBy = v
}

// GetName returns the Name field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetName(v string) {
	o.Name = v
}

// GetOperationMode returns the OperationMode field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetOperationMode() MonitorFormulaAndFunctionApmMetricOperationMode {
	if o == nil || o.OperationMode == nil {
		var ret MonitorFormulaAndFunctionApmMetricOperationMode
		return ret
	}
	return *o.OperationMode
}

// GetOperationModeOk returns a tuple with the OperationMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetOperationModeOk() (*MonitorFormulaAndFunctionApmMetricOperationMode, bool) {
	if o == nil || o.OperationMode == nil {
		return nil, false
	}
	return o.OperationMode, true
}

// HasOperationMode returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasOperationMode() bool {
	return o != nil && o.OperationMode != nil
}

// SetOperationMode gets a reference to the given MonitorFormulaAndFunctionApmMetricOperationMode and assigns it to the OperationMode field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetOperationMode(v MonitorFormulaAndFunctionApmMetricOperationMode) {
	o.OperationMode = &v
}

// GetOperationName returns the OperationName field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetOperationName() string {
	if o == nil || o.OperationName == nil {
		var ret string
		return ret
	}
	return *o.OperationName
}

// GetOperationNameOk returns a tuple with the OperationName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetOperationNameOk() (*string, bool) {
	if o == nil || o.OperationName == nil {
		return nil, false
	}
	return o.OperationName, true
}

// HasOperationName returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasOperationName() bool {
	return o != nil && o.OperationName != nil
}

// SetOperationName gets a reference to the given string and assigns it to the OperationName field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetOperationName(v string) {
	o.OperationName = &v
}

// GetQueryFilter returns the QueryFilter field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetQueryFilter() string {
	if o == nil || o.QueryFilter == nil {
		var ret string
		return ret
	}
	return *o.QueryFilter
}

// GetQueryFilterOk returns a tuple with the QueryFilter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetQueryFilterOk() (*string, bool) {
	if o == nil || o.QueryFilter == nil {
		return nil, false
	}
	return o.QueryFilter, true
}

// HasQueryFilter returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasQueryFilter() bool {
	return o != nil && o.QueryFilter != nil
}

// SetQueryFilter gets a reference to the given string and assigns it to the QueryFilter field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetQueryFilter(v string) {
	o.QueryFilter = &v
}

// GetResourceHash returns the ResourceHash field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetResourceHash() string {
	if o == nil || o.ResourceHash == nil {
		var ret string
		return ret
	}
	return *o.ResourceHash
}

// GetResourceHashOk returns a tuple with the ResourceHash field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetResourceHashOk() (*string, bool) {
	if o == nil || o.ResourceHash == nil {
		return nil, false
	}
	return o.ResourceHash, true
}

// HasResourceHash returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasResourceHash() bool {
	return o != nil && o.ResourceHash != nil
}

// SetResourceHash gets a reference to the given string and assigns it to the ResourceHash field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetResourceHash(v string) {
	o.ResourceHash = &v
}

// GetResourceName returns the ResourceName field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetResourceName() string {
	if o == nil || o.ResourceName == nil {
		var ret string
		return ret
	}
	return *o.ResourceName
}

// GetResourceNameOk returns a tuple with the ResourceName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetResourceNameOk() (*string, bool) {
	if o == nil || o.ResourceName == nil {
		return nil, false
	}
	return o.ResourceName, true
}

// HasResourceName returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasResourceName() bool {
	return o != nil && o.ResourceName != nil
}

// SetResourceName gets a reference to the given string and assigns it to the ResourceName field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetResourceName(v string) {
	o.ResourceName = &v
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetService() string {
	if o == nil || o.Service == nil {
		var ret string
		return ret
	}
	return *o.Service
}

// GetServiceOk returns a tuple with the Service field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetServiceOk() (*string, bool) {
	if o == nil || o.Service == nil {
		return nil, false
	}
	return o.Service, true
}

// HasService returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasService() bool {
	return o != nil && o.Service != nil
}

// SetService gets a reference to the given string and assigns it to the Service field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetService(v string) {
	o.Service = &v
}

// GetSpanKind returns the SpanKind field value if set, zero value otherwise.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetSpanKind() MonitorFormulaAndFunctionApmMetricSpanKind {
	if o == nil || o.SpanKind == nil {
		var ret MonitorFormulaAndFunctionApmMetricSpanKind
		return ret
	}
	return *o.SpanKind
}

// GetSpanKindOk returns a tuple with the SpanKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetSpanKindOk() (*MonitorFormulaAndFunctionApmMetricSpanKind, bool) {
	if o == nil || o.SpanKind == nil {
		return nil, false
	}
	return o.SpanKind, true
}

// HasSpanKind returns a boolean if a field has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) HasSpanKind() bool {
	return o != nil && o.SpanKind != nil
}

// SetSpanKind gets a reference to the given MonitorFormulaAndFunctionApmMetricSpanKind and assigns it to the SpanKind field.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetSpanKind(v MonitorFormulaAndFunctionApmMetricSpanKind) {
	o.SpanKind = &v
}

// GetStat returns the Stat field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetStat() MonitorFormulaAndFunctionApmMetricStat {
	if o == nil {
		var ret MonitorFormulaAndFunctionApmMetricStat
		return ret
	}
	return o.Stat
}

// GetStatOk returns a tuple with the Stat field value
// and a boolean to check if the value has been set.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) GetStatOk() (*MonitorFormulaAndFunctionApmMetricStat, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Stat, true
}

// SetStat sets field value.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) SetStat(v MonitorFormulaAndFunctionApmMetricStat) {
	o.Stat = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MonitorFormulaAndFunctionApmMetricQueryDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	if o.GroupBy != nil {
		toSerialize["group_by"] = o.GroupBy
	}
	toSerialize["name"] = o.Name
	if o.OperationMode != nil {
		toSerialize["operation_mode"] = o.OperationMode
	}
	if o.OperationName != nil {
		toSerialize["operation_name"] = o.OperationName
	}
	if o.QueryFilter != nil {
		toSerialize["query_filter"] = o.QueryFilter
	}
	if o.ResourceHash != nil {
		toSerialize["resource_hash"] = o.ResourceHash
	}
	if o.ResourceName != nil {
		toSerialize["resource_name"] = o.ResourceName
	}
	if o.Service != nil {
		toSerialize["service"] = o.Service
	}
	if o.SpanKind != nil {
		toSerialize["span_kind"] = o.SpanKind
	}
	toSerialize["stat"] = o.Stat

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MonitorFormulaAndFunctionApmMetricQueryDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource    *MonitorFormulaAndFunctionApmMetricDataSource    `json:"data_source"`
		GroupBy       []string                                         `json:"group_by,omitempty"`
		Name          *string                                          `json:"name"`
		OperationMode *MonitorFormulaAndFunctionApmMetricOperationMode `json:"operation_mode,omitempty"`
		OperationName *string                                          `json:"operation_name,omitempty"`
		QueryFilter   *string                                          `json:"query_filter,omitempty"`
		ResourceHash  *string                                          `json:"resource_hash,omitempty"`
		ResourceName  *string                                          `json:"resource_name,omitempty"`
		Service       *string                                          `json:"service,omitempty"`
		SpanKind      *MonitorFormulaAndFunctionApmMetricSpanKind      `json:"span_kind,omitempty"`
		Stat          *MonitorFormulaAndFunctionApmMetricStat          `json:"stat"`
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
	if all.Stat == nil {
		return fmt.Errorf("required field stat missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"data_source", "group_by", "name", "operation_mode", "operation_name", "query_filter", "resource_hash", "resource_name", "service", "span_kind", "stat"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.GroupBy = all.GroupBy
	o.Name = *all.Name
	if all.OperationMode != nil && !all.OperationMode.IsValid() {
		hasInvalidField = true
	} else {
		o.OperationMode = all.OperationMode
	}
	o.OperationName = all.OperationName
	o.QueryFilter = all.QueryFilter
	o.ResourceHash = all.ResourceHash
	o.ResourceName = all.ResourceName
	o.Service = all.Service
	if all.SpanKind != nil && !all.SpanKind.IsValid() {
		hasInvalidField = true
	} else {
		o.SpanKind = all.SpanKind
	}
	if !all.Stat.IsValid() {
		hasInvalidField = true
	} else {
		o.Stat = *all.Stat
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
