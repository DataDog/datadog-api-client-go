// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorFormulaAndFunctionApmMetricDataSource Data source for APM metric queries.
type MonitorFormulaAndFunctionApmMetricDataSource string

// List of MonitorFormulaAndFunctionApmMetricDataSource.
const (
	MONITORFORMULAANDFUNCTIONAPMMETRICDATASOURCE_APM_METRICS MonitorFormulaAndFunctionApmMetricDataSource = "apm_metrics"
)

var allowedMonitorFormulaAndFunctionApmMetricDataSourceEnumValues = []MonitorFormulaAndFunctionApmMetricDataSource{
	MONITORFORMULAANDFUNCTIONAPMMETRICDATASOURCE_APM_METRICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorFormulaAndFunctionApmMetricDataSource) GetAllowedValues() []MonitorFormulaAndFunctionApmMetricDataSource {
	return allowedMonitorFormulaAndFunctionApmMetricDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorFormulaAndFunctionApmMetricDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorFormulaAndFunctionApmMetricDataSource(value)
	return nil
}

// NewMonitorFormulaAndFunctionApmMetricDataSourceFromValue returns a pointer to a valid MonitorFormulaAndFunctionApmMetricDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorFormulaAndFunctionApmMetricDataSourceFromValue(v string) (*MonitorFormulaAndFunctionApmMetricDataSource, error) {
	ev := MonitorFormulaAndFunctionApmMetricDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorFormulaAndFunctionApmMetricDataSource: valid values are %v", v, allowedMonitorFormulaAndFunctionApmMetricDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorFormulaAndFunctionApmMetricDataSource) IsValid() bool {
	for _, existing := range allowedMonitorFormulaAndFunctionApmMetricDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorFormulaAndFunctionApmMetricDataSource value.
func (v MonitorFormulaAndFunctionApmMetricDataSource) Ptr() *MonitorFormulaAndFunctionApmMetricDataSource {
	return &v
}
