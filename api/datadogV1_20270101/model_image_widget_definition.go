// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ImageWidgetDefinition The image widget allows you to embed an image on your dashboard. An image can be a PNG, JPG, or animated GIF.
type ImageWidgetDefinition struct {
	// Caption.
	Caption *string `json:"caption,omitempty"`
	// Has background.
	HasBackground *bool `json:"has_background,omitempty"`
	// Has border.
	HasBorder *bool `json:"has_border,omitempty"`
	// Widget Text Align.
	HorizontalAlign *WidgetTextAlign `json:"horizontal_align,omitempty"`
	// Image Margin.
	Margin *ImageMargin `json:"margin,omitempty"`
	// How to size the image in the widget, mapped to CSS `object-fit`: `fill`, `contain` (default), `cover`, `none`, or `scale-down`. Legacy aliases `zoom`, `fit`, and `center` are also accepted; numeric values are accepted for legacy compatibility but have no effect.
	Sizing *ImageWidgetDefinitionSizing `json:"sizing,omitempty"`
	// Type discriminator.
	Type ImageWidgetDefinitionType `json:"type"`
	// Url.
	Url string `json:"url"`
	// Url dark theme.
	UrlDarkTheme *string `json:"url_dark_theme,omitempty"`
	// How to align the widget content vertically.
	VerticalAlign *WidgetVerticalAlign `json:"vertical_align,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewImageWidgetDefinition instantiates a new ImageWidgetDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewImageWidgetDefinition(typeVar ImageWidgetDefinitionType, url string) *ImageWidgetDefinition {
	this := ImageWidgetDefinition{}
	this.Type = typeVar
	this.Url = url
	return &this
}

// NewImageWidgetDefinitionWithDefaults instantiates a new ImageWidgetDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewImageWidgetDefinitionWithDefaults() *ImageWidgetDefinition {
	this := ImageWidgetDefinition{}
	return &this
}

// GetCaption returns the Caption field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetCaption() string {
	if o == nil || o.Caption == nil {
		var ret string
		return ret
	}
	return *o.Caption
}

// GetCaptionOk returns a tuple with the Caption field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetCaptionOk() (*string, bool) {
	if o == nil || o.Caption == nil {
		return nil, false
	}
	return o.Caption, true
}

// HasCaption returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasCaption() bool {
	return o != nil && o.Caption != nil
}

// SetCaption gets a reference to the given string and assigns it to the Caption field.
func (o *ImageWidgetDefinition) SetCaption(v string) {
	o.Caption = &v
}

// GetHasBackground returns the HasBackground field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetHasBackground() bool {
	if o == nil || o.HasBackground == nil {
		var ret bool
		return ret
	}
	return *o.HasBackground
}

// GetHasBackgroundOk returns a tuple with the HasBackground field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetHasBackgroundOk() (*bool, bool) {
	if o == nil || o.HasBackground == nil {
		return nil, false
	}
	return o.HasBackground, true
}

// HasHasBackground returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasHasBackground() bool {
	return o != nil && o.HasBackground != nil
}

// SetHasBackground gets a reference to the given bool and assigns it to the HasBackground field.
func (o *ImageWidgetDefinition) SetHasBackground(v bool) {
	o.HasBackground = &v
}

// GetHasBorder returns the HasBorder field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetHasBorder() bool {
	if o == nil || o.HasBorder == nil {
		var ret bool
		return ret
	}
	return *o.HasBorder
}

// GetHasBorderOk returns a tuple with the HasBorder field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetHasBorderOk() (*bool, bool) {
	if o == nil || o.HasBorder == nil {
		return nil, false
	}
	return o.HasBorder, true
}

// HasHasBorder returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasHasBorder() bool {
	return o != nil && o.HasBorder != nil
}

// SetHasBorder gets a reference to the given bool and assigns it to the HasBorder field.
func (o *ImageWidgetDefinition) SetHasBorder(v bool) {
	o.HasBorder = &v
}

// GetHorizontalAlign returns the HorizontalAlign field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetHorizontalAlign() WidgetTextAlign {
	if o == nil || o.HorizontalAlign == nil {
		var ret WidgetTextAlign
		return ret
	}
	return *o.HorizontalAlign
}

// GetHorizontalAlignOk returns a tuple with the HorizontalAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetHorizontalAlignOk() (*WidgetTextAlign, bool) {
	if o == nil || o.HorizontalAlign == nil {
		return nil, false
	}
	return o.HorizontalAlign, true
}

// HasHorizontalAlign returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasHorizontalAlign() bool {
	return o != nil && o.HorizontalAlign != nil
}

// SetHorizontalAlign gets a reference to the given WidgetTextAlign and assigns it to the HorizontalAlign field.
func (o *ImageWidgetDefinition) SetHorizontalAlign(v WidgetTextAlign) {
	o.HorizontalAlign = &v
}

// GetMargin returns the Margin field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetMargin() ImageMargin {
	if o == nil || o.Margin == nil {
		var ret ImageMargin
		return ret
	}
	return *o.Margin
}

// GetMarginOk returns a tuple with the Margin field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetMarginOk() (*ImageMargin, bool) {
	if o == nil || o.Margin == nil {
		return nil, false
	}
	return o.Margin, true
}

// HasMargin returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasMargin() bool {
	return o != nil && o.Margin != nil
}

// SetMargin gets a reference to the given ImageMargin and assigns it to the Margin field.
func (o *ImageWidgetDefinition) SetMargin(v ImageMargin) {
	o.Margin = &v
}

// GetSizing returns the Sizing field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetSizing() ImageWidgetDefinitionSizing {
	if o == nil || o.Sizing == nil {
		var ret ImageWidgetDefinitionSizing
		return ret
	}
	return *o.Sizing
}

// GetSizingOk returns a tuple with the Sizing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetSizingOk() (*ImageWidgetDefinitionSizing, bool) {
	if o == nil || o.Sizing == nil {
		return nil, false
	}
	return o.Sizing, true
}

// HasSizing returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasSizing() bool {
	return o != nil && o.Sizing != nil
}

// SetSizing gets a reference to the given ImageWidgetDefinitionSizing and assigns it to the Sizing field.
func (o *ImageWidgetDefinition) SetSizing(v ImageWidgetDefinitionSizing) {
	o.Sizing = &v
}

// GetType returns the Type field value.
func (o *ImageWidgetDefinition) GetType() ImageWidgetDefinitionType {
	if o == nil {
		var ret ImageWidgetDefinitionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetTypeOk() (*ImageWidgetDefinitionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ImageWidgetDefinition) SetType(v ImageWidgetDefinitionType) {
	o.Type = v
}

// GetUrl returns the Url field value.
func (o *ImageWidgetDefinition) GetUrl() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Url
}

// GetUrlOk returns a tuple with the Url field value
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetUrlOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Url, true
}

// SetUrl sets field value.
func (o *ImageWidgetDefinition) SetUrl(v string) {
	o.Url = v
}

// GetUrlDarkTheme returns the UrlDarkTheme field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetUrlDarkTheme() string {
	if o == nil || o.UrlDarkTheme == nil {
		var ret string
		return ret
	}
	return *o.UrlDarkTheme
}

// GetUrlDarkThemeOk returns a tuple with the UrlDarkTheme field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetUrlDarkThemeOk() (*string, bool) {
	if o == nil || o.UrlDarkTheme == nil {
		return nil, false
	}
	return o.UrlDarkTheme, true
}

// HasUrlDarkTheme returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasUrlDarkTheme() bool {
	return o != nil && o.UrlDarkTheme != nil
}

// SetUrlDarkTheme gets a reference to the given string and assigns it to the UrlDarkTheme field.
func (o *ImageWidgetDefinition) SetUrlDarkTheme(v string) {
	o.UrlDarkTheme = &v
}

// GetVerticalAlign returns the VerticalAlign field value if set, zero value otherwise.
func (o *ImageWidgetDefinition) GetVerticalAlign() WidgetVerticalAlign {
	if o == nil || o.VerticalAlign == nil {
		var ret WidgetVerticalAlign
		return ret
	}
	return *o.VerticalAlign
}

// GetVerticalAlignOk returns a tuple with the VerticalAlign field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ImageWidgetDefinition) GetVerticalAlignOk() (*WidgetVerticalAlign, bool) {
	if o == nil || o.VerticalAlign == nil {
		return nil, false
	}
	return o.VerticalAlign, true
}

// HasVerticalAlign returns a boolean if a field has been set.
func (o *ImageWidgetDefinition) HasVerticalAlign() bool {
	return o != nil && o.VerticalAlign != nil
}

// SetVerticalAlign gets a reference to the given WidgetVerticalAlign and assigns it to the VerticalAlign field.
func (o *ImageWidgetDefinition) SetVerticalAlign(v WidgetVerticalAlign) {
	o.VerticalAlign = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ImageWidgetDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Caption != nil {
		toSerialize["caption"] = o.Caption
	}
	if o.HasBackground != nil {
		toSerialize["has_background"] = o.HasBackground
	}
	if o.HasBorder != nil {
		toSerialize["has_border"] = o.HasBorder
	}
	if o.HorizontalAlign != nil {
		toSerialize["horizontal_align"] = o.HorizontalAlign
	}
	if o.Margin != nil {
		toSerialize["margin"] = o.Margin
	}
	if o.Sizing != nil {
		toSerialize["sizing"] = o.Sizing
	}
	toSerialize["type"] = o.Type
	toSerialize["url"] = o.Url
	if o.UrlDarkTheme != nil {
		toSerialize["url_dark_theme"] = o.UrlDarkTheme
	}
	if o.VerticalAlign != nil {
		toSerialize["vertical_align"] = o.VerticalAlign
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ImageWidgetDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Caption         *string                      `json:"caption,omitempty"`
		HasBackground   *bool                        `json:"has_background,omitempty"`
		HasBorder       *bool                        `json:"has_border,omitempty"`
		HorizontalAlign *WidgetTextAlign             `json:"horizontal_align,omitempty"`
		Margin          *ImageMargin                 `json:"margin,omitempty"`
		Sizing          *ImageWidgetDefinitionSizing `json:"sizing,omitempty"`
		Type            *ImageWidgetDefinitionType   `json:"type"`
		Url             *string                      `json:"url"`
		UrlDarkTheme    *string                      `json:"url_dark_theme,omitempty"`
		VerticalAlign   *WidgetVerticalAlign         `json:"vertical_align,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if all.Url == nil {
		return fmt.Errorf("required field url missing")
	}

	hasInvalidField := false
	o.Caption = all.Caption
	o.HasBackground = all.HasBackground
	o.HasBorder = all.HasBorder
	if all.HorizontalAlign != nil && !all.HorizontalAlign.IsValid() {
		hasInvalidField = true
	} else {
		o.HorizontalAlign = all.HorizontalAlign
	}
	if all.Margin != nil && !all.Margin.IsValid() {
		hasInvalidField = true
	} else {
		o.Margin = all.Margin
	}
	o.Sizing = all.Sizing
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	o.Url = *all.Url
	o.UrlDarkTheme = all.UrlDarkTheme
	if all.VerticalAlign != nil && !all.VerticalAlign.IsValid() {
		hasInvalidField = true
	} else {
		o.VerticalAlign = all.VerticalAlign
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
