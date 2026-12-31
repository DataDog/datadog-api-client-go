// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorSummaryWidgetDefinitionDisplayFormat Monitor Summary Widget Definition Display Format.
type MonitorSummaryWidgetDefinitionDisplayFormat string

// List of MonitorSummaryWidgetDefinitionDisplayFormat.
const (
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_COUNTS        MonitorSummaryWidgetDefinitionDisplayFormat = "counts"
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_COUNTSANDLIST MonitorSummaryWidgetDefinitionDisplayFormat = "countsAndList"
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_LIST          MonitorSummaryWidgetDefinitionDisplayFormat = "list"
)

var allowedMonitorSummaryWidgetDefinitionDisplayFormatEnumValues = []MonitorSummaryWidgetDefinitionDisplayFormat{
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_COUNTS,
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_COUNTSANDLIST,
	MONITORSUMMARYWIDGETDEFINITIONDISPLAYFORMAT_LIST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorSummaryWidgetDefinitionDisplayFormat) GetAllowedValues() []MonitorSummaryWidgetDefinitionDisplayFormat {
	return allowedMonitorSummaryWidgetDefinitionDisplayFormatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorSummaryWidgetDefinitionDisplayFormat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorSummaryWidgetDefinitionDisplayFormat(value)
	return nil
}

// NewMonitorSummaryWidgetDefinitionDisplayFormatFromValue returns a pointer to a valid MonitorSummaryWidgetDefinitionDisplayFormat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorSummaryWidgetDefinitionDisplayFormatFromValue(v string) (*MonitorSummaryWidgetDefinitionDisplayFormat, error) {
	ev := MonitorSummaryWidgetDefinitionDisplayFormat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorSummaryWidgetDefinitionDisplayFormat: valid values are %v", v, allowedMonitorSummaryWidgetDefinitionDisplayFormatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorSummaryWidgetDefinitionDisplayFormat) IsValid() bool {
	for _, existing := range allowedMonitorSummaryWidgetDefinitionDisplayFormatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorSummaryWidgetDefinitionDisplayFormat value.
func (v MonitorSummaryWidgetDefinitionDisplayFormat) Ptr() *MonitorSummaryWidgetDefinitionDisplayFormat {
	return &v
}
