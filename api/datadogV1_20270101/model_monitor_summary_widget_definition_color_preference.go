// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorSummaryWidgetDefinitionColorPreference Monitor Summary Widget Definition Color Preference.
type MonitorSummaryWidgetDefinitionColorPreference string

// List of MonitorSummaryWidgetDefinitionColorPreference.
const (
	MONITORSUMMARYWIDGETDEFINITIONCOLORPREFERENCE_TEXT       MonitorSummaryWidgetDefinitionColorPreference = "text"
	MONITORSUMMARYWIDGETDEFINITIONCOLORPREFERENCE_BACKGROUND MonitorSummaryWidgetDefinitionColorPreference = "background"
)

var allowedMonitorSummaryWidgetDefinitionColorPreferenceEnumValues = []MonitorSummaryWidgetDefinitionColorPreference{
	MONITORSUMMARYWIDGETDEFINITIONCOLORPREFERENCE_TEXT,
	MONITORSUMMARYWIDGETDEFINITIONCOLORPREFERENCE_BACKGROUND,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorSummaryWidgetDefinitionColorPreference) GetAllowedValues() []MonitorSummaryWidgetDefinitionColorPreference {
	return allowedMonitorSummaryWidgetDefinitionColorPreferenceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorSummaryWidgetDefinitionColorPreference) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorSummaryWidgetDefinitionColorPreference(value)
	return nil
}

// NewMonitorSummaryWidgetDefinitionColorPreferenceFromValue returns a pointer to a valid MonitorSummaryWidgetDefinitionColorPreference
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorSummaryWidgetDefinitionColorPreferenceFromValue(v string) (*MonitorSummaryWidgetDefinitionColorPreference, error) {
	ev := MonitorSummaryWidgetDefinitionColorPreference(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorSummaryWidgetDefinitionColorPreference: valid values are %v", v, allowedMonitorSummaryWidgetDefinitionColorPreferenceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorSummaryWidgetDefinitionColorPreference) IsValid() bool {
	for _, existing := range allowedMonitorSummaryWidgetDefinitionColorPreferenceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorSummaryWidgetDefinitionColorPreference value.
func (v MonitorSummaryWidgetDefinitionColorPreference) Ptr() *MonitorSummaryWidgetDefinitionColorPreference {
	return &v
}
