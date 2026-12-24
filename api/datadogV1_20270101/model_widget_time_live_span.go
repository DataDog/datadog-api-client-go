// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetTimeLiveSpan Widget Time Live Span.
type WidgetTimeLiveSpan struct {
	// Hide incomplete cost data.
	HideIncompleteCostData *bool `json:"hide_incomplete_cost_data,omitempty"`
	// Legacy Live Span.
	LiveSpan LegacyLiveSpan `json:"live_span"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewWidgetTimeLiveSpan instantiates a new WidgetTimeLiveSpan object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewWidgetTimeLiveSpan(liveSpan LegacyLiveSpan) *WidgetTimeLiveSpan {
	this := WidgetTimeLiveSpan{}
	this.LiveSpan = liveSpan
	return &this
}

// NewWidgetTimeLiveSpanWithDefaults instantiates a new WidgetTimeLiveSpan object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewWidgetTimeLiveSpanWithDefaults() *WidgetTimeLiveSpan {
	this := WidgetTimeLiveSpan{}
	return &this
}

// GetHideIncompleteCostData returns the HideIncompleteCostData field value if set, zero value otherwise.
func (o *WidgetTimeLiveSpan) GetHideIncompleteCostData() bool {
	if o == nil || o.HideIncompleteCostData == nil {
		var ret bool
		return ret
	}
	return *o.HideIncompleteCostData
}

// GetHideIncompleteCostDataOk returns a tuple with the HideIncompleteCostData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *WidgetTimeLiveSpan) GetHideIncompleteCostDataOk() (*bool, bool) {
	if o == nil || o.HideIncompleteCostData == nil {
		return nil, false
	}
	return o.HideIncompleteCostData, true
}

// HasHideIncompleteCostData returns a boolean if a field has been set.
func (o *WidgetTimeLiveSpan) HasHideIncompleteCostData() bool {
	return o != nil && o.HideIncompleteCostData != nil
}

// SetHideIncompleteCostData gets a reference to the given bool and assigns it to the HideIncompleteCostData field.
func (o *WidgetTimeLiveSpan) SetHideIncompleteCostData(v bool) {
	o.HideIncompleteCostData = &v
}

// GetLiveSpan returns the LiveSpan field value.
func (o *WidgetTimeLiveSpan) GetLiveSpan() LegacyLiveSpan {
	if o == nil {
		var ret LegacyLiveSpan
		return ret
	}
	return o.LiveSpan
}

// GetLiveSpanOk returns a tuple with the LiveSpan field value
// and a boolean to check if the value has been set.
func (o *WidgetTimeLiveSpan) GetLiveSpanOk() (*LegacyLiveSpan, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LiveSpan, true
}

// SetLiveSpan sets field value.
func (o *WidgetTimeLiveSpan) SetLiveSpan(v LegacyLiveSpan) {
	o.LiveSpan = v
}

// MarshalJSON serializes the struct using spec logic.
func (o WidgetTimeLiveSpan) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.HideIncompleteCostData != nil {
		toSerialize["hide_incomplete_cost_data"] = o.HideIncompleteCostData
	}
	toSerialize["live_span"] = o.LiveSpan
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *WidgetTimeLiveSpan) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		HideIncompleteCostData *bool           `json:"hide_incomplete_cost_data,omitempty"`
		LiveSpan               *LegacyLiveSpan `json:"live_span"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.LiveSpan == nil {
		return fmt.Errorf("required field live_span missing")
	}
	o.HideIncompleteCostData = all.HideIncompleteCostData
	o.LiveSpan = *all.LiveSpan

	return nil
}
