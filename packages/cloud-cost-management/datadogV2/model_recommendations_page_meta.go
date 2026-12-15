// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsPageMeta Top-level JSON:API meta object for paginated cost recommendation responses.
type RecommendationsPageMeta struct {
	// Pagination metadata for a page of cost recommendations.
	Page *RecommendationsPageMetaPage `json:"page,omitempty"`
	// The status view applied to the recommendations.
	View *string `json:"view,omitempty"`
	// The time range read: the request's `from` and `to` resolved to the millisecond (a fractional
	// time rounds up), or their defaults. The range includes the events with `from` <= timestamp < `to`.
	Window *CostRecommendationWindow `json:"window,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsPageMeta instantiates a new RecommendationsPageMeta object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsPageMeta() *RecommendationsPageMeta {
	this := RecommendationsPageMeta{}
	return &this
}

// NewRecommendationsPageMetaWithDefaults instantiates a new RecommendationsPageMeta object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsPageMetaWithDefaults() *RecommendationsPageMeta {
	this := RecommendationsPageMeta{}
	return &this
}

// GetPage returns the Page field value if set, zero value otherwise.
func (o *RecommendationsPageMeta) GetPage() RecommendationsPageMetaPage {
	if o == nil || o.Page == nil {
		var ret RecommendationsPageMetaPage
		return ret
	}
	return *o.Page
}

// GetPageOk returns a tuple with the Page field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsPageMeta) GetPageOk() (*RecommendationsPageMetaPage, bool) {
	if o == nil || o.Page == nil {
		return nil, false
	}
	return o.Page, true
}

// HasPage returns a boolean if a field has been set.
func (o *RecommendationsPageMeta) HasPage() bool {
	return o != nil && o.Page != nil
}

// SetPage gets a reference to the given RecommendationsPageMetaPage and assigns it to the Page field.
func (o *RecommendationsPageMeta) SetPage(v RecommendationsPageMetaPage) {
	o.Page = &v
}

// GetView returns the View field value if set, zero value otherwise.
func (o *RecommendationsPageMeta) GetView() string {
	if o == nil || o.View == nil {
		var ret string
		return ret
	}
	return *o.View
}

// GetViewOk returns a tuple with the View field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsPageMeta) GetViewOk() (*string, bool) {
	if o == nil || o.View == nil {
		return nil, false
	}
	return o.View, true
}

// HasView returns a boolean if a field has been set.
func (o *RecommendationsPageMeta) HasView() bool {
	return o != nil && o.View != nil
}

// SetView gets a reference to the given string and assigns it to the View field.
func (o *RecommendationsPageMeta) SetView(v string) {
	o.View = &v
}

// GetWindow returns the Window field value if set, zero value otherwise.
func (o *RecommendationsPageMeta) GetWindow() CostRecommendationWindow {
	if o == nil || o.Window == nil {
		var ret CostRecommendationWindow
		return ret
	}
	return *o.Window
}

// GetWindowOk returns a tuple with the Window field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsPageMeta) GetWindowOk() (*CostRecommendationWindow, bool) {
	if o == nil || o.Window == nil {
		return nil, false
	}
	return o.Window, true
}

// HasWindow returns a boolean if a field has been set.
func (o *RecommendationsPageMeta) HasWindow() bool {
	return o != nil && o.Window != nil
}

// SetWindow gets a reference to the given CostRecommendationWindow and assigns it to the Window field.
func (o *RecommendationsPageMeta) SetWindow(v CostRecommendationWindow) {
	o.Window = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsPageMeta) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Page != nil {
		toSerialize["page"] = o.Page
	}
	if o.View != nil {
		toSerialize["view"] = o.View
	}
	if o.Window != nil {
		toSerialize["window"] = o.Window
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsPageMeta) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Page   *RecommendationsPageMetaPage `json:"page,omitempty"`
		View   *string                      `json:"view,omitempty"`
		Window *CostRecommendationWindow    `json:"window,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"page", "view", "window"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Page != nil && all.Page.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Page = all.Page
	o.View = all.View
	if all.Window != nil && all.Window.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Window = all.Window

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
