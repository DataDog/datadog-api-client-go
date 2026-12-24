// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// WidgetDisplayStyleScaling Widget Display Style Scaling.
type WidgetDisplayStyleScaling string

// List of WidgetDisplayStyleScaling.
const (
	WIDGETDISPLAYSTYLESCALING_RELATIVE WidgetDisplayStyleScaling = "relative"
	WIDGETDISPLAYSTYLESCALING_ABSOLUTE WidgetDisplayStyleScaling = "absolute"
)

var allowedWidgetDisplayStyleScalingEnumValues = []WidgetDisplayStyleScaling{
	WIDGETDISPLAYSTYLESCALING_RELATIVE,
	WIDGETDISPLAYSTYLESCALING_ABSOLUTE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *WidgetDisplayStyleScaling) GetAllowedValues() []WidgetDisplayStyleScaling {
	return allowedWidgetDisplayStyleScalingEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *WidgetDisplayStyleScaling) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = WidgetDisplayStyleScaling(value)
	return nil
}

// NewWidgetDisplayStyleScalingFromValue returns a pointer to a valid WidgetDisplayStyleScaling
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewWidgetDisplayStyleScalingFromValue(v string) (*WidgetDisplayStyleScaling, error) {
	ev := WidgetDisplayStyleScaling(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for WidgetDisplayStyleScaling: valid values are %v", v, allowedWidgetDisplayStyleScalingEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v WidgetDisplayStyleScaling) IsValid() bool {
	for _, existing := range allowedWidgetDisplayStyleScalingEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to WidgetDisplayStyleScaling value.
func (v WidgetDisplayStyleScaling) Ptr() *WidgetDisplayStyleScaling {
	return &v
}
