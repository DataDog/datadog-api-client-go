// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyProductAnalyticsFunnelQuery Deprecated - Legacy funnel query format; no further feature updates will be made to it.
type LegacyProductAnalyticsFunnelQuery struct {
	// Data source for the query.
	DataSource LegacyProductAnalyticsFunnelQueryDataSource `json:"data_source"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Steps.
	Steps []RumFunnelStep `json:"steps"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewLegacyProductAnalyticsFunnelQuery instantiates a new LegacyProductAnalyticsFunnelQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLegacyProductAnalyticsFunnelQuery(dataSource LegacyProductAnalyticsFunnelQueryDataSource, queryString string, steps []RumFunnelStep) *LegacyProductAnalyticsFunnelQuery {
	this := LegacyProductAnalyticsFunnelQuery{}
	this.DataSource = dataSource
	this.QueryString = queryString
	this.Steps = steps
	return &this
}

// NewLegacyProductAnalyticsFunnelQueryWithDefaults instantiates a new LegacyProductAnalyticsFunnelQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLegacyProductAnalyticsFunnelQueryWithDefaults() *LegacyProductAnalyticsFunnelQuery {
	this := LegacyProductAnalyticsFunnelQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *LegacyProductAnalyticsFunnelQuery) GetDataSource() LegacyProductAnalyticsFunnelQueryDataSource {
	if o == nil {
		var ret LegacyProductAnalyticsFunnelQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *LegacyProductAnalyticsFunnelQuery) GetDataSourceOk() (*LegacyProductAnalyticsFunnelQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *LegacyProductAnalyticsFunnelQuery) SetDataSource(v LegacyProductAnalyticsFunnelQueryDataSource) {
	o.DataSource = v
}

// GetQueryString returns the QueryString field value.
func (o *LegacyProductAnalyticsFunnelQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *LegacyProductAnalyticsFunnelQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *LegacyProductAnalyticsFunnelQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSteps returns the Steps field value.
func (o *LegacyProductAnalyticsFunnelQuery) GetSteps() []RumFunnelStep {
	if o == nil {
		var ret []RumFunnelStep
		return ret
	}
	return o.Steps
}

// GetStepsOk returns a tuple with the Steps field value
// and a boolean to check if the value has been set.
func (o *LegacyProductAnalyticsFunnelQuery) GetStepsOk() (*[]RumFunnelStep, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Steps, true
}

// SetSteps sets field value.
func (o *LegacyProductAnalyticsFunnelQuery) SetSteps(v []RumFunnelStep) {
	o.Steps = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LegacyProductAnalyticsFunnelQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	toSerialize["query_string"] = o.QueryString
	toSerialize["steps"] = o.Steps
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LegacyProductAnalyticsFunnelQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource  *LegacyProductAnalyticsFunnelQueryDataSource `json:"data_source"`
		QueryString *string                                      `json:"query_string"`
		Steps       *[]RumFunnelStep                             `json:"steps"`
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
	if all.Steps == nil {
		return fmt.Errorf("required field steps missing")
	}

	hasInvalidField := false
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	o.QueryString = *all.QueryString
	o.Steps = *all.Steps

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
