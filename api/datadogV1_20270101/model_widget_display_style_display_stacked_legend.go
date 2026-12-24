// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetDisplayStyleDisplayStackedLegend Widget Display Style Display Stacked Legend.
type WidgetDisplayStyleDisplayStackedLegend string

// List of WidgetDisplayStyleDisplayStackedLegend.
const (
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_NONE      WidgetDisplayStyleDisplayStackedLegend = "none"
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_INLINE    WidgetDisplayStyleDisplayStackedLegend = "inline"
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_AUTOMATIC WidgetDisplayStyleDisplayStackedLegend = "automatic"
)

var allowedWidgetDisplayStyleDisplayStackedLegendEnumValues = []WidgetDisplayStyleDisplayStackedLegend{
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_NONE,
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_INLINE,
	WIDGETDISPLAYSTYLEDISPLAYSTACKEDLEGEND_AUTOMATIC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetDisplayStyleDisplayStackedLegend) GetAllowedValues() []WidgetDisplayStyleDisplayStackedLegend {
	return allowedWidgetDisplayStyleDisplayStackedLegendEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetDisplayStyleDisplayStackedLegend) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetDisplayStyleDisplayStackedLegend(value)
	return nil
}

// NewWidgetDisplayStyleDisplayStackedLegendFromValue returns a pointer to a valid WidgetDisplayStyleDisplayStackedLegend
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetDisplayStyleDisplayStackedLegendFromValue(v string) (*WidgetDisplayStyleDisplayStackedLegend, error) {
	ev := WidgetDisplayStyleDisplayStackedLegend(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetDisplayStyleDisplayStackedLegend: valid values are %v", v, allowedWidgetDisplayStyleDisplayStackedLegendEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetDisplayStyleDisplayStackedLegend) IsValid() bool {
	for _, existing := range allowedWidgetDisplayStyleDisplayStackedLegendEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetDisplayStyleDisplayStackedLegend value.
func (v WidgetDisplayStyleDisplayStackedLegend) Ptr() *WidgetDisplayStyleDisplayStackedLegend {
	return &v
}
