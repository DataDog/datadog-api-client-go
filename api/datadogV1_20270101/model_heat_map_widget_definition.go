// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatMapWidgetDefinition The heat map visualization shows metrics aggregated across many tags, such as hosts. The more hosts that have a particular value, the darker that square is.
type HeatMapWidgetDefinition struct {
	// List of custom links.
	CustomLinks []WidgetCustomLink `json:"custom_links,omitempty"`
	// The description of the widget.
	Description *string `json:"description,omitempty"`
	// List of widget events. Deprecated - Use `overlay` request type instead.
	Events []LegacyEventOverlayQuery `json:"events,omitempty"`
	// Legend Columns.
	LegendColumns []TimeseriesWidgetLegendColumn `json:"legend_columns,omitempty"`
	// Layout of the widget legend.
	LegendLayout *WidgetLegendLayout `json:"legend_layout,omitempty"`
	// (Deprecated) The widget legend was replaced by a tooltip and sidebar.
	LegendSize *string `json:"legend_size,omitempty"`
	// Backend Markers Array.
	Markers []WidgetMarker `json:"markers,omitempty"`
	// Optional free-form notes associated with the widget.
	Notes *string `json:"notes,omitempty"`
	// List of widget requests.
	Requests []HeatmapBackendRequest `json:"requests"`
	// Whether to display the legend.
	ShowLegend *bool `json:"show_legend,omitempty"`
	// Widget Time.
	Time *WidgetTime `json:"time,omitempty"`
	// Title of the widget.
	Title *string `json:"title,omitempty"`
	// Widget Text Align.
	TitleAlign *WidgetTextAlign `json:"title_align,omitempty"`
	// Size of the title.
	TitleSize *string `json:"title_size,omitempty"`
	// Type discriminator.
	Type HeatMapWidgetDefinitionType `json:"type"`
	// Heatmap XAxis.
	Xaxis *HeatmapXAxis `json:"xaxis,omitempty"`
	// Y-axis controls for the widget.
	Yaxis *HeatMapWidgetDefinitionYaxis `json:"yaxis,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewHeatMapWidgetDefinition instantiates a new HeatMapWidgetDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewHeatMapWidgetDefinition(requests []HeatmapBackendRequest, typeVar HeatMapWidgetDefinitionType) *HeatMapWidgetDefinition {
	this := HeatMapWidgetDefinition{}
	this.Requests = requests
	this.Type = typeVar
	return &this
}

// NewHeatMapWidgetDefinitionWithDefaults instantiates a new HeatMapWidgetDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewHeatMapWidgetDefinitionWithDefaults() *HeatMapWidgetDefinition {
	this := HeatMapWidgetDefinition{}
	return &this
}

// GetCustomLinks returns the CustomLinks field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetCustomLinks() []WidgetCustomLink {
	if o == nil || o.CustomLinks == nil {
		var ret []WidgetCustomLink
		return ret
	}
	return o.CustomLinks
}

// GetCustomLinksOk returns a tuple with the CustomLinks field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetCustomLinksOk() (*[]WidgetCustomLink, bool) {
	if o == nil || o.CustomLinks == nil {
		return nil, false
	}
	return &o.CustomLinks, true
}

// HasCustomLinks returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasCustomLinks() bool {
	return o != nil && o.CustomLinks != nil
}

// SetCustomLinks gets a reference to the given []WidgetCustomLink and assigns it to the CustomLinks field.
func (o *HeatMapWidgetDefinition) SetCustomLinks(v []WidgetCustomLink) {
	o.CustomLinks = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *HeatMapWidgetDefinition) SetDescription(v string) {
	o.Description = &v
}

// GetEvents returns the Events field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetEvents() []LegacyEventOverlayQuery {
	if o == nil || o.Events == nil {
		var ret []LegacyEventOverlayQuery
		return ret
	}
	return o.Events
}

// GetEventsOk returns a tuple with the Events field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetEventsOk() (*[]LegacyEventOverlayQuery, bool) {
	if o == nil || o.Events == nil {
		return nil, false
	}
	return &o.Events, true
}

// HasEvents returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasEvents() bool {
	return o != nil && o.Events != nil
}

// SetEvents gets a reference to the given []LegacyEventOverlayQuery and assigns it to the Events field.
func (o *HeatMapWidgetDefinition) SetEvents(v []LegacyEventOverlayQuery) {
	o.Events = v
}

// GetLegendColumns returns the LegendColumns field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetLegendColumns() []TimeseriesWidgetLegendColumn {
	if o == nil || o.LegendColumns == nil {
		var ret []TimeseriesWidgetLegendColumn
		return ret
	}
	return o.LegendColumns
}

// GetLegendColumnsOk returns a tuple with the LegendColumns field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetLegendColumnsOk() (*[]TimeseriesWidgetLegendColumn, bool) {
	if o == nil || o.LegendColumns == nil {
		return nil, false
	}
	return &o.LegendColumns, true
}

// HasLegendColumns returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasLegendColumns() bool {
	return o != nil && o.LegendColumns != nil
}

// SetLegendColumns gets a reference to the given []TimeseriesWidgetLegendColumn and assigns it to the LegendColumns field.
func (o *HeatMapWidgetDefinition) SetLegendColumns(v []TimeseriesWidgetLegendColumn) {
	o.LegendColumns = v
}

// GetLegendLayout returns the LegendLayout field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetLegendLayout() WidgetLegendLayout {
	if o == nil || o.LegendLayout == nil {
		var ret WidgetLegendLayout
		return ret
	}
	return *o.LegendLayout
}

// GetLegendLayoutOk returns a tuple with the LegendLayout field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetLegendLayoutOk() (*WidgetLegendLayout, bool) {
	if o == nil || o.LegendLayout == nil {
		return nil, false
	}
	return o.LegendLayout, true
}

// HasLegendLayout returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasLegendLayout() bool {
	return o != nil && o.LegendLayout != nil
}

// SetLegendLayout gets a reference to the given WidgetLegendLayout and assigns it to the LegendLayout field.
func (o *HeatMapWidgetDefinition) SetLegendLayout(v WidgetLegendLayout) {
	o.LegendLayout = &v
}

// GetLegendSize returns the LegendSize field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetLegendSize() string {
	if o == nil || o.LegendSize == nil {
		var ret string
		return ret
	}
	return *o.LegendSize
}

// GetLegendSizeOk returns a tuple with the LegendSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetLegendSizeOk() (*string, bool) {
	if o == nil || o.LegendSize == nil {
		return nil, false
	}
	return o.LegendSize, true
}

// HasLegendSize returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasLegendSize() bool {
	return o != nil && o.LegendSize != nil
}

// SetLegendSize gets a reference to the given string and assigns it to the LegendSize field.
func (o *HeatMapWidgetDefinition) SetLegendSize(v string) {
	o.LegendSize = &v
}

// GetMarkers returns the Markers field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetMarkers() []WidgetMarker {
	if o == nil || o.Markers == nil {
		var ret []WidgetMarker
		return ret
	}
	return o.Markers
}

// GetMarkersOk returns a tuple with the Markers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetMarkersOk() (*[]WidgetMarker, bool) {
	if o == nil || o.Markers == nil {
		return nil, false
	}
	return &o.Markers, true
}

// HasMarkers returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasMarkers() bool {
	return o != nil && o.Markers != nil
}

// SetMarkers gets a reference to the given []WidgetMarker and assigns it to the Markers field.
func (o *HeatMapWidgetDefinition) SetMarkers(v []WidgetMarker) {
	o.Markers = v
}

// GetNotes returns the Notes field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetNotes() string {
	if o == nil || o.Notes == nil {
		var ret string
		return ret
	}
	return *o.Notes
}

// GetNotesOk returns a tuple with the Notes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetNotesOk() (*string, bool) {
	if o == nil || o.Notes == nil {
		return nil, false
	}
	return o.Notes, true
}

// HasNotes returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasNotes() bool {
	return o != nil && o.Notes != nil
}

// SetNotes gets a reference to the given string and assigns it to the Notes field.
func (o *HeatMapWidgetDefinition) SetNotes(v string) {
	o.Notes = &v
}

// GetRequests returns the Requests field value.
func (o *HeatMapWidgetDefinition) GetRequests() []HeatmapBackendRequest {
	if o == nil {
		var ret []HeatmapBackendRequest
		return ret
	}
	return o.Requests
}

// GetRequestsOk returns a tuple with the Requests field value
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetRequestsOk() (*[]HeatmapBackendRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Requests, true
}

// SetRequests sets field value.
func (o *HeatMapWidgetDefinition) SetRequests(v []HeatmapBackendRequest) {
	o.Requests = v
}

// GetShowLegend returns the ShowLegend field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetShowLegend() bool {
	if o == nil || o.ShowLegend == nil {
		var ret bool
		return ret
	}
	return *o.ShowLegend
}

// GetShowLegendOk returns a tuple with the ShowLegend field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetShowLegendOk() (*bool, bool) {
	if o == nil || o.ShowLegend == nil {
		return nil, false
	}
	return o.ShowLegend, true
}

// HasShowLegend returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasShowLegend() bool {
	return o != nil && o.ShowLegend != nil
}

// SetShowLegend gets a reference to the given bool and assigns it to the ShowLegend field.
func (o *HeatMapWidgetDefinition) SetShowLegend(v bool) {
	o.ShowLegend = &v
}

// GetTime returns the Time field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetTime() WidgetTime {
	if o == nil || o.Time == nil {
		var ret WidgetTime
		return ret
	}
	return *o.Time
}

// GetTimeOk returns a tuple with the Time field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetTimeOk() (*WidgetTime, bool) {
	if o == nil || o.Time == nil {
		return nil, false
	}
	return o.Time, true
}

// HasTime returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasTime() bool {
	return o != nil && o.Time != nil
}

// SetTime gets a reference to the given WidgetTime and assigns it to the Time field.
func (o *HeatMapWidgetDefinition) SetTime(v WidgetTime) {
	o.Time = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *HeatMapWidgetDefinition) SetTitle(v string) {
	o.Title = &v
}

// GetTitleAlign returns the TitleAlign field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetTitleAlign() WidgetTextAlign {
	if o == nil || o.TitleAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.TitleAlign
}

// GetTitleAlignOk returns a tuple with the TitleAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetTitleAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.TitleAlign == nil {
		return nil, false
	}
	return o.TitleAlign, true
}

// HasTitleAlign returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasTitleAlign() bool {
	return o != nil && o.TitleAlign != nil
}

// SetTitleAlign gets a reference to the given WidgetTextAlign and assigns it to the TitleAlign field.
func (o *HeatMapWidgetDefinition) SetTitleAlign(v WidgetTextAlign) {
	o.TitleAlign = &v
}

// GetTitleSize returns the TitleSize field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetTitleSize() string {
	if o == nil || o.TitleSize == nil {
		var ret string
		return ret
	}
	return *o.TitleSize
}

// GetTitleSizeOk returns a tuple with the TitleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetTitleSizeOk() (*string, bool) {
	if o == nil || o.TitleSize == nil {
		return nil, false
	}
	return o.TitleSize, true
}

// HasTitleSize returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasTitleSize() bool {
	return o != nil && o.TitleSize != nil
}

// SetTitleSize gets a reference to the given string and assigns it to the TitleSize field.
func (o *HeatMapWidgetDefinition) SetTitleSize(v string) {
	o.TitleSize = &v
}

// GetType returns the Type field value.
func (o *HeatMapWidgetDefinition) GetType() HeatMapWidgetDefinitionType {
	if o == nil {
		var ret HeatMapWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetTypeOk() (*HeatMapWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *HeatMapWidgetDefinition) SetType(v HeatMapWidgetDefinitionType) {
	o.Type = v
}

// GetXaxis returns the Xaxis field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetXaxis() HeatmapXAxis {
	if o == nil || o.Xaxis == nil {
		var ret HeatmapXAxis
		return ret
	}
	return *o.Xaxis
}

// GetXaxisOk returns a tuple with the Xaxis field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetXaxisOk() (*HeatmapXAxis, bool) {
	if o == nil || o.Xaxis == nil {
		return nil, false
	}
	return o.Xaxis, true
}

// HasXaxis returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasXaxis() bool {
	return o != nil && o.Xaxis != nil
}

// SetXaxis gets a reference to the given HeatmapXAxis and assigns it to the Xaxis field.
func (o *HeatMapWidgetDefinition) SetXaxis(v HeatmapXAxis) {
	o.Xaxis = &v
}

// GetYaxis returns the Yaxis field value if set, zero value otherwise.
func (o *HeatMapWidgetDefinition) GetYaxis() HeatMapWidgetDefinitionYaxis {
	if o == nil || o.Yaxis == nil {
		var ret HeatMapWidgetDefinitionYaxis
		return ret
	}
	return *o.Yaxis
}

// GetYaxisOk returns a tuple with the Yaxis field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *HeatMapWidgetDefinition) GetYaxisOk() (*HeatMapWidgetDefinitionYaxis, bool) {
	if o == nil || o.Yaxis == nil {
		return nil, false
	}
	return o.Yaxis, true
}

// HasYaxis returns a boolean if a field has been set.
func (o *HeatMapWidgetDefinition) HasYaxis() bool {
	return o != nil && o.Yaxis != nil
}

// SetYaxis gets a reference to the given HeatMapWidgetDefinitionYaxis and assigns it to the Yaxis field.
func (o *HeatMapWidgetDefinition) SetYaxis(v HeatMapWidgetDefinitionYaxis) {
	o.Yaxis = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o HeatMapWidgetDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CustomLinks != nil {
		toSerialize["custom_links"] = o.CustomLinks
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Events != nil {
		toSerialize["events"] = o.Events
	}
	if o.LegendColumns != nil {
		toSerialize["legend_columns"] = o.LegendColumns
	}
	if o.LegendLayout != nil {
		toSerialize["legend_layout"] = o.LegendLayout
	}
	if o.LegendSize != nil {
		toSerialize["legend_size"] = o.LegendSize
	}
	if o.Markers != nil {
		toSerialize["markers"] = o.Markers
	}
	if o.Notes != nil {
		toSerialize["notes"] = o.Notes
	}
	toSerialize["requests"] = o.Requests
	if o.ShowLegend != nil {
		toSerialize["show_legend"] = o.ShowLegend
	}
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
	if o.Xaxis != nil {
		toSerialize["xaxis"] = o.Xaxis
	}
	if o.Yaxis != nil {
		toSerialize["yaxis"] = o.Yaxis
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *HeatMapWidgetDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CustomLinks   []WidgetCustomLink             `json:"custom_links,omitempty"`
		Description   *string                        `json:"description,omitempty"`
		Events        []LegacyEventOverlayQuery      `json:"events,omitempty"`
		LegendColumns []TimeseriesWidgetLegendColumn `json:"legend_columns,omitempty"`
		LegendLayout  *WidgetLegendLayout            `json:"legend_layout,omitempty"`
		LegendSize    *string                        `json:"legend_size,omitempty"`
		Markers       []WidgetMarker                 `json:"markers,omitempty"`
		Notes         *string                        `json:"notes,omitempty"`
		Requests      *[]HeatmapBackendRequest       `json:"requests"`
		ShowLegend    *bool                          `json:"show_legend,omitempty"`
		Time          *WidgetTime                    `json:"time,omitempty"`
		Title         *string                        `json:"title,omitempty"`
		TitleAlign    *WidgetTextAlign               `json:"title_align,omitempty"`
		TitleSize     *string                        `json:"title_size,omitempty"`
		Type          *HeatMapWidgetDefinitionType   `json:"type"`
		Xaxis         *HeatmapXAxis                  `json:"xaxis,omitempty"`
		Yaxis         *HeatMapWidgetDefinitionYaxis  `json:"yaxis,omitempty"`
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
	o.CustomLinks = all.CustomLinks
	o.Description = all.Description
	o.Events = all.Events
	o.LegendColumns = all.LegendColumns
	if all.LegendLayout != nil && !all.LegendLayout.IsValid() {
		hasInvalidField = true
	} else {
		o.LegendLayout = all.LegendLayout
	}
	o.LegendSize = all.LegendSize
	o.Markers = all.Markers
	o.Notes = all.Notes
	o.Requests = *all.Requests
	o.ShowLegend = all.ShowLegend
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
	if all.Xaxis != nil && all.Xaxis.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Xaxis = all.Xaxis
	if all.Yaxis != nil && all.Yaxis.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Yaxis = all.Yaxis

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
