// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SLOWidgetDefinition Use the SLO and uptime widget to track your SLOs (Service Level Objectives) and uptime on dashboards.
type SLOWidgetDefinition struct {
	// Additional query filters.
	AdditionalQueryFilters *string `json:"additional_query_filters,omitempty"`
	// The description of the widget.
	Description *string `json:"description,omitempty"`
	// Global time target.
	GlobalTimeTarget *string `json:"global_time_target,omitempty"`
	// Optional free-form notes associated with the widget.
	Notes *string `json:"notes,omitempty"`
	// Show error budget.
	ShowErrorBudget bool `json:"show_error_budget"`
	// Slo id.
	SloId datadog.NullableString `json:"slo_id"`
	// Widget Time.
	Time *WidgetTime `json:"time,omitempty"`
	// Time windows.
	TimeWindows []SloWidgetTimeWindow `json:"time_windows"`
	// Title of the widget.
	Title *string `json:"title,omitempty"`
	// Widget Text Align.
	TitleAlign *WidgetTextAlign `json:"title_align,omitempty"`
	// Size of the title.
	TitleSize *string `json:"title_size,omitempty"`
	// Type discriminator.
	Type SLOWidgetDefinitionType `json:"type"`
	// Slo Widget View Mode.
	ViewMode SloWidgetViewMode `json:"view_mode"`
	// SLOWidget Definition View Type.
	ViewType SLOWidgetDefinitionViewType `json:"view_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewSLOWidgetDefinition instantiates a new SLOWidgetDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSLOWidgetDefinition(showErrorBudget bool, sloId datadog.NullableString, timeWindows []SloWidgetTimeWindow, typeVar SLOWidgetDefinitionType, viewMode SloWidgetViewMode, viewType SLOWidgetDefinitionViewType) *SLOWidgetDefinition {
	this := SLOWidgetDefinition{}
	this.ShowErrorBudget = showErrorBudget
	this.SloId = sloId
	this.TimeWindows = timeWindows
	this.Type = typeVar
	this.ViewMode = viewMode
	this.ViewType = viewType
	return &this
}

// NewSLOWidgetDefinitionWithDefaults instantiates a new SLOWidgetDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSLOWidgetDefinitionWithDefaults() *SLOWidgetDefinition {
	this := SLOWidgetDefinition{}
	return &this
}

// GetAdditionalQueryFilters returns the AdditionalQueryFilters field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetAdditionalQueryFilters() string {
	if o == nil || o.AdditionalQueryFilters == nil {
		var ret string
		return ret
	}
	return *o.AdditionalQueryFilters
}

// GetAdditionalQueryFiltersOk returns a tuple with the AdditionalQueryFilters field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetAdditionalQueryFiltersOk() (*string, bool) {
	if o == nil || o.AdditionalQueryFilters == nil {
		return nil, false
	}
	return o.AdditionalQueryFilters, true
}

// HasAdditionalQueryFilters returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasAdditionalQueryFilters() bool {
	return o != nil && o.AdditionalQueryFilters != nil
}

// SetAdditionalQueryFilters gets a reference to the given string and assigns it to the AdditionalQueryFilters field.
func (o *SLOWidgetDefinition) SetAdditionalQueryFilters(v string) {
	o.AdditionalQueryFilters = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SLOWidgetDefinition) SetDescription(v string) {
	o.Description = &v
}

// GetGlobalTimeTarget returns the GlobalTimeTarget field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetGlobalTimeTarget() string {
	if o == nil || o.GlobalTimeTarget == nil {
		var ret string
		return ret
	}
	return *o.GlobalTimeTarget
}

// GetGlobalTimeTargetOk returns a tuple with the GlobalTimeTarget field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetGlobalTimeTargetOk() (*string, bool) {
	if o == nil || o.GlobalTimeTarget == nil {
		return nil, false
	}
	return o.GlobalTimeTarget, true
}

// HasGlobalTimeTarget returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasGlobalTimeTarget() bool {
	return o != nil && o.GlobalTimeTarget != nil
}

// SetGlobalTimeTarget gets a reference to the given string and assigns it to the GlobalTimeTarget field.
func (o *SLOWidgetDefinition) SetGlobalTimeTarget(v string) {
	o.GlobalTimeTarget = &v
}

// GetNotes returns the Notes field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetNotes() string {
	if o == nil || o.Notes == nil {
		var ret string
		return ret
	}
	return *o.Notes
}

// GetNotesOk returns a tuple with the Notes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetNotesOk() (*string, bool) {
	if o == nil || o.Notes == nil {
		return nil, false
	}
	return o.Notes, true
}

// HasNotes returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasNotes() bool {
	return o != nil && o.Notes != nil
}

// SetNotes gets a reference to the given string and assigns it to the Notes field.
func (o *SLOWidgetDefinition) SetNotes(v string) {
	o.Notes = &v
}

// GetShowErrorBudget returns the ShowErrorBudget field value.
func (o *SLOWidgetDefinition) GetShowErrorBudget() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ShowErrorBudget
}

// GetShowErrorBudgetOk returns a tuple with the ShowErrorBudget field value
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetShowErrorBudgetOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ShowErrorBudget, true
}

// SetShowErrorBudget sets field value.
func (o *SLOWidgetDefinition) SetShowErrorBudget(v bool) {
	o.ShowErrorBudget = v
}

// GetSloId returns the SloId field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *SLOWidgetDefinition) GetSloId() string {
	if o == nil || o.SloId.Get() == nil {
		var ret string
		return ret
	}
	return *o.SloId.Get()
}

// GetSloIdOk returns a tuple with the SloId field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SLOWidgetDefinition) GetSloIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.SloId.Get(), o.SloId.IsSet()
}

// SetSloId sets field value.
func (o *SLOWidgetDefinition) SetSloId(v string) {
	o.SloId.Set(&v)
}

// GetTime returns the Time field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetTime() WidgetTime {
	if o == nil || o.Time == nil {
		var ret WidgetTime
		return ret
	}
	return *o.Time
}

// GetTimeOk returns a tuple with the Time field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTimeOk() (*WidgetTime, bool) {
	if o == nil || o.Time == nil {
		return nil, false
	}
	return o.Time, true
}

// HasTime returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasTime() bool {
	return o != nil && o.Time != nil
}

// SetTime gets a reference to the given WidgetTime and assigns it to the Time field.
func (o *SLOWidgetDefinition) SetTime(v WidgetTime) {
	o.Time = &v
}

// GetTimeWindows returns the TimeWindows field value.
func (o *SLOWidgetDefinition) GetTimeWindows() []SloWidgetTimeWindow {
	if o == nil {
		var ret []SloWidgetTimeWindow
		return ret
	}
	return o.TimeWindows
}

// GetTimeWindowsOk returns a tuple with the TimeWindows field value
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTimeWindowsOk() (*[]SloWidgetTimeWindow, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TimeWindows, true
}

// SetTimeWindows sets field value.
func (o *SLOWidgetDefinition) SetTimeWindows(v []SloWidgetTimeWindow) {
	o.TimeWindows = v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *SLOWidgetDefinition) SetTitle(v string) {
	o.Title = &v
}

// GetTitleAlign returns the TitleAlign field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetTitleAlign() WidgetTextAlign {
	if o == nil || o.TitleAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.TitleAlign
}

// GetTitleAlignOk returns a tuple with the TitleAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTitleAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.TitleAlign == nil {
		return nil, false
	}
	return o.TitleAlign, true
}

// HasTitleAlign returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasTitleAlign() bool {
	return o != nil && o.TitleAlign != nil
}

// SetTitleAlign gets a reference to the given WidgetTextAlign and assigns it to the TitleAlign field.
func (o *SLOWidgetDefinition) SetTitleAlign(v WidgetTextAlign) {
	o.TitleAlign = &v
}

// GetTitleSize returns the TitleSize field value if set, zero value otherwise.
func (o *SLOWidgetDefinition) GetTitleSize() string {
	if o == nil || o.TitleSize == nil {
		var ret string
		return ret
	}
	return *o.TitleSize
}

// GetTitleSizeOk returns a tuple with the TitleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTitleSizeOk() (*string, bool) {
	if o == nil || o.TitleSize == nil {
		return nil, false
	}
	return o.TitleSize, true
}

// HasTitleSize returns a boolean if a field has been set.
func (o *SLOWidgetDefinition) HasTitleSize() bool {
	return o != nil && o.TitleSize != nil
}

// SetTitleSize gets a reference to the given string and assigns it to the TitleSize field.
func (o *SLOWidgetDefinition) SetTitleSize(v string) {
	o.TitleSize = &v
}

// GetType returns the Type field value.
func (o *SLOWidgetDefinition) GetType() SLOWidgetDefinitionType {
	if o == nil {
		var ret SLOWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetTypeOk() (*SLOWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *SLOWidgetDefinition) SetType(v SLOWidgetDefinitionType) {
	o.Type = v
}

// GetViewMode returns the ViewMode field value.
func (o *SLOWidgetDefinition) GetViewMode() SloWidgetViewMode {
	if o == nil {
		var ret SloWidgetViewMode
		return ret
	}
	return o.ViewMode
}

// GetViewModeOk returns a tuple with the ViewMode field value
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetViewModeOk() (*SloWidgetViewMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ViewMode, true
}

// SetViewMode sets field value.
func (o *SLOWidgetDefinition) SetViewMode(v SloWidgetViewMode) {
	o.ViewMode = v
}

// GetViewType returns the ViewType field value.
func (o *SLOWidgetDefinition) GetViewType() SLOWidgetDefinitionViewType {
	if o == nil {
		var ret SLOWidgetDefinitionViewType
		return ret
	}
	return o.ViewType
}

// GetViewTypeOk returns a tuple with the ViewType field value
// and a boolean to check if the value has been set.
func (o *SLOWidgetDefinition) GetViewTypeOk() (*SLOWidgetDefinitionViewType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ViewType, true
}

// SetViewType sets field value.
func (o *SLOWidgetDefinition) SetViewType(v SLOWidgetDefinitionViewType) {
	o.ViewType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SLOWidgetDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.AdditionalQueryFilters != nil {
		toSerialize["additional_query_filters"] = o.AdditionalQueryFilters
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.GlobalTimeTarget != nil {
		toSerialize["global_time_target"] = o.GlobalTimeTarget
	}
	if o.Notes != nil {
		toSerialize["notes"] = o.Notes
	}
	toSerialize["show_error_budget"] = o.ShowErrorBudget
	toSerialize["slo_id"] = o.SloId.Get()
	if o.Time != nil {
		toSerialize["time"] = o.Time
	}
	toSerialize["time_windows"] = o.TimeWindows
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
	toSerialize["view_mode"] = o.ViewMode
	toSerialize["view_type"] = o.ViewType
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SLOWidgetDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AdditionalQueryFilters *string                      `json:"additional_query_filters,omitempty"`
		Description            *string                      `json:"description,omitempty"`
		GlobalTimeTarget       *string                      `json:"global_time_target,omitempty"`
		Notes                  *string                      `json:"notes,omitempty"`
		ShowErrorBudget        *bool                        `json:"show_error_budget"`
		SloId                  datadog.NullableString       `json:"slo_id"`
		Time                   *WidgetTime                  `json:"time,omitempty"`
		TimeWindows            *[]SloWidgetTimeWindow       `json:"time_windows"`
		Title                  *string                      `json:"title,omitempty"`
		TitleAlign             *WidgetTextAlign             `json:"title_align,omitempty"`
		TitleSize              *string                      `json:"title_size,omitempty"`
		Type                   *SLOWidgetDefinitionType     `json:"type"`
		ViewMode               *SloWidgetViewMode           `json:"view_mode"`
		ViewType               *SLOWidgetDefinitionViewType `json:"view_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ShowErrorBudget == nil {
		return fmt.Errorf("required field show_error_budget missing")
	}
	if !all.SloId.IsSet() {
		return fmt.Errorf("required field slo_id missing")
	}
	if all.TimeWindows == nil {
		return fmt.Errorf("required field time_windows missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.ViewMode == nil {
		return fmt.Errorf("required field view_mode missing")
	}
	if all.ViewType == nil {
		return fmt.Errorf("required field view_type missing")
	}

	hasInvalidField := false
	o.AdditionalQueryFilters = all.AdditionalQueryFilters
	o.Description = all.Description
	o.GlobalTimeTarget = all.GlobalTimeTarget
	o.Notes = all.Notes
	o.ShowErrorBudget = *all.ShowErrorBudget
	o.SloId = all.SloId
	o.Time = all.Time
	o.TimeWindows = *all.TimeWindows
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
	if !all.ViewMode.IsValid() {
		hasInvalidField = true
	} else {
		o.ViewMode = *all.ViewMode
	}
	if !all.ViewType.IsValid() {
		hasInvalidField = true
	} else {
		o.ViewType = *all.ViewType
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
