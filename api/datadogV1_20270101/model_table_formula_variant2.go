// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TableFormulaVariant2 Table Formula Variant2.
type TableFormulaVariant2 struct {
	// Optional human-readable display alias.
	Alias *string `json:"alias,omitempty"`
	// Table Formula Variant2 Cell Display Mode.
	CellDisplayMode TableFormulaVariant2CellDisplayMode `json:"cell_display_mode"`
	// Table Trend Cell Display Mode Options.
	CellDisplayModeOptions *TableTrendCellDisplayModeOptions `json:"cell_display_mode_options,omitempty"`
	// Conditional formatting rules: either a list of threshold rules or a single range formatting rule.
	ConditionalFormats *ConditionalFormats `json:"conditional_formats,omitempty"`
	// String expression built from queries, formulas, and functions.
	Formula string `json:"formula"`
	// Options for limiting results returned.
	Limit *WidgetFormulaLimit `json:"limit,omitempty"`
	// Widget Number Format.
	NumberFormat *WidgetNumberFormat `json:"number_format,omitempty"`
	// Widget Formula Style.
	Style *WidgetFormulaStyle `json:"style,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewTableFormulaVariant2 instantiates a new TableFormulaVariant2 object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewTableFormulaVariant2(cellDisplayMode TableFormulaVariant2CellDisplayMode, formula string) *TableFormulaVariant2 {
	this := TableFormulaVariant2{}
	this.CellDisplayMode = cellDisplayMode
	this.Formula = formula
	return &this
}

// NewTableFormulaVariant2WithDefaults instantiates a new TableFormulaVariant2 object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewTableFormulaVariant2WithDefaults() *TableFormulaVariant2 {
	this := TableFormulaVariant2{}
	return &this
}

// GetAlias returns the Alias field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetAlias() string {
	if o == nil || o.Alias == nil {
		var ret string
		return ret
	}
	return *o.Alias
}

// GetAliasOk returns a tuple with the Alias field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetAliasOk() (*string, bool) {
	if o == nil || o.Alias == nil {
		return nil, false
	}
	return o.Alias, true
}

// HasAlias returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasAlias() bool {
	return o != nil && o.Alias != nil
}

// SetAlias gets a reference to the given string and assigns it to the Alias field.
func (o *TableFormulaVariant2) SetAlias(v string) {
	o.Alias = &v
}

// GetCellDisplayMode returns the CellDisplayMode field value.
func (o *TableFormulaVariant2) GetCellDisplayMode() TableFormulaVariant2CellDisplayMode {
	if o == nil {
		var ret TableFormulaVariant2CellDisplayMode
		return ret
	}
	return o.CellDisplayMode
}

// GetCellDisplayModeOk returns a tuple with the CellDisplayMode field value
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetCellDisplayModeOk() (*TableFormulaVariant2CellDisplayMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CellDisplayMode, true
}

// SetCellDisplayMode sets field value.
func (o *TableFormulaVariant2) SetCellDisplayMode(v TableFormulaVariant2CellDisplayMode) {
	o.CellDisplayMode = v
}

// GetCellDisplayModeOptions returns the CellDisplayModeOptions field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetCellDisplayModeOptions() TableTrendCellDisplayModeOptions {
	if o == nil || o.CellDisplayModeOptions == nil {
		var ret TableTrendCellDisplayModeOptions
		return ret
	}
	return *o.CellDisplayModeOptions
}

// GetCellDisplayModeOptionsOk returns a tuple with the CellDisplayModeOptions field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetCellDisplayModeOptionsOk() (*TableTrendCellDisplayModeOptions, bool) {
	if o == nil || o.CellDisplayModeOptions == nil {
		return nil, false
	}
	return o.CellDisplayModeOptions, true
}

// HasCellDisplayModeOptions returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasCellDisplayModeOptions() bool {
	return o != nil && o.CellDisplayModeOptions != nil
}

// SetCellDisplayModeOptions gets a reference to the given TableTrendCellDisplayModeOptions and assigns it to the CellDisplayModeOptions field.
func (o *TableFormulaVariant2) SetCellDisplayModeOptions(v TableTrendCellDisplayModeOptions) {
	o.CellDisplayModeOptions = &v
}

// GetConditionalFormats returns the ConditionalFormats field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetConditionalFormats() ConditionalFormats {
	if o == nil || o.ConditionalFormats == nil {
		var ret ConditionalFormats
		return ret
	}
	return *o.ConditionalFormats
}

// GetConditionalFormatsOk returns a tuple with the ConditionalFormats field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetConditionalFormatsOk() (*ConditionalFormats, bool) {
	if o == nil || o.ConditionalFormats == nil {
		return nil, false
	}
	return o.ConditionalFormats, true
}

// HasConditionalFormats returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasConditionalFormats() bool {
	return o != nil && o.ConditionalFormats != nil
}

// SetConditionalFormats gets a reference to the given ConditionalFormats and assigns it to the ConditionalFormats field.
func (o *TableFormulaVariant2) SetConditionalFormats(v ConditionalFormats) {
	o.ConditionalFormats = &v
}

// GetFormula returns the Formula field value.
func (o *TableFormulaVariant2) GetFormula() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Formula
}

// GetFormulaOk returns a tuple with the Formula field value
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetFormulaOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Formula, true
}

// SetFormula sets field value.
func (o *TableFormulaVariant2) SetFormula(v string) {
	o.Formula = v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetLimit() WidgetFormulaLimit {
	if o == nil || o.Limit == nil {
		var ret WidgetFormulaLimit
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetLimitOk() (*WidgetFormulaLimit, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given WidgetFormulaLimit and assigns it to the Limit field.
func (o *TableFormulaVariant2) SetLimit(v WidgetFormulaLimit) {
	o.Limit = &v
}

// GetNumberFormat returns the NumberFormat field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetNumberFormat() WidgetNumberFormat {
	if o == nil || o.NumberFormat == nil {
		var ret WidgetNumberFormat
		return ret
	}
	return *o.NumberFormat
}

// GetNumberFormatOk returns a tuple with the NumberFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetNumberFormatOk() (*WidgetNumberFormat, bool) {
	if o == nil || o.NumberFormat == nil {
		return nil, false
	}
	return o.NumberFormat, true
}

// HasNumberFormat returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasNumberFormat() bool {
	return o != nil && o.NumberFormat != nil
}

// SetNumberFormat gets a reference to the given WidgetNumberFormat and assigns it to the NumberFormat field.
func (o *TableFormulaVariant2) SetNumberFormat(v WidgetNumberFormat) {
	o.NumberFormat = &v
}

// GetStyle returns the Style field value if set, zero value otherwise.
func (o *TableFormulaVariant2) GetStyle() WidgetFormulaStyle {
	if o == nil || o.Style == nil {
		var ret WidgetFormulaStyle
		return ret
	}
	return *o.Style
}

// GetStyleOk returns a tuple with the Style field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *TableFormulaVariant2) GetStyleOk() (*WidgetFormulaStyle, bool) {
	if o == nil || o.Style == nil {
		return nil, false
	}
	return o.Style, true
}

// HasStyle returns a boolean if a field has been set.
func (o *TableFormulaVariant2) HasStyle() bool {
	return o != nil && o.Style != nil
}

// SetStyle gets a reference to the given WidgetFormulaStyle and assigns it to the Style field.
func (o *TableFormulaVariant2) SetStyle(v WidgetFormulaStyle) {
	o.Style = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o TableFormulaVariant2) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Alias != nil {
		toSerialize["alias"] = o.Alias
	}
	toSerialize["cell_display_mode"] = o.CellDisplayMode
	if o.CellDisplayModeOptions != nil {
		toSerialize["cell_display_mode_options"] = o.CellDisplayModeOptions
	}
	if o.ConditionalFormats != nil {
		toSerialize["conditional_formats"] = o.ConditionalFormats
	}
	toSerialize["formula"] = o.Formula
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	if o.NumberFormat != nil {
		toSerialize["number_format"] = o.NumberFormat
	}
	if o.Style != nil {
		toSerialize["style"] = o.Style
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *TableFormulaVariant2) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Alias                  *string                              `json:"alias,omitempty"`
		CellDisplayMode        *TableFormulaVariant2CellDisplayMode `json:"cell_display_mode"`
		CellDisplayModeOptions *TableTrendCellDisplayModeOptions    `json:"cell_display_mode_options,omitempty"`
		ConditionalFormats     *ConditionalFormats                  `json:"conditional_formats,omitempty"`
		Formula                *string                              `json:"formula"`
		Limit                  *WidgetFormulaLimit                  `json:"limit,omitempty"`
		NumberFormat           *WidgetNumberFormat                  `json:"number_format,omitempty"`
		Style                  *WidgetFormulaStyle                  `json:"style,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CellDisplayMode == nil {
		return fmt.Errorf("required field cell_display_mode missing")
	}
	if all.Formula == nil {
		return fmt.Errorf("required field formula missing")
	}

	hasInvalidField := false
	o.Alias = all.Alias
	if !all.CellDisplayMode.IsValid() {
		hasInvalidField = true
	} else {
		o.CellDisplayMode = *all.CellDisplayMode
	}
	if all.CellDisplayModeOptions != nil && all.CellDisplayModeOptions.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.CellDisplayModeOptions = all.CellDisplayModeOptions
	o.ConditionalFormats = all.ConditionalFormats
	o.Formula = *all.Formula
	if all.Limit != nil && all.Limit.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Limit = all.Limit
	if all.NumberFormat != nil && all.NumberFormat.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.NumberFormat = all.NumberFormat
	if all.Style != nil && all.Style.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Style = all.Style

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
