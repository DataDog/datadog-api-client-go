// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorSummaryWidgetDefinitionLastTriggeredFormat Monitor Summary Widget Definition Last Triggered Format.
type MonitorSummaryWidgetDefinitionLastTriggeredFormat string

// List of MonitorSummaryWidgetDefinitionLastTriggeredFormat.
const (
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_BOTH     MonitorSummaryWidgetDefinitionLastTriggeredFormat = "both"
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_RELATIVE MonitorSummaryWidgetDefinitionLastTriggeredFormat = "relative"
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_ABSOLUTE MonitorSummaryWidgetDefinitionLastTriggeredFormat = "absolute"
)

var allowedMonitorSummaryWidgetDefinitionLastTriggeredFormatEnumValues = []MonitorSummaryWidgetDefinitionLastTriggeredFormat{
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_BOTH,
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_RELATIVE,
	MONITORSUMMARYWIDGETDEFINITIONLASTTRIGGEREDFORMAT_ABSOLUTE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorSummaryWidgetDefinitionLastTriggeredFormat) GetAllowedValues() []MonitorSummaryWidgetDefinitionLastTriggeredFormat {
	return allowedMonitorSummaryWidgetDefinitionLastTriggeredFormatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorSummaryWidgetDefinitionLastTriggeredFormat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorSummaryWidgetDefinitionLastTriggeredFormat(value)
	return nil
}

// NewMonitorSummaryWidgetDefinitionLastTriggeredFormatFromValue returns a pointer to a valid MonitorSummaryWidgetDefinitionLastTriggeredFormat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorSummaryWidgetDefinitionLastTriggeredFormatFromValue(v string) (*MonitorSummaryWidgetDefinitionLastTriggeredFormat, error) {
	ev := MonitorSummaryWidgetDefinitionLastTriggeredFormat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorSummaryWidgetDefinitionLastTriggeredFormat: valid values are %v", v, allowedMonitorSummaryWidgetDefinitionLastTriggeredFormatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorSummaryWidgetDefinitionLastTriggeredFormat) IsValid() bool {
	for _, existing := range allowedMonitorSummaryWidgetDefinitionLastTriggeredFormatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorSummaryWidgetDefinitionLastTriggeredFormat value.
func (v MonitorSummaryWidgetDefinitionLastTriggeredFormat) Ptr() *MonitorSummaryWidgetDefinitionLastTriggeredFormat {
	return &v
}
