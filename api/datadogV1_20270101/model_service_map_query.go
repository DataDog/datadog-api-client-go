// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ServiceMapQuery Service Map Query.
type ServiceMapQuery struct {
	// Data source for the query.
	DataSource ServiceMapQueryDataSource `json:"data_source"`
	// Env and hostGroup selections (supports single selection only).
	Filters []string `json:"filters"`
	// Query string used to filter results. An empty string matches all entries; `service_map` only supports `service`.
	QueryString *string `json:"query_string,omitempty"`
	// APM service name.
	Service *string `json:"service,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewServiceMapQuery instantiates a new ServiceMapQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewServiceMapQuery(dataSource ServiceMapQueryDataSource, filters []string) *ServiceMapQuery {
	this := ServiceMapQuery{}
	this.DataSource = dataSource
	this.Filters = filters
	return &this
}

// NewServiceMapQueryWithDefaults instantiates a new ServiceMapQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewServiceMapQueryWithDefaults() *ServiceMapQuery {
	this := ServiceMapQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *ServiceMapQuery) GetDataSource() ServiceMapQueryDataSource {
	if o == nil {
		var ret ServiceMapQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *ServiceMapQuery) GetDataSourceOk() (*ServiceMapQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *ServiceMapQuery) SetDataSource(v ServiceMapQueryDataSource) {
	o.DataSource = v
}

// GetFilters returns the Filters field value.
func (o *ServiceMapQuery) GetFilters() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Filters
}

// GetFiltersOk returns a tuple with the Filters field value
// and a boolean to check if the value has been set.
func (o *ServiceMapQuery) GetFiltersOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Filters, true
}

// SetFilters sets field value.
func (o *ServiceMapQuery) SetFilters(v []string) {
	o.Filters = v
}

// GetQueryString returns the QueryString field value if set, zero value otherwise.
func (o *ServiceMapQuery) GetQueryString() string {
	if o == nil || o.QueryString == nil {
		var ret string
		return ret
	}
	return *o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceMapQuery) GetQueryStringOk() (*string, bool) {
	if o == nil || o.QueryString == nil {
		return nil, false
	}
	return o.QueryString, true
}

// HasQueryString returns a boolean if a field has been set.
func (o *ServiceMapQuery) HasQueryString() bool {
	return o != nil && o.QueryString != nil
}

// SetQueryString gets a reference to the given string and assigns it to the QueryString field.
func (o *ServiceMapQuery) SetQueryString(v string) {
	o.QueryString = &v
}

// GetService returns the Service field value if set, zero value otherwise.
func (o *ServiceMapQuery) GetService() string {
	if o == nil || o.Service == nil {
		var ret string
		return ret
	}
	return *o.Service
}

// GetServiceOk returns a tuple with the Service field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ServiceMapQuery) GetServiceOk() (*string, bool) {
	if o == nil || o.Service == nil {
		return nil, false
	}
	return o.Service, true
}

// HasService returns a boolean if a field has been set.
func (o *ServiceMapQuery) HasService() bool {
	return o != nil && o.Service != nil
}

// SetService gets a reference to the given string and assigns it to the Service field.
func (o *ServiceMapQuery) SetService(v string) {
	o.Service = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ServiceMapQuery) MarshalJSON() ([]byte, error) {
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
func (o *ServiceMapQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource  *ServiceMapQueryDataSource `json:"data_source"`
		Filters     *[]string                  `json:"filters"`
		QueryString *string                    `json:"query_string,omitempty"`
		Service     *string                    `json:"service,omitempty"`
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
