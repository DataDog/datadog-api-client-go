// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorSummaryWidgetDefinition The monitor summary widget displays a summary view of all your Datadog monitors, or a subset based on a query.
type MonitorSummaryWidgetDefinition struct {
	// Monitor Summary Widget Definition Color Preference.
	ColorPreference *MonitorSummaryWidgetDefinitionColorPreference `json:"color_preference,omitempty"`
	// Count.
	Count *float64 `json:"count,omitempty"`
	// The description of the widget.
	Description *string `json:"description,omitempty"`
	// Monitor Summary Widget Definition Display Format.
	DisplayFormat *MonitorSummaryWidgetDefinitionDisplayFormat `json:"display_format,omitempty"`
	// Hide zero counts.
	HideZeroCounts *bool `json:"hide_zero_counts,omitempty"`
	// Monitor Summary Widget Definition Last Triggered Format.
	LastTriggeredFormat *MonitorSummaryWidgetDefinitionLastTriggeredFormat `json:"last_triggered_format,omitempty"`
	// Optional free-form notes associated with the widget.
	Notes *string `json:"notes,omitempty"`
	// Query.
	Query string `json:"query"`
	// Show investigation.
	ShowInvestigation *bool `json:"show_investigation,omitempty"`
	// Show last triggered.
	ShowLastTriggered *bool `json:"show_last_triggered,omitempty"`
	// Show priority.
	ShowPriority *bool `json:"show_priority,omitempty"`
	// Show status.
	ShowStatus *bool `json:"show_status,omitempty"`
	// Show sub groups.
	ShowSubGroups *bool `json:"show_sub_groups,omitempty"`
	// Sorting configuration for the results.
	Sort *string `json:"sort,omitempty"`
	// The start of the list. Typically 0.
	Start *float64 `json:"start,omitempty"`
	// Monitor Summary Widget Definition Summary Type.
	SummaryType *MonitorSummaryWidgetDefinitionSummaryType `json:"summary_type,omitempty"`
	// Title of the widget.
	Title *string `json:"title,omitempty"`
	// Widget Text Align.
	TitleAlign *WidgetTextAlign `json:"title_align,omitempty"`
	// Size of the title.
	TitleSize *string `json:"title_size,omitempty"`
	// Type discriminator.
	Type MonitorSummaryWidgetDefinitionType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewMonitorSummaryWidgetDefinition instantiates a new MonitorSummaryWidgetDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMonitorSummaryWidgetDefinition(query string, typeVar MonitorSummaryWidgetDefinitionType) *MonitorSummaryWidgetDefinition {
	this := MonitorSummaryWidgetDefinition{}
	this.Query = query
	this.Type = typeVar
	return &this
}

// NewMonitorSummaryWidgetDefinitionWithDefaults instantiates a new MonitorSummaryWidgetDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMonitorSummaryWidgetDefinitionWithDefaults() *MonitorSummaryWidgetDefinition {
	this := MonitorSummaryWidgetDefinition{}
	return &this
}

// GetColorPreference returns the ColorPreference field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetColorPreference() MonitorSummaryWidgetDefinitionColorPreference {
	if o == nil || o.ColorPreference == nil {
		var ret MonitorSummaryWidgetDefinitionColorPreference
		return ret
	}
	return *o.ColorPreference
}

// GetColorPreferenceOk returns a tuple with the ColorPreference field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetColorPreferenceOk() (*MonitorSummaryWidgetDefinitionColorPreference, bool) {
	if o == nil || o.ColorPreference == nil {
		return nil, false
	}
	return o.ColorPreference, true
}

// HasColorPreference returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasColorPreference() bool {
	return o != nil && o.ColorPreference != nil
}

// SetColorPreference gets a reference to the given MonitorSummaryWidgetDefinitionColorPreference and assigns it to the ColorPreference field.
func (o *MonitorSummaryWidgetDefinition) SetColorPreference(v MonitorSummaryWidgetDefinitionColorPreference) {
	o.ColorPreference = &v
}

// GetCount returns the Count field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetCount() float64 {
	if o == nil || o.Count == nil {
		var ret float64
		return ret
	}
	return *o.Count
}

