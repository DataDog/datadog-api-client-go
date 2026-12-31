// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetLegendLayout Layout of the widget legend.
type WidgetLegendLayout string

// List of WidgetLegendLayout.
const (
	WIDGETLEGENDLAYOUT_AUTO       WidgetLegendLayout = "auto"
	WIDGETLEGENDLAYOUT_VERTICAL   WidgetLegendLayout = "vertical"
	WIDGETLEGENDLAYOUT_HORIZONTAL WidgetLegendLayout = "horizontal"
)

var allowedWidgetLegendLayoutEnumValues = []WidgetLegendLayout{
	WIDGETLEGENDLAYOUT_AUTO,
	WIDGETLEGENDLAYOUT_VERTICAL,
	WIDGETLEGENDLAYOUT_HORIZONTAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetLegendLayout) GetAllowedValues() []WidgetLegendLayout {
	return allowedWidgetLegendLayoutEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetLegendLayout) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetLegendLayout(value)
	return nil
}

// NewWidgetLegendLayoutFromValue returns a pointer to a valid WidgetLegendLayout
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetLegendLayoutFromValue(v string) (*WidgetLegendLayout, error) {
	ev := WidgetLegendLayout(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetLegendLayout: valid values are %v", v, allowedWidgetLegendLayoutEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetLegendLayout) IsValid() bool {
	for _, existing := range allowedWidgetLegendLayoutEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetLegendLayout value.
func (v WidgetLegendLayout) Ptr() *WidgetLegendLayout {
	return &v
}
