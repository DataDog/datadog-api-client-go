// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ProductAnalyticsCohortQuery Product Analytics Cohort Query.
type ProductAnalyticsCohortQuery struct {
	// Data source for the query.
	DataSource ProductAnalyticsCohortQueryDataSource `json:"data_source"`
	// Determine which numeric value to display
	// Absolute: the raw count of sessions as an integer
	// Percentage: The fraction of sessions relative to the first window in a cohort
	DisplayMode DisplayMode `json:"display_mode"`
	// Inclusion search.
	InclusionSearch string `json:"inclusion_search"`
	// Return search.
	ReturnSearch string `json:"return_search"`
	// Segment id.
	SegmentId *string `json:"segment_id,omitempty"`
	// Alignment behavior by window type:
	// - month is calendar aligned (months are not uniformly sized due to leap years, February, etc)
	// - week is calendar aligned (starts on Monday), rather than using the same weekday as today
	// - days are calculated relative to midnight
	WindowSize CohortWindowSize `json:"window_size"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewProductAnalyticsCohortQuery instantiates a new ProductAnalyticsCohortQuery object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewProductAnalyticsCohortQuery(dataSource ProductAnalyticsCohortQueryDataSource, displayMode DisplayMode, inclusionSearch string, returnSearch string, windowSize CohortWindowSize) *ProductAnalyticsCohortQuery {
	this := ProductAnalyticsCohortQuery{}
	this.DataSource = dataSource
	this.DisplayMode = displayMode
	this.InclusionSearch = inclusionSearch
	this.ReturnSearch = returnSearch
	this.WindowSize = windowSize
	return &this
}

// NewProductAnalyticsCohortQueryWithDefaults instantiates a new ProductAnalyticsCohortQuery object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewProductAnalyticsCohortQueryWithDefaults() *ProductAnalyticsCohortQuery {
	this := ProductAnalyticsCohortQuery{}
	return &this
}

// GetDataSource returns the DataSource field value.
func (o *ProductAnalyticsCohortQuery) GetDataSource() ProductAnalyticsCohortQueryDataSource {
	if o == nil {
		var ret ProductAnalyticsCohortQueryDataSource
		return ret
	}
	return o.DataSource
}

// GetDataSourceOk returns a tuple with the DataSource field value
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetDataSourceOk() (*ProductAnalyticsCohortQueryDataSource, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DataSource, true
}

// SetDataSource sets field value.
func (o *ProductAnalyticsCohortQuery) SetDataSource(v ProductAnalyticsCohortQueryDataSource) {
	o.DataSource = v
}

// GetDisplayMode returns the DisplayMode field value.
func (o *ProductAnalyticsCohortQuery) GetDisplayMode() DisplayMode {
	if o == nil {
		var ret DisplayMode
		return ret
	}
	return o.DisplayMode
}

// GetDisplayModeOk returns a tuple with the DisplayMode field value
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetDisplayModeOk() (*DisplayMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayMode, true
}

// SetDisplayMode sets field value.
func (o *ProductAnalyticsCohortQuery) SetDisplayMode(v DisplayMode) {
	o.DisplayMode = v
}

// GetInclusionSearch returns the InclusionSearch field value.
func (o *ProductAnalyticsCohortQuery) GetInclusionSearch() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.InclusionSearch
}

// GetInclusionSearchOk returns a tuple with the InclusionSearch field value
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetInclusionSearchOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InclusionSearch, true
}

// SetInclusionSearch sets field value.
func (o *ProductAnalyticsCohortQuery) SetInclusionSearch(v string) {
	o.InclusionSearch = v
}

// GetReturnSearch returns the ReturnSearch field value.
func (o *ProductAnalyticsCohortQuery) GetReturnSearch() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ReturnSearch
}

// GetReturnSearchOk returns a tuple with the ReturnSearch field value
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetReturnSearchOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ReturnSearch, true
}

// SetReturnSearch sets field value.
func (o *ProductAnalyticsCohortQuery) SetReturnSearch(v string) {
	o.ReturnSearch = v
}

// GetSegmentId returns the SegmentId field value if set, zero value otherwise.
func (o *ProductAnalyticsCohortQuery) GetSegmentId() string {
	if o == nil || o.SegmentId == nil {
		var ret string
		return ret
	}
	return *o.SegmentId
}

// GetSegmentIdOk returns a tuple with the SegmentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetSegmentIdOk() (*string, bool) {
	if o == nil || o.SegmentId == nil {
		return nil, false
	}
	return o.SegmentId, true
}

// HasSegmentId returns a boolean if a field has been set.
func (o *ProductAnalyticsCohortQuery) HasSegmentId() bool {
	return o != nil && o.SegmentId != nil
}

// SetSegmentId gets a reference to the given string and assigns it to the SegmentId field.
func (o *ProductAnalyticsCohortQuery) SetSegmentId(v string) {
	o.SegmentId = &v
}

// GetWindowSize returns the WindowSize field value.
func (o *ProductAnalyticsCohortQuery) GetWindowSize() CohortWindowSize {
	if o == nil {
		var ret CohortWindowSize
		return ret
	}
	return o.WindowSize
}

// GetWindowSizeOk returns a tuple with the WindowSize field value
// and a boolean to check if the value has been set.
func (o *ProductAnalyticsCohortQuery) GetWindowSizeOk() (*CohortWindowSize, bool) {
	if o == nil {
		return nil, false
	}
	return &o.WindowSize, true
}

// SetWindowSize sets field value.
func (o *ProductAnalyticsCohortQuery) SetWindowSize(v CohortWindowSize) {
	o.WindowSize = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ProductAnalyticsCohortQuery) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["data_source"] = o.DataSource
	toSerialize["display_mode"] = o.DisplayMode
	toSerialize["inclusion_search"] = o.InclusionSearch
	toSerialize["return_search"] = o.ReturnSearch
	if o.SegmentId != nil {
		toSerialize["segment_id"] = o.SegmentId
	}
	toSerialize["window_size"] = o.WindowSize
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ProductAnalyticsCohortQuery) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DataSource      *ProductAnalyticsCohortQueryDataSource `json:"data_source"`
		DisplayMode     *DisplayMode                           `json:"display_mode"`
		InclusionSearch *string                                `json:"inclusion_search"`
		ReturnSearch    *string                                `json:"return_search"`
		SegmentId       *string                                `json:"segment_id,omitempty"`
		WindowSize      *CohortWindowSize                      `json:"window_size"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DataSource == nil {
		return fmt.Errorf("required field data_source missing")
	}
	if all.DisplayMode == nil {
		return fmt.Errorf("required field display_mode missing")
	}
	if all.InclusionSearch == nil {
		return fmt.Errorf("required field inclusion_search missing")
	}
	if all.ReturnSearch == nil {
		return fmt.Errorf("required field return_search missing")
	}
	if all.WindowSize == nil {
		return fmt.Errorf("required field window_size missing")
	}

	hasInvalidField := false
	if !all.DataSource.IsValid() {
		hasInvalidField = true
	} else {
		o.DataSource = *all.DataSource
	}
	if !all.DisplayMode.IsValid() {
		hasInvalidField = true
	} else {
		o.DisplayMode = *all.DisplayMode
	}
	o.InclusionSearch = *all.InclusionSearch
	o.ReturnSearch = *all.ReturnSearch
	o.SegmentId = all.SegmentId
	if !all.WindowSize.IsValid() {
		hasInvalidField = true
	} else {
		o.WindowSize = *all.WindowSize
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
