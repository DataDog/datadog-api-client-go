// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorFormulaAndFunctionApmMetricOperationMode Operation mode used for aggregate operation values.
type MonitorFormulaAndFunctionApmMetricOperationMode string

// List of MonitorFormulaAndFunctionApmMetricOperationMode.
const (
	MONITORFORMULAANDFUNCTIONAPMMETRICOPERATIONMODE_UNION   MonitorFormulaAndFunctionApmMetricOperationMode = "union"
	MONITORFORMULAANDFUNCTIONAPMMETRICOPERATIONMODE_PRIMARY MonitorFormulaAndFunctionApmMetricOperationMode = "primary"
)

var allowedMonitorFormulaAndFunctionApmMetricOperationModeEnumValues = []MonitorFormulaAndFunctionApmMetricOperationMode{
	MONITORFORMULAANDFUNCTIONAPMMETRICOPERATIONMODE_UNION,
	MONITORFORMULAANDFUNCTIONAPMMETRICOPERATIONMODE_PRIMARY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorFormulaAndFunctionApmMetricOperationMode) GetAllowedValues() []MonitorFormulaAndFunctionApmMetricOperationMode {
	return allowedMonitorFormulaAndFunctionApmMetricOperationModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorFormulaAndFunctionApmMetricOperationMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorFormulaAndFunctionApmMetricOperationMode(value)
	return nil
}

// NewMonitorFormulaAndFunctionApmMetricOperationModeFromValue returns a pointer to a valid MonitorFormulaAndFunctionApmMetricOperationMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorFormulaAndFunctionApmMetricOperationModeFromValue(v string) (*MonitorFormulaAndFunctionApmMetricOperationMode, error) {
	ev := MonitorFormulaAndFunctionApmMetricOperationMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorFormulaAndFunctionApmMetricOperationMode: valid values are %v", v, allowedMonitorFormulaAndFunctionApmMetricOperationModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorFormulaAndFunctionApmMetricOperationMode) IsValid() bool {
	for _, existing := range allowedMonitorFormulaAndFunctionApmMetricOperationModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorFormulaAndFunctionApmMetricOperationMode value.
func (v MonitorFormulaAndFunctionApmMetricOperationMode) Ptr() *MonitorFormulaAndFunctionApmMetricOperationMode {
	return &v
}
