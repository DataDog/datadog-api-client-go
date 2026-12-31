// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SloListQuery Slo List Query.
type SloListQuery struct {
	// Slo List Query Display Mode.
	DisplayMode *SloListQueryDisplayMode `json:"display_mode,omitempty"`
	// Limit.
	Limit *float64 `json:"limit,omitempty"`
	// Query string used to filter results.
	QueryString string `json:"query_string"`
	// Slo List Query Rollup.
	Rollup *SloListQueryRollup `json:"rollup,omitempty"`
	// Sorting configuration for the results.
	Sort []SortPair `json:"sort,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewSloListQuery instantiates a new SloListQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSloListQuery(queryString string) *SloListQuery {
	this := SloListQuery{}
	this.QueryString = queryString
	return &this
}

// NewSloListQueryWithDefaults instantiates a new SloListQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSloListQueryWithDefaults() *SloListQuery {
	this := SloListQuery{}
	return &this
}

// GetDisplayMode returns the DisplayMode field value if set, zero value otherwise.
func (o *SloListQuery) GetDisplayMode() SloListQueryDisplayMode {
	if o == nil || o.DisplayMode == nil {
		var ret SloListQueryDisplayMode
		return ret
	}
	return *o.DisplayMode
}

// GetDisplayModeOk returns a tuple with the DisplayMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SloListQuery) GetDisplayModeOk() (*SloListQueryDisplayMode, bool) {
	if o == nil || o.DisplayMode == nil {
		return nil, false
	}
	return o.DisplayMode, true
}

// HasDisplayMode returns a boolean if a field has been set.
func (o *SloListQuery) HasDisplayMode() bool {
	return o != nil && o.DisplayMode != nil
}

// SetDisplayMode gets a reference to the given SloListQueryDisplayMode and assigns it to the DisplayMode field.
func (o *SloListQuery) SetDisplayMode(v SloListQueryDisplayMode) {
	o.DisplayMode = &v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *SloListQuery) GetLimit() float64 {
	if o == nil || o.Limit == nil {
		var ret float64
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SloListQuery) GetLimitOk() (*float64, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *SloListQuery) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given float64 and assigns it to the Limit field.
func (o *SloListQuery) SetLimit(v float64) {
	o.Limit = &v
}

// GetQueryString returns the QueryString field value.
func (o *SloListQuery) GetQueryString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryString
}

// GetQueryStringOk returns a tuple with the QueryString field value
// and a boolean to check if the value has been set.
func (o *SloListQuery) GetQueryStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryString, true
}

// SetQueryString sets field value.
func (o *SloListQuery) SetQueryString(v string) {
	o.QueryString = v
}

// GetRollup returns the Rollup field value if set, zero value otherwise.
func (o *SloListQuery) GetRollup() SloListQueryRollup {
	if o == nil || o.Rollup == nil {
		var ret SloListQueryRollup
		return ret
	}
	return *o.Rollup
}

// GetRollupOk returns a tuple with the Rollup field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SloListQuery) GetRollupOk() (*SloListQueryRollup, bool) {
	if o == nil || o.Rollup == nil {
		return nil, false
	}
	return o.Rollup, true
}

// HasRollup returns a boolean if a field has been set.
func (o *SloListQuery) HasRollup() bool {
	return o != nil && o.Rollup != nil
}

// SetRollup gets a reference to the given SloListQueryRollup and assigns it to the Rollup field.
func (o *SloListQuery) SetRollup(v SloListQueryRollup) {
	o.Rollup = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *SloListQuery) GetSort() []SortPair {
	if o == nil || o.Sort == nil {
		var ret []SortPair
		return ret
	}
	return o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SloListQuery) GetSortOk() (*[]SortPair, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return &o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *SloListQuery) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given []SortPair and assigns it to the Sort field.
func (o *SloListQuery) SetSort(v []SortPair) {
	o.Sort = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SloListQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DisplayMode != nil {
		toSerialize["display_mode"] = o.DisplayMode
	}
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	toSerialize["query_string"] = o.QueryString
	if o.Rollup != nil {
		toSerialize["rollup"] = o.Rollup
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SloListQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DisplayMode *SloListQueryDisplayMode `json:"display_mode,omitempty"`
		Limit       *float64                 `json:"limit,omitempty"`
		QueryString *string                  `json:"query_string"`
		Rollup      *SloListQueryRollup      `json:"rollup,omitempty"`
		Sort        []SortPair               `json:"sort,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.QueryString == nil {
		return fmt.Errorf("required field query_string missing")
	}

	hasInvalidField := false
	if all.DisplayMode != nil && !all.DisplayMode.IsValid() {
		hasInvalidField = true
	} else {
		o.DisplayMode = all.DisplayMode
	}
	o.Limit = all.Limit
	o.QueryString = *all.QueryString
	if all.Rollup != nil && all.Rollup.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Rollup = all.Rollup
	o.Sort = all.Sort

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
