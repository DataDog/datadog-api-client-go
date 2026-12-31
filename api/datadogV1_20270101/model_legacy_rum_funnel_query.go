// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyRumFunnelQuery The legacy funnel is still used by RUM Funnel users, but no further feature updates will be made to it.
type LegacyRumFunnelQuery struct {
	// Data source for the query.
	DataSource LegacyRumFunnelQueryDataSource `json:"data_source"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Steps.
	Steps []RumFunnelStep `json:"steps"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewLegacyRumFunnelQuery instantiates a new LegacyRumFunnelQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLegacyRumFunnelQuery(dataSource LegacyRumFunnelQueryDataSource, queryString string, steps []RumFunnelStep) *LegacyRumFunnelQuery {
	this := LegacyRumFunnelQuery{}
	this.DataSource = dataSource
	this.QueryString = queryString
	this.Steps = steps
	return &this
}

// NewLegacyRumFunnelQueryWithDefaults instantiates a new LegacyRumFunnelQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLegacyRumFunnelQueryWithDefaults() *LegacyRumFunnelQuery {
	this := LegacyRumFunnelQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *LegacyRumFunnelQuery) GetDataSource() LegacyRumFunnelQueryDataSource {
	if o == nil {
		var ret LegacyRumFunnelQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *LegacyRumFunnelQuery) GetDataSourceOk() (*LegacyRumFunnelQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *LegacyRumFunnelQuery) SetDataSource(v LegacyRumFunnelQueryDataSource) {
	o.DataSource = v
}

// GetQueryString returns the QueryString field value.
func (o *LegacyRumFunnelQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *LegacyRumFunnelQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *LegacyRumFunnelQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetSteps returns the Steps field value.
func (o *LegacyRumFunnelQuery) GetSteps() []RumFunnelStep {
	if o == nil {
		var ret []RumFunnelStep
		return ret
	}
	return o.Steps
}

// GetStepsOk returns a tuple with the Steps field value
// and a boolean to check if the value has been set.
func (o *LegacyRumFunnelQuery) GetStepsOk() (*[]RumFunnelStep, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Steps, true
}

// SetSteps sets field value.
func (o *LegacyRumFunnelQuery) SetSteps(v []RumFunnelStep) {
	o.Steps = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LegacyRumFunnelQuery) MarshalJSON() ([]byte, error) {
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
func (o *LegacyRumFunnelQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource  *LegacyRumFunnelQueryDataSource `json:"data_source"`
		QueryString *string                         `json:"query_string"`
		Steps       *[]RumFunnelStep                `json:"steps"`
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
