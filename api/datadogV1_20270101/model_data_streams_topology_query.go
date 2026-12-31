// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DataStreamsTopologyQuery Data Streams Topology Query.
type DataStreamsTopologyQuery struct {
	// Data source for the query.
	DataSource DataStreamsTopologyQueryDataSource `json:"data_source"`
	// Env and hostGroup selections (supports multiple selections).
	Filters []string `json:"filters"`
	// Query string used to filter results. An empty string matches all entries.
	QueryString *string `json:"query_string,omitempty"`
	// APM service name.
	Service *string `json:"service,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewDataStreamsTopologyQuery instantiates a new DataStreamsTopologyQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDataStreamsTopologyQuery(dataSource DataStreamsTopologyQueryDataSource, filters []string) *DataStreamsTopologyQuery {
	this := DataStreamsTopologyQuery{}
	this.DataSource = dataSource
	this.Filters = filters
	return &this
}

// NewDataStreamsTopologyQueryWithDefaults instantiates a new DataStreamsTopologyQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDataStreamsTopologyQueryWithDefaults() *DataStreamsTopologyQuery {
	this := DataStreamsTopologyQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *DataStreamsTopologyQuery) GetDataSource() DataStreamsTopologyQueryDataSource {
	if o == nil {
		var ret DataStreamsTopologyQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *DataStreamsTopologyQuery) GetDataSourceOk() (*DataStreamsTopologyQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *DataStreamsTopologyQuery) SetDataSource(v DataStreamsTopologyQueryDataSource) {
	o.DataSource = v
}

// GetFilters returns the Filters field value.
func (o *DataStreamsTopologyQuery) GetFilters() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Filters
}

// GetFiltersOk returns a tuple with the Filters field value
// and a boolean to check if the value has been set.
func (o *DataStreamsTopologyQuery) GetFiltersOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Filters, true
}

// SetFilters sets field value.
func (o *DataStreamsTopologyQuery) SetFilters(v []string) {
	o.Filters = v
}

// GetQueryString returns the QueryString field value if set, zero value otherwise.
func (o *DataStreamsTopologyQuery) GetQueryString() string {
	if o == nil || o.QueryString == nil {
		var ret string
		return ret
	}
	return *o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataStreamsTopologyQuery) GetQueryStringOk() (*string, bool) {
	if o == nil || o.QueryString == nil {
		return nil, false
	}
	return o.QueryString, true
}

// HasQueryString returns a boolean if a field has been set.
func (o *DataStreamsTopologyQuery) HasQueryString() bool {
	return o != nil && o.QueryString != nil
}

// SetQueryString gets a reference to the given string and assigns it to the QueryString field.
func (o *DataStreamsTopologyQuery) SetQueryString(v string) {
	o.QueryString = &v
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *DataStreamsTopologyQuery) GetService() string {
	if o == nil || o.Service == nil {
		var ret string
		return ret
	}
	return *o.Service
}

// GetServiceOk returns a tuple with the Service field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DataStreamsTopologyQuery) GetServiceOk() (*string, bool) {
	if o == nil || o.Service == nil {
		return nil, false
	}
	return o.Service, true
}

// HasService returns a boolean if a field has been set.
func (o *DataStreamsTopologyQuery) HasService() bool {
	return o != nil && o.Service != nil
}

// SetService gets a reference to the given string and assigns it to the Service field.
func (o *DataStreamsTopologyQuery) SetService(v string) {
	o.Service = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DataStreamsTopologyQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	toSerialize["filters"] = o.Filters
	if o.QueryString != nil {
		toSerialize["query_string"] = o.QueryString
	}
	if o.Service != nil {
		toSerialize["service"] = o.Service
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DataStreamsTopologyQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource  *DataStreamsTopologyQueryDataSource `json:"data_source"`
		Filters     *[]string                           `json:"filters"`
		QueryString *string                             `json:"query_string,omitempty"`
		Service     *string                             `json:"service,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.Filters == nil {
		return fmt.Errorf("required field filters missing")
	}

	hasInvalidField := false
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.Filters = *all.Filters
	o.QueryString = all.QueryString
	o.Service = all.Service

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
