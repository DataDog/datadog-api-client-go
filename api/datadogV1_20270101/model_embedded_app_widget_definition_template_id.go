// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// EmbeddedAppWidgetDefinitionTemplateId The embedded app widget displays an App Builder app on a dashboard. Exactly one of `app_id` or `template_id` must be provided; they cannot be provided together.
type EmbeddedAppWidgetDefinitionTemplateId struct {
	// The description of the widget.
	Description *string `json:"description,omitempty"`
	// Inputs.
	Inputs []AppBuilderInputValue `json:"inputs,omitempty"`
	// Optional free-form notes associated with the widget.
	Notes *string `json:"notes,omitempty"`
	// ID of the built-in app template to embed.
	TemplateId string `json:"template_id"`
	// Widget Time.
	Time *WidgetTime `json:"time,omitempty"`
	// Title of the widget.
	Title *string `json:"title,omitempty"`
	// Widget Text Align.
	TitleAlign *WidgetTextAlign `json:"title_align,omitempty"`
	// Size of the title.
	TitleSize *string `json:"title_size,omitempty"`
	// Type of the embedded app widget.
	Type EmbeddedAppWidgetDefinitionType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewEmbeddedAppWidgetDefinitionTemplateId instantiates a new EmbeddedAppWidgetDefinitionTemplateId object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEmbeddedAppWidgetDefinitionTemplateId(templateId string, typeVar EmbeddedAppWidgetDefinitionType) *EmbeddedAppWidgetDefinitionTemplateId {
	this := EmbeddedAppWidgetDefinitionTemplateId{}
	this.TemplateId = templateId
	this.Type = typeVar
	return &this
}

// NewEmbeddedAppWidgetDefinitionTemplateIdWithDefaults instantiates a new EmbeddedAppWidgetDefinitionTemplateId object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEmbeddedAppWidgetDefinitionTemplateIdWithDefaults() *EmbeddedAppWidgetDefinitionTemplateId {
	this := EmbeddedAppWidgetDefinitionTemplateId{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetDescription(v string) {
	o.Description = &v
}

// GetInputs returns the Inputs field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetInputs() []AppBuilderInputValue {
	if o == nil || o.Inputs == nil {
		var ret []AppBuilderInputValue
		return ret
	}
	return o.Inputs
}

// GetInputsOk returns a tuple with the Inputs field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetInputsOk() (*[]AppBuilderInputValue, bool) {
	if o == nil || o.Inputs == nil {
		return nil, false
	}
	return &o.Inputs, true
}

// HasInputs returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasInputs() bool {
	return o != nil && o.Inputs != nil
}

// SetInputs gets a reference to the given []AppBuilderInputValue and assigns it to the Inputs field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetInputs(v []AppBuilderInputValue) {
	o.Inputs = v
}

// GetNotes returns the Notes field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetNotes() string {
	if o == nil || o.Notes == nil {
		var ret string
		return ret
	}
	return *o.Notes
}

// GetNotesOk returns a tuple with the Notes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetNotesOk() (*string, bool) {
	if o == nil || o.Notes == nil {
		return nil, false
	}
	return o.Notes, true
}

// HasNotes returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasNotes() bool {
	return o != nil && o.Notes != nil
}

// SetNotes gets a reference to the given string and assigns it to the Notes field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetNotes(v string) {
	o.Notes = &v
}

// GetTemplateId returns the TemplateId field value.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTemplateId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTemplateIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TemplateId, true
}

// SetTemplateId sets field value.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetTemplateId(v string) {
	o.TemplateId = v
}

// GetTime returns the Time field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTime() WidgetTime {
	if o == nil || o.Time == nil {
		var ret WidgetTime
		return ret
	}
	return *o.Time
}

// GetTimeOk returns a tuple with the Time field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTimeOk() (*WidgetTime, bool) {
	if o == nil || o.Time == nil {
		return nil, false
	}
	return o.Time, true
}

// HasTime returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasTime() bool {
	return o != nil && o.Time != nil
}

// SetTime gets a reference to the given WidgetTime and assigns it to the Time field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetTime(v WidgetTime) {
	o.Time = &v
}

// GetTitle returns the Title field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitle() string {
	if o == nil || o.Title == nil {
		var ret string
		return ret
	}
	return *o.Title
}

// GetTitleOk returns a tuple with the Title field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitleOk() (*string, bool) {
	if o == nil || o.Title == nil {
		return nil, false
	}
	return o.Title, true
}

// HasTitle returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasTitle() bool {
	return o != nil && o.Title != nil
}

// SetTitle gets a reference to the given string and assigns it to the Title field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetTitle(v string) {
	o.Title = &v
}

// GetTitleAlign returns the TitleAlign field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitleAlign() WidgetTextAlign {
	if o == nil || o.TitleAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.TitleAlign
}

// GetTitleAlignOk returns a tuple with the TitleAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitleAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.TitleAlign == nil {
		return nil, false
	}
	return o.TitleAlign, true
}

// HasTitleAlign returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasTitleAlign() bool {
	return o != nil && o.TitleAlign != nil
}

// SetTitleAlign gets a reference to the given WidgetTextAlign and assigns it to the TitleAlign field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetTitleAlign(v WidgetTextAlign) {
	o.TitleAlign = &v
}

// GetTitleSize returns the TitleSize field value if set, zero value otherwise.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitleSize() string {
	if o == nil || o.TitleSize == nil {
		var ret string
		return ret
	}
	return *o.TitleSize
}

// GetTitleSizeOk returns a tuple with the TitleSize field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTitleSizeOk() (*string, bool) {
	if o == nil || o.TitleSize == nil {
		return nil, false
	}
	return o.TitleSize, true
}

// HasTitleSize returns a boolean if a field has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) HasTitleSize() bool {
	return o != nil && o.TitleSize != nil
}

// SetTitleSize gets a reference to the given string and assigns it to the TitleSize field.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetTitleSize(v string) {
	o.TitleSize = &v
}

// GetType returns the Type field value.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetType() EmbeddedAppWidgetDefinitionType {
	if o == nil {
		var ret EmbeddedAppWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EmbeddedAppWidgetDefinitionTemplateId) GetTypeOk() (*EmbeddedAppWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EmbeddedAppWidgetDefinitionTemplateId) SetType(v EmbeddedAppWidgetDefinitionType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EmbeddedAppWidgetDefinitionTemplateId) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Inputs != nil {
		toSerialize["inputs"] = o.Inputs
	}
	if o.Notes != nil {
		toSerialize["notes"] = o.Notes
	}
	toSerialize["template_id"] = o.TemplateId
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
func (o *EmbeddedAppWidgetDefinitionTemplateId) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                          `json:"description,omitempty"`
		Inputs      []AppBuilderInputValue           `json:"inputs,omitempty"`
		Notes       *string                          `json:"notes,omitempty"`
		TemplateId  *string                          `json:"template_id"`
		Time        *WidgetTime                      `json:"time,omitempty"`
		Title       *string                          `json:"title,omitempty"`
		TitleAlign  *WidgetTextAlign                 `json:"title_align,omitempty"`
		TitleSize   *string                          `json:"title_size,omitempty"`
		Type        *EmbeddedAppWidgetDefinitionType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.TemplateId == nil {
		return fmt.Errorf("required field template_id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.Description = all.Description
	o.Inputs = all.Inputs
	o.Notes = all.Notes
	o.TemplateId = *all.TemplateId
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
