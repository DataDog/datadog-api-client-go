// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorSummaryWidgetDefinitionSummaryType Monitor Summary Widget Definition Summary Type.
type MonitorSummaryWidgetDefinitionSummaryType string

// List of MonitorSummaryWidgetDefinitionSummaryType.
const (
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_GROUPS   MonitorSummaryWidgetDefinitionSummaryType = "groups"
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_MONITORS MonitorSummaryWidgetDefinitionSummaryType = "monitors"
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_COMBINED MonitorSummaryWidgetDefinitionSummaryType = "combined"
)

var allowedMonitorSummaryWidgetDefinitionSummaryTypeEnumValues = []MonitorSummaryWidgetDefinitionSummaryType{
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_GROUPS,
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_MONITORS,
	MONITORSUMMARYWIDGETDEFINITIONSUMMARYTYPE_COMBINED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorSummaryWidgetDefinitionSummaryType) GetAllowedValues() []MonitorSummaryWidgetDefinitionSummaryType {
	return allowedMonitorSummaryWidgetDefinitionSummaryTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorSummaryWidgetDefinitionSummaryType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorSummaryWidgetDefinitionSummaryType(value)
	return nil
}

// NewMonitorSummaryWidgetDefinitionSummaryTypeFromValue returns a pointer to a valid MonitorSummaryWidgetDefinitionSummaryType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorSummaryWidgetDefinitionSummaryTypeFromValue(v string) (*MonitorSummaryWidgetDefinitionSummaryType, error) {
	ev := MonitorSummaryWidgetDefinitionSummaryType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorSummaryWidgetDefinitionSummaryType: valid values are %v", v, allowedMonitorSummaryWidgetDefinitionSummaryTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorSummaryWidgetDefinitionSummaryType) IsValid() bool {
	for _, existing := range allowedMonitorSummaryWidgetDefinitionSummaryTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorSummaryWidgetDefinitionSummaryType value.
func (v MonitorSummaryWidgetDefinitionSummaryType) Ptr() *MonitorSummaryWidgetDefinitionSummaryType {
	return &v
}