// GetCountOk returns a tuple with the Count field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetCountOk() (*float64, bool) {
	if o == nil || o.Count == nil {
		return nil, false
	}
	return o.Count, true
}

// HasCount returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasCount() bool {
	return o != nil && o.Count != nil
}

// SetCount gets a reference to the given float64 and assigns it to the Count field.
func (o *MonitorSummaryWidgetDefinition) SetCount(v float64) {
	o.Count = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *MonitorSummaryWidgetDefinition) SetDescription(v string) {
	o.Description = &v
}

// GetDisplayFormat returns the DisplayFormat field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetDisplayFormat() MonitorSummaryWidgetDefinitionDisplayFormat {
	if o == nil || o.DisplayFormat == nil {
		var ret MonitorSummaryWidgetDefinitionDisplayFormat
		return ret
	}
	return *o.DisplayFormat
}

// GetDisplayFormatOk returns a tuple with the DisplayFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetDisplayFormatOk() (*MonitorSummaryWidgetDefinitionDisplayFormat, bool) {
	if o == nil || o.DisplayFormat == nil {
		return nil, false
	}
	return o.DisplayFormat, true
}

// HasDisplayFormat returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasDisplayFormat() bool {
	return o != nil && o.DisplayFormat != nil
}

// SetDisplayFormat gets a reference to the given MonitorSummaryWidgetDefinitionDisplayFormat and assigns it to the DisplayFormat field.
func (o *MonitorSummaryWidgetDefinition) SetDisplayFormat(v MonitorSummaryWidgetDefinitionDisplayFormat) {
	o.DisplayFormat = &v
}

// GetHideZeroCounts returns the HideZeroCounts field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetHideZeroCounts() bool {
	if o == nil || o.HideZeroCounts == nil {
		var ret bool
		return ret
	}
	return *o.HideZeroCounts
}

// GetHideZeroCountsOk returns a tuple with the HideZeroCounts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetHideZeroCountsOk() (*bool, bool) {
	if o == nil || o.HideZeroCounts == nil {
		return nil, false
	}
	return o.HideZeroCounts, true
}

// HasHideZeroCounts returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasHideZeroCounts() bool {
	return o != nil && o.HideZeroCounts != nil
}

// SetHideZeroCounts gets a reference to the given bool and assigns it to the HideZeroCounts field.
func (o *MonitorSummaryWidgetDefinition) SetHideZeroCounts(v bool) {
	o.HideZeroCounts = &v
}

// GetLastTriggeredFormat returns the LastTriggeredFormat field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetLastTriggeredFormat() MonitorSummaryWidgetDefinitionLastTriggeredFormat {
	if o == nil || o.LastTriggeredFormat == nil {
		var ret MonitorSummaryWidgetDefinitionLastTriggeredFormat
		return ret
	}
	return *o.LastTriggeredFormat
}

// GetLastTriggeredFormatOk returns a tuple with the LastTriggeredFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetLastTriggeredFormatOk() (*MonitorSummaryWidgetDefinitionLastTriggeredFormat, bool) {
	if o == nil || o.LastTriggeredFormat == nil {
		return nil, false
	}
	return o.LastTriggeredFormat, true
}

// HasLastTriggeredFormat returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasLastTriggeredFormat() bool {
	return o != nil && o.LastTriggeredFormat != nil
}

// SetLastTriggeredFormat gets a reference to the given MonitorSummaryWidgetDefinitionLastTriggeredFormat and assigns it to the LastTriggeredFormat field.
func (o *MonitorSummaryWidgetDefinition) SetLastTriggeredFormat(v MonitorSummaryWidgetDefinitionLastTriggeredFormat) {
	o.LastTriggeredFormat = &v
}

// GetNotes returns the Notes field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetNotes() string {
	if o == nil || o.Notes == nil {
		var ret string
		return ret
	}
	return *o.Notes
}

// GetNotesOk returns a tuple with the Notes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetNotesOk() (*string, bool) {
	if o == nil || o.Notes == nil {
		return nil, false
	}
	return o.Notes, true
}

// HasNotes returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasNotes() bool {
	return o != nil && o.Notes != nil
}

// SetNotes gets a reference to the given string and assigns it to the Notes field.
func (o *MonitorSummaryWidgetDefinition) SetNotes(v string) {
	o.Notes = &v
}

