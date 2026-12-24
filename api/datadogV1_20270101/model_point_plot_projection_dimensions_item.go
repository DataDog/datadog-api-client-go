// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// PointPlotProjectionDimensionsItem Point Plot Projection Dimensions Item.
type PointPlotProjectionDimensionsItem struct {
	// Optional human-readable display alias.
	Alias *string `json:"alias,omitempty"`
	// Column configuration.
	Column string `json:"column"`
	// Point Plot Projection Dimensions Item Dimension.
	Dimension PointPlotProjectionDimensionsItemDimension `json:"dimension"`
	// Widget Number Format.
	NumberFormat *WidgetNumberFormat `json:"number_format,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewPointPlotProjectionDimensionsItem instantiates a new PointPlotProjectionDimensionsItem object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewPointPlotProjectionDimensionsItem(column string, dimension PointPlotProjectionDimensionsItemDimension) *PointPlotProjectionDimensionsItem {
	this := PointPlotProjectionDimensionsItem{}
	this.Column = column
	this.Dimension = dimension
	return &this
}

// NewPointPlotProjectionDimensionsItemWithDefaults instantiates a new PointPlotProjectionDimensionsItem object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewPointPlotProjectionDimensionsItemWithDefaults() *PointPlotProjectionDimensionsItem {
	this := PointPlotProjectionDimensionsItem{}
	return &this
}

// GetAlias returns the Alias field value if set, zero value otherwise.
func (o *PointPlotProjectionDimensionsItem) GetAlias() string {
	if o == nil || o.Alias == nil {
		var ret string
		return ret
	}
	return *o.Alias
}

// GetAliasOk returns a tuple with the Alias field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PointPlotProjectionDimensionsItem) GetAliasOk() (*string, bool) {
	if o == nil || o.Alias == nil {
		return nil, false
	}
	return o.Alias, true
}

// HasAlias returns a boolean if a field has been set.
func (o *PointPlotProjectionDimensionsItem) HasAlias() bool {
	return o != nil && o.Alias != nil
}

// SetAlias gets a reference to the given string and assigns it to the Alias field.
func (o *PointPlotProjectionDimensionsItem) SetAlias(v string) {
	o.Alias = &v
}

// GetColumn returns the Column field value.
func (o *PointPlotProjectionDimensionsItem) GetColumn() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Column
}

// GetColumnOk returns a tuple with the Column field value
// and a boolean to check if the value has been set.
func (o *PointPlotProjectionDimensionsItem) GetColumnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Column, true
}

// SetColumn sets field value.
func (o *PointPlotProjectionDimensionsItem) SetColumn(v string) {
	o.Column = v
}

// GetDimension returns the Dimension field value.
func (o *PointPlotProjectionDimensionsItem) GetDimension() PointPlotProjectionDimensionsItemDimension {
	if o == nil {
		var ret PointPlotProjectionDimensionsItemDimension
		return ret
	}
	return o.Dimension
}

// GetDimensionOk returns a tuple with the Dimension field value
// and a boolean to check if the value has been set.
func (o *PointPlotProjectionDimensionsItem) GetDimensionOk() (*PointPlotProjectionDimensionsItemDimension, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Dimension, true
}

// SetDimension sets field value.
func (o *PointPlotProjectionDimensionsItem) SetDimension(v PointPlotProjectionDimensionsItemDimension) {
	o.Dimension = v
}

// GetNumberFormat returns the NumberFormat field value if set, zero value otherwise.
func (o *PointPlotProjectionDimensionsItem) GetNumberFormat() WidgetNumberFormat {
	if o == nil || o.NumberFormat == nil {
		var ret WidgetNumberFormat
		return ret
	}
	return *o.NumberFormat
}

// GetNumberFormatOk returns a tuple with the NumberFormat field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *PointPlotProjectionDimensionsItem) GetNumberFormatOk() (*WidgetNumberFormat, bool) {
	if o == nil || o.NumberFormat == nil {
		return nil, false
	}
	return o.NumberFormat, true
}

// HasNumberFormat returns a boolean if a field has been set.
func (o *PointPlotProjectionDimensionsItem) HasNumberFormat() bool {
	return o != nil && o.NumberFormat != nil
}

// SetNumberFormat gets a reference to the given WidgetNumberFormat and assigns it to the NumberFormat field.
func (o *PointPlotProjectionDimensionsItem) SetNumberFormat(v WidgetNumberFormat) {
	o.NumberFormat = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o PointPlotProjectionDimensionsItem) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Alias != nil {
		toSerialize["alias"] = o.Alias
	}
	toSerialize["column"] = o.Column
	toSerialize["dimension"] = o.Dimension
	if o.NumberFormat != nil {
		toSerialize["number_format"] = o.NumberFormat
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *PointPlotProjectionDimensionsItem) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Alias        *string                                     `json:"alias,omitempty"`
		Column       *string                                     `json:"column"`
		Dimension    *PointPlotProjectionDimensionsItemDimension `json:"dimension"`
		NumberFormat *WidgetNumberFormat                         `json:"number_format,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Column == nil {
		return fmt.Errorf("required field column missing")
	}
	if all.Dimension == nil {
		return fmt.Errorf("required field dimension missing")
	}

	hasInvalidField := false
	o.Alias = all.Alias
	o.Column = *all.Column
	if !all.Dimension.IsValid() {
		hasInvalidField = true
	} else {
		o.Dimension = *all.Dimension
	}
	if all.NumberFormat != nil && all.NumberFormat.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.NumberFormat = all.NumberFormat

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
