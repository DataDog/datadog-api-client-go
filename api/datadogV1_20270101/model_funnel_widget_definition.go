// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FunnelWidgetDefinition The funnel visualization displays a funnel of user sessions that maps a sequence of view navigation and user interaction in your application.
type FunnelWidgetDefinition struct {
	// The description of the widget.
	Description *string `json:"description,omitempty"`
	// Defines how group-by are displayed in the funnel with a steps viz
	// - stacked: the group-by are displayed on a single bar on top of each other
	// - side_by_side: the group-by are displayed as a side-by-side bar chart for each step
	GroupedDisplay *FunnelGroupByDisplay `json:"grouped_display,omitempty"`
	// Optional free-form notes associated with the widget.
	Notes *string `json:"notes,omitempty"`
	// List of widget requests.
	Requests []FunnelWidgetDefinitionRequestsItem `json:"requests"`
	// Widget Time.
	Time *WidgetTime `json:"time,omitempty"`
	// Title of the widget.
	Title *string `json:"title,omitempty"`
	// Widget Text Align.
	TitleAlign *WidgetTextAlign `json:"title_align,omitempty"`
	// Size of the title.
	TitleSize *string `json:"title_size,omitempty"`
	// Type discriminator.
	Type FunnelWidgetDefinitionType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFunnelWidgetDefinition instantiates a new FunnelWidgetDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFunnelWidgetDefinition(requests []FunnelWidgetDefinitionRequestsItem, typeVar FunnelWidgetDefinitionType) *FunnelWidgetDefinition {
	this := FunnelWidgetDefinition{}
	this.Requests = requests
	this.Type = typeVar
	return &this
}

// NewFunnelWidgetDefinitionWithDefaults instantiates a new FunnelWidgetDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFunnelWidgetDefinitionWithDefaults() *FunnelWidgetDefinition {
	this := FunnelWidgetDefinition{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *FunnelWidgetDefinition) SetDescription(v string) {
	o.Description = &v
}

// GetGroupedDisplay returns the GroupedDisplay field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetGroupedDisplay() FunnelGroupByDisplay {
	if o == nil || o.GroupedDisplay == nil {
		var ret FunnelGroupByDisplay
		return ret
	}
	return *o.GroupedDisplay
}

// GetGroupedDisplayOk returns a tuple with the GroupedDisplay field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetGroupedDisplayOk() (*FunnelGroupByDisplay, bool) {
	if o == nil || o.GroupedDisplay == nil {
		return nil, false
	}
	return o.GroupedDisplay, true
}

// HasGroupedDisplay returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasGroupedDisplay() bool {
	return o != nil && o.GroupedDisplay != nil
}

// SetGroupedDisplay gets a reference to the given FunnelGroupByDisplay and assigns it to the GroupedDisplay field.
func (o *FunnelWidgetDefinition) SetGroupedDisplay(v FunnelGroupByDisplay) {
	o.GroupedDisplay = &v
}

// GetNotes returns the Notes field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetNotes() string {
	if o == nil || o.Notes == nil {
		var ret string
		return ret
	}
	return *o.Notes
}

// GetNotesOk returns a tuple with the Notes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetNotesOk() (*string, bool) {
	if o == nil || o.Notes == nil {
		return nil, false
	}
	return o.Notes, true
}

// HasNotes returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasNotes() bool {
	return o != nil && o.Notes != nil
}

// SetNotes gets a reference to the given string and assigns it to the Notes field.
func (o *FunnelWidgetDefinition) SetNotes(v string) {
	o.Notes = &v
}

// GetRequests returns the Requests field value.
func (o *FunnelWidgetDefinition) GetRequests() []FunnelWidgetDefinitionRequestsItem {
	if o == nil {
		var ret []FunnelWidgetDefinitionRequestsItem
		return ret
	}
	return o.Requests
}

// GetRequestsOk returns a tuple with the Requests field value
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetRequestsOk() (*[]FunnelWidgetDefinitionRequestsItem, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Requests, true
}

// SetRequests sets field value.
func (o *FunnelWidgetDefinition) SetRequests(v []FunnelWidgetDefinitionRequestsItem) {
	o.Requests = v
}

// GetTime returns the Time field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetTime() WidgetTime {
	if o == nil || o.Time == nil {
		var ret WidgetTime
		return ret
	}
	return *o.Time
}