// GetQuery returns the Query field value.
func (o *MonitorSummaryWidgetDefinition) GetQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Query
}

// GetQueryOk returns a tuple with the Query field value
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Query, true
}

// SetQuery sets field value.
func (o *MonitorSummaryWidgetDefinition) SetQuery(v string) {
	o.Query = v
}

// GetShowInvestigation returns the ShowInvestigation field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetShowInvestigation() bool {
	if o == nil || o.ShowInvestigation == nil {
		var ret bool
		return ret
	}
	return *o.ShowInvestigation
}

// GetShowInvestigationOk returns a tuple with the ShowInvestigation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetShowInvestigationOk() (*bool, bool) {
	if o == nil || o.ShowInvestigation == nil {
		return nil, false
	}
	return o.ShowInvestigation, true
}

// HasShowInvestigation returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasShowInvestigation() bool {
	return o != nil && o.ShowInvestigation != nil
}

// SetShowInvestigation gets a reference to the given bool and assigns it to the ShowInvestigation field.
func (o *MonitorSummaryWidgetDefinition) SetShowInvestigation(v bool) {
	o.ShowInvestigation = &v
}

// GetShowLastTriggered returns the ShowLastTriggered field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetShowLastTriggered() bool {
	if o == nil || o.ShowLastTriggered == nil {
		var ret bool
		return ret
	}
	return *o.ShowLastTriggered
}

// GetShowLastTriggeredOk returns a tuple with the ShowLastTriggered field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetShowLastTriggeredOk() (*bool, bool) {
	if o == nil || o.ShowLastTriggered == nil {
		return nil, false
	}
	return o.ShowLastTriggered, true
}

// HasShowLastTriggered returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasShowLastTriggered() bool {
	return o != nil && o.ShowLastTriggered != nil
}

// SetShowLastTriggered gets a reference to the given bool and assigns it to the ShowLastTriggered field.
func (o *MonitorSummaryWidgetDefinition) SetShowLastTriggered(v bool) {
	o.ShowLastTriggered = &v
}

// GetShowPriority returns the ShowPriority field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetShowPriority() bool {
	if o == nil || o.ShowPriority == nil {
		var ret bool
		return ret
	}
	return *o.ShowPriority
}

// GetShowPriorityOk returns a tuple with the ShowPriority field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetShowPriorityOk() (*bool, bool) {
	if o == nil || o.ShowPriority == nil {
		return nil, false
	}
	return o.ShowPriority, true
}

// HasShowPriority returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasShowPriority() bool {
	return o != nil && o.ShowPriority != nil
}

// SetShowPriority gets a reference to the given bool and assigns it to the ShowPriority field.
func (o *MonitorSummaryWidgetDefinition) SetShowPriority(v bool) {
	o.ShowPriority = &v
}

// GetShowStatus returns the ShowStatus field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetShowStatus() bool {
	if o == nil || o.ShowStatus == nil {
		var ret bool
		return ret
	}
	return *o.ShowStatus
}

// GetShowStatusOk returns a tuple with the ShowStatus field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetShowStatusOk() (*bool, bool) {
	if o == nil || o.ShowStatus == nil {
		return nil, false
	}
	return o.ShowStatus, true
}

// HasShowStatus returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasShowStatus() bool {
	return o != nil && o.ShowStatus != nil
}

// SetShowStatus gets a reference to the given bool and assigns it to the ShowStatus field.
func (o *MonitorSummaryWidgetDefinition) SetShowStatus(v bool) {
	o.ShowStatus = &v
}

// GetShowSubGroups returns the ShowSubGroups field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetShowSubGroups() bool {
	if o == nil || o.ShowSubGroups == nil {
		var ret bool
		return ret
	}
	return *o.ShowSubGroups
}

// GetShowSubGroupsOk returns a tuple with the ShowSubGroups field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetShowSubGroupsOk() (*bool, bool) {
	if o == nil || o.ShowSubGroups == nil {
		return nil, false
	}
	return o.ShowSubGroups, true
}

// HasShowSubGroups returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasShowSubGroups() bool {
	return o != nil && o.ShowSubGroups != nil
}

