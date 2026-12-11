// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateResponseMeta Metadata about the aggregation.
type RecommendationsAggregateResponseMeta struct {
	// True when some buckets were dropped while aggregating, so values and the choice of top buckets
	// may be approximate.
	Approximate bool `json:"approximate"`
	// Outputs of computes that have no value in any bucket.
	MissingComputes []string `json:"missing_computes"`
	// Number of recommendations matching the filter whose status changed in the last few minutes, for
	// example through a dismissal or a work item update. The buckets use the recorded status, which can
	// lag by up to about 3 minutes, so up to this many recommendations may be counted under their
	// previous status. `0` means the buckets agree with the live status. Always `0` when the time range
	// doesn't include the latest generation. When `filter` mentions status, dismissal, or work item
	// attributes (text containing `status`, `dismiss`, or `work_item`, such as `@status` or
	// `@is_dismissed`), the filter isn't applied to this count, which then covers every recently changed recommendation in the latest
	// generation of the time range, so it is an upper bound.
	RecentlyChanged int64 `json:"recently_changed"`
	// The status view applied to the recommendations.
	View string `json:"view"`
	// The time range read: the request's `from` and `to` resolved to the millisecond (a fractional
	// time rounds up), or their defaults. The range includes the events with `from` <= timestamp < `to`.
	Window CostRecommendationWindow `json:"window"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateResponseMeta instantiates a new RecommendationsAggregateResponseMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateResponseMeta(approximate bool, missingComputes []string, recentlyChanged int64, view string, window CostRecommendationWindow) *RecommendationsAggregateResponseMeta {
	this := RecommendationsAggregateResponseMeta{}
	this.Approximate = approximate
	this.MissingComputes = missingComputes
	this.RecentlyChanged = recentlyChanged
	this.View = view
	this.Window = window
	return &this
}

// NewRecommendationsAggregateResponseMetaWithDefaults instantiates a new RecommendationsAggregateResponseMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateResponseMetaWithDefaults() *RecommendationsAggregateResponseMeta {
	this := RecommendationsAggregateResponseMeta{}
	return &this
}

// GetApproximate returns the Approximate field value.
func (o *RecommendationsAggregateResponseMeta) GetApproximate() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Approximate
}

// GetApproximateOk returns a tuple with the Approximate field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseMeta) GetApproximateOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Approximate, true
}

// SetApproximate sets field value.
func (o *RecommendationsAggregateResponseMeta) SetApproximate(v bool) {
	o.Approximate = v
}

// GetMissingComputes returns the MissingComputes field value.
func (o *RecommendationsAggregateResponseMeta) GetMissingComputes() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.MissingComputes
}

// GetMissingComputesOk returns a tuple with the MissingComputes field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseMeta) GetMissingComputesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MissingComputes, true
}

// SetMissingComputes sets field value.
func (o *RecommendationsAggregateResponseMeta) SetMissingComputes(v []string) {
	o.MissingComputes = v
}

// GetRecentlyChanged returns the RecentlyChanged field value.
func (o *RecommendationsAggregateResponseMeta) GetRecentlyChanged() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.RecentlyChanged
}

// GetRecentlyChangedOk returns a tuple with the RecentlyChanged field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseMeta) GetRecentlyChangedOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RecentlyChanged, true
}

// SetRecentlyChanged sets field value.
func (o *RecommendationsAggregateResponseMeta) SetRecentlyChanged(v int64) {
	o.RecentlyChanged = v
}

// GetView returns the View field value.
func (o *RecommendationsAggregateResponseMeta) GetView() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.View
}

// GetViewOk returns a tuple with the View field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseMeta) GetViewOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.View, true
}

// SetView sets field value.
func (o *RecommendationsAggregateResponseMeta) SetView(v string) {
	o.View = v
}

// GetWindow returns the Window field value.
func (o *RecommendationsAggregateResponseMeta) GetWindow() CostRecommendationWindow {
	if o == nil {
		var ret CostRecommendationWindow
		return ret
	}
	return o.Window
}

// GetWindowOk returns a tuple with the Window field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateResponseMeta) GetWindowOk() (*CostRecommendationWindow, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Window, true
}

// SetWindow sets field value.
func (o *RecommendationsAggregateResponseMeta) SetWindow(v CostRecommendationWindow) {
	o.Window = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateResponseMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["approximate"] = o.Approximate
	toSerialize["missing_computes"] = o.MissingComputes
	toSerialize["recently_changed"] = o.RecentlyChanged
	toSerialize["view"] = o.View
	toSerialize["window"] = o.Window

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateResponseMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Approximate     *bool                     `json:"approximate"`
		MissingComputes *[]string                 `json:"missing_computes"`
		RecentlyChanged *int64                    `json:"recently_changed"`
		View            *string                   `json:"view"`
		Window          *CostRecommendationWindow `json:"window"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Approximate == nil {
		return fmt.Errorf("required field approximate missing")
	}
	if all.MissingComputes == nil {
		return fmt.Errorf("required field missing_computes missing")
	}
	if all.RecentlyChanged == nil {
		return fmt.Errorf("required field recently_changed missing")
	}
	if all.View == nil {
		return fmt.Errorf("required field view missing")
	}
	if all.Window == nil {
		return fmt.Errorf("required field window missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"approximate", "missing_computes", "recently_changed", "view", "window"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Approximate = *all.Approximate
	o.MissingComputes = *all.MissingComputes
	o.RecentlyChanged = *all.RecentlyChanged
	o.View = *all.View
	if all.Window.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Window = *all.Window

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