// GetTimeOk returns a tuple with the Time field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetTimeOk() (*WidgetTime, bool) {
	if o == nil || o.Time == nil {
		return nil, false
	}
	return o.Time, true
}

// HasTime returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasTime() bool {
	return o != nil && o.Time != nil
}

// SetTime gets a reference to the given WidgetTime and assigns it to the Time field.
func (o *FunnelWidgetDefinition) SetTime(v WidgetTime) {
	o.Time = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *FunnelWidgetDefinition) SetTitle(v string) {
	o.Title = &v
}

// GetTitleAlign returns the TitleAlign field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetTitleAlign() WidgetTextAlign {
	if o == nil || o.TitleAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.TitleAlign
}

// GetTitleAlignOk returns a tuple with the TitleAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetTitleAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.TitleAlign == nil {
		return nil, false
	}
	return o.TitleAlign, true
}

// HasTitleAlign returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasTitleAlign() bool {
	return o != nil && o.TitleAlign != nil
}

// SetTitleAlign gets a reference to the given WidgetTextAlign and assigns it to the TitleAlign field.
func (o *FunnelWidgetDefinition) SetTitleAlign(v WidgetTextAlign) {
	o.TitleAlign = &v
}

// GetTitleSize returns the TitleSize field value if set, zero value otherwise.
func (o *FunnelWidgetDefinition) GetTitleSize() string {
	if o == nil || o.TitleSize == nil {
		var ret string
		return ret
	}
	return *o.TitleSize
}

// GetTitleSizeOk returns a tuple with the TitleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetTitleSizeOk() (*string, bool) {
	if o == nil || o.TitleSize == nil {
		return nil, false
	}
	return o.TitleSize, true
}

// HasTitleSize returns a boolean if a field has been set.
func (o *FunnelWidgetDefinition) HasTitleSize() bool {
	return o != nil && o.TitleSize != nil
}

// SetTitleSize gets a reference to the given string and assigns it to the TitleSize field.
func (o *FunnelWidgetDefinition) SetTitleSize(v string) {
	o.TitleSize = &v
}

// GetType returns the Type field value.
func (o *FunnelWidgetDefinition) GetType() FunnelWidgetDefinitionType {
	if o == nil {
		var ret FunnelWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *FunnelWidgetDefinition) GetTypeOk() (*FunnelWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *FunnelWidgetDefinition) SetType(v FunnelWidgetDefinitionType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FunnelWidgetDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.GroupedDisplay != nil {
		toSerialize["grouped_display"] = o.GroupedDisplay
	}
	if o.Notes != nil {
		toSerialize["notes"] = o.Notes
	}
	toSerialize["requests"] = o.Requests
	if o.Time != nil {
		toSerialize["time"] = o.Time
	}
	if o.Title != nil {
		toSerialize["title"] = o.Title
	}
	if o.TitleAlign != nil {
		toSerialize["title_align"] = o.TitleAlign
	}
	if o.TitleSize != nil {
		toSerialize["title_size"] = o.TitleSize
	}
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FunnelWidgetDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description    *string                               `json:"description,omitempty"`
		GroupedDisplay *FunnelGroupByDisplay                 `json:"grouped_display,omitempty"`
		Notes          *string                               `json:"notes,omitempty"`
		Requests       *[]FunnelWidgetDefinitionRequestsItem `json:"requests"`
		Time           *WidgetTime                           `json:"time,omitempty"`
		Title          *string                               `json:"title,omitempty"`
		TitleAlign     *WidgetTextAlign                      `json:"title_align,omitempty"`
		TitleSize      *string                               `json:"title_size,omitempty"`
		Type           *FunnelWidgetDefinitionType           `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Requests == nil {
		return fmt.Errorf("required field requests missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Description = all.Description
	if all.GroupedDisplay != nil && !all.GroupedDisplay.IsValid() {
		hasInvalidField = true
	} else {
		o.GroupedDisplay = all.GroupedDisplay
	}
	o.Notes = all.Notes
	o.Requests = *all.Requests
	o.Time = all.Time
	o.Title = all.Title
	if all.TitleAlign != nil && !all.TitleAlign.IsValid() {
		hasInvalidField = true
	} else {
		o.TitleAlign = all.TitleAlign
	}
	o.TitleSize = all.TitleSize
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