// SetShowSubGroups gets a reference to the given bool and assigns it to the ShowSubGroups field.
func (o *MonitorSummaryWidgetDefinition) SetShowSubGroups(v bool) {
	o.ShowSubGroups = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetSort() string {
	if o == nil || o.Sort == nil {
		var ret string
		return ret
	}
	return *o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetSortOk() (*string, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given string and assigns it to the Sort field.
func (o *MonitorSummaryWidgetDefinition) SetSort(v string) {
	o.Sort = &v
}

// GetStart returns the Start field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetStart() float64 {
	if o == nil || o.Start == nil {
		var ret float64
		return ret
	}
	return *o.Start
}

// GetStartOk returns a tuple with the Start field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetStartOk() (*float64, bool) {
	if o == nil || o.Start == nil {
		return nil, false
	}
	return o.Start, true
}

// HasStart returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasStart() bool {
	return o != nil && o.Start != nil
}

// SetStart gets a reference to the given float64 and assigns it to the Start field.
func (o *MonitorSummaryWidgetDefinition) SetStart(v float64) {
	o.Start = &v
}

// GetSummaryType returns the SummaryType field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetSummaryType() MonitorSummaryWidgetDefinitionSummaryType {
	if o == nil || o.SummaryType == nil {
		var ret MonitorSummaryWidgetDefinitionSummaryType
		return ret
	}
	return *o.SummaryType
}

// GetSummaryTypeOk returns a tuple with the SummaryType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetSummaryTypeOk() (*MonitorSummaryWidgetDefinitionSummaryType, bool) {
	if o == nil || o.SummaryType == nil {
		return nil, false
	}
	return o.SummaryType, true
}

// HasSummaryType returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasSummaryType() bool {
	return o != nil && o.SummaryType != nil
}

// SetSummaryType gets a reference to the given MonitorSummaryWidgetDefinitionSummaryType and assigns it to the SummaryType field.
func (o *MonitorSummaryWidgetDefinition) SetSummaryType(v MonitorSummaryWidgetDefinitionSummaryType) {
	o.SummaryType = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *MonitorSummaryWidgetDefinition) SetTitle(v string) {
	o.Title = &v
}

// GetTitleAlign returns the TitleAlign field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetTitleAlign() WidgetTextAlign {
	if o == nil || o.TitleAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.TitleAlign
}

// GetTitleAlignOk returns a tuple with the TitleAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetTitleAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.TitleAlign == nil {
		return nil, false
	}
	return o.TitleAlign, true
}

// HasTitleAlign returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasTitleAlign() bool {
	return o != nil && o.TitleAlign != nil
}

// SetTitleAlign gets a reference to the given WidgetTextAlign and assigns it to the TitleAlign field.
func (o *MonitorSummaryWidgetDefinition) SetTitleAlign(v WidgetTextAlign) {
	o.TitleAlign = &v
}

// GetTitleSize returns the TitleSize field value if set, zero value otherwise.
func (o *MonitorSummaryWidgetDefinition) GetTitleSize() string {
	if o == nil || o.TitleSize == nil {
		var ret string
		return ret
	}
	return *o.TitleSize
}

// GetTitleSizeOk returns a tuple with the TitleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetTitleSizeOk() (*string, bool) {
	if o == nil || o.TitleSize == nil {
		return nil, false
	}
	return o.TitleSize, true
}

// HasTitleSize returns a boolean if a field has been set.
func (o *MonitorSummaryWidgetDefinition) HasTitleSize() bool {
	return o != nil && o.TitleSize != nil
}

// SetTitleSize gets a reference to the given string and assigns it to the TitleSize field.
func (o *MonitorSummaryWidgetDefinition) SetTitleSize(v string) {
	o.TitleSize = &v
}

