// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorFormulaAndFunctionApmMetricSpanKind Span kind to query. Required when `operation_mode` is `union`. Must not be set when `operation_mode` is `primary`.
type MonitorFormulaAndFunctionApmMetricSpanKind string

// List of MonitorFormulaAndFunctionApmMetricSpanKind.
const (
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_SERVER   MonitorFormulaAndFunctionApmMetricSpanKind = "server"
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_CLIENT   MonitorFormulaAndFunctionApmMetricSpanKind = "client"
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_PRODUCER MonitorFormulaAndFunctionApmMetricSpanKind = "producer"
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_CONSUMER MonitorFormulaAndFunctionApmMetricSpanKind = "consumer"
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_INTERNAL MonitorFormulaAndFunctionApmMetricSpanKind = "internal"
)

var allowedMonitorFormulaAndFunctionApmMetricSpanKindEnumValues = []MonitorFormulaAndFunctionApmMetricSpanKind{
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_SERVER,
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_CLIENT,
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_PRODUCER,
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_CONSUMER,
	MONITORFORMULAANDFUNCTIONAPMMETRICSPANKIND_INTERNAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorFormulaAndFunctionApmMetricSpanKind) GetAllowedValues() []MonitorFormulaAndFunctionApmMetricSpanKind {
	return allowedMonitorFormulaAndFunctionApmMetricSpanKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorFormulaAndFunctionApmMetricSpanKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorFormulaAndFunctionApmMetricSpanKind(value)
	return nil
}

// NewMonitorFormulaAndFunctionApmMetricSpanKindFromValue returns a pointer to a valid MonitorFormulaAndFunctionApmMetricSpanKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorFormulaAndFunctionApmMetricSpanKindFromValue(v string) (*MonitorFormulaAndFunctionApmMetricSpanKind, error) {
	ev := MonitorFormulaAndFunctionApmMetricSpanKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorFormulaAndFunctionApmMetricSpanKind: valid values are %v", v, allowedMonitorFormulaAndFunctionApmMetricSpanKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorFormulaAndFunctionApmMetricSpanKind) IsValid() bool {
	for _, existing := range allowedMonitorFormulaAndFunctionApmMetricSpanKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorFormulaAndFunctionApmMetricSpanKind value.
func (v MonitorFormulaAndFunctionApmMetricSpanKind) Ptr() *MonitorFormulaAndFunctionApmMetricSpanKind {
	return &v
}