// GetType returns the Type field value.
func (o *MonitorSummaryWidgetDefinition) GetType() MonitorSummaryWidgetDefinitionType {
	if o == nil {
		var ret MonitorSummaryWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MonitorSummaryWidgetDefinition) GetTypeOk() (*MonitorSummaryWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MonitorSummaryWidgetDefinition) SetType(v MonitorSummaryWidgetDefinitionType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MonitorSummaryWidgetDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ColorPreference != nil {
		toSerialize["color_preference"] = o.ColorPreference
	}
	if o.Count != nil {
		toSerialize["count"] = o.Count
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.DisplayFormat != nil {
		toSerialize["display_format"] = o.DisplayFormat
	}
	if o.HideZeroCounts != nil {
		toSerialize["hide_zero_counts"] = o.HideZeroCounts
	}
	if o.LastTriggeredFormat != nil {
		toSerialize["last_triggered_format"] = o.LastTriggeredFormat
	}
	if o.Notes != nil {
		toSerialize["notes"] = o.Notes
	}
	toSerialize["query"] = o.Query
	if o.ShowInvestigation != nil {
		toSerialize["show_investigation"] = o.ShowInvestigation
	}
	if o.ShowLastTriggered != nil {
		toSerialize["show_last_triggered"] = o.ShowLastTriggered
	}
	if o.ShowPriority != nil {
		toSerialize["show_priority"] = o.ShowPriority
	}
	if o.ShowStatus != nil {
		toSerialize["show_status"] = o.ShowStatus
	}
	if o.ShowSubGroups != nil {
		toSerialize["show_sub_groups"] = o.ShowSubGroups
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	if o.Start != nil {
		toSerialize["start"] = o.Start
	}
	if o.SummaryType != nil {
		toSerialize["summary_type"] = o.SummaryType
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
func (o *MonitorSummaryWidgetDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ColorPreference     *MonitorSummaryWidgetDefinitionColorPreference     `json:"color_preference,omitempty"`
		Count               *float64                                           `json:"count,omitempty"`
		Description         *string                                            `json:"description,omitempty"`
		DisplayFormat       *MonitorSummaryWidgetDefinitionDisplayFormat       `json:"display_format,omitempty"`
		HideZeroCounts      *bool                                              `json:"hide_zero_counts,omitempty"`
		LastTriggeredFormat *MonitorSummaryWidgetDefinitionLastTriggeredFormat `json:"last_triggered_format,omitempty"`
		Notes               *string                                            `json:"notes,omitempty"`
		Query               *string                                            `json:"query"`
		ShowInvestigation   *bool                                              `json:"show_investigation,omitempty"`
		ShowLastTriggered   *bool                                              `json:"show_last_triggered,omitempty"`
		ShowPriority        *bool                                              `json:"show_priority,omitempty"`
		ShowStatus          *bool                                              `json:"show_status,omitempty"`
		ShowSubGroups       *bool                                              `json:"show_sub_groups,omitempty"`
		Sort                *string                                            `json:"sort,omitempty"`
		Start               *float64                                           `json:"start,omitempty"`
		SummaryType         *MonitorSummaryWidgetDefinitionSummaryType         `json:"summary_type,omitempty"`
		Title               *string                                            `json:"title,omitempty"`
		TitleAlign          *WidgetTextAlign                                   `json:"title_align,omitempty"`
		TitleSize           *string                                            `json:"title_size,omitempty"`
		Type                *MonitorSummaryWidgetDefinitionType                `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Query == nil {
		return fmt.Errorf("required field query missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	if all.ColorPreference != nil && !all.ColorPreference.IsValid() {
		hasInvalidField = true
	} else {
		o.ColorPreference = all.ColorPreference
	}
	o.Count = all.Count
	o.Description = all.Description
	if all.DisplayFormat != nil && !all.DisplayFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.DisplayFormat = all.DisplayFormat
	}
	o.HideZeroCounts = all.HideZeroCounts
	if all.LastTriggeredFormat != nil && !all.LastTriggeredFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.LastTriggeredFormat = all.LastTriggeredFormat
	}
	o.Notes = all.Notes
	o.Query = *all.Query
	o.ShowInvestigation = all.ShowInvestigation
	o.ShowLastTriggered = all.ShowLastTriggered
	o.ShowPriority = all.ShowPriority
	o.ShowStatus = all.ShowStatus
	o.ShowSubGroups = all.ShowSubGroups
	o.Sort = all.Sort
	o.Start = all.Start
	if all.SummaryType != nil && !all.SummaryType.IsValid() {
		hasInvalidField = true
	} else {
		o.SummaryType = all.SummaryType
	}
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
