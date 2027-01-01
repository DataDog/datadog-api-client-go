// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorFormulaAndFunctionApmMetricStat Statistic to compute for an APM metric query.
type MonitorFormulaAndFunctionApmMetricStat string

// List of MonitorFormulaAndFunctionApmMetricStat.
const (
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERROR_RATE           MonitorFormulaAndFunctionApmMetricStat = "error_rate"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERRORS_PER_SECOND    MonitorFormulaAndFunctionApmMetricStat = "errors_per_second"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_HITS_PER_SECOND      MonitorFormulaAndFunctionApmMetricStat = "hits_per_second"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_APDEX                MonitorFormulaAndFunctionApmMetricStat = "apdex"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_AVG          MonitorFormulaAndFunctionApmMetricStat = "latency_avg"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P50          MonitorFormulaAndFunctionApmMetricStat = "latency_p50"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P75          MonitorFormulaAndFunctionApmMetricStat = "latency_p75"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P90          MonitorFormulaAndFunctionApmMetricStat = "latency_p90"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P95          MonitorFormulaAndFunctionApmMetricStat = "latency_p95"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P99          MonitorFormulaAndFunctionApmMetricStat = "latency_p99"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERRORS               MonitorFormulaAndFunctionApmMetricStat = "errors"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_HITS                 MonitorFormulaAndFunctionApmMetricStat = "hits"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_MAX          MonitorFormulaAndFunctionApmMetricStat = "latency_max"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P999         MonitorFormulaAndFunctionApmMetricStat = "latency_p999"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_DISTRIBUTION MonitorFormulaAndFunctionApmMetricStat = "latency_distribution"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_TOTAL_TIME           MonitorFormulaAndFunctionApmMetricStat = "total_time"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_SATISFIED            MonitorFormulaAndFunctionApmMetricStat = "satisfied"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_TOLERATING           MonitorFormulaAndFunctionApmMetricStat = "tolerating"
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_APDEX_TOTAL          MonitorFormulaAndFunctionApmMetricStat = "apdex_total"
)

var allowedMonitorFormulaAndFunctionApmMetricStatEnumValues = []MonitorFormulaAndFunctionApmMetricStat{
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERROR_RATE,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERRORS_PER_SECOND,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_HITS_PER_SECOND,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_APDEX,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_AVG,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P50,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P75,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P90,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P95,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P99,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_ERRORS,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_HITS,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_MAX,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_P999,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_LATENCY_DISTRIBUTION,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_TOTAL_TIME,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_SATISFIED,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_TOLERATING,
	MONITORFORMULAANDFUNCTIONAPMMETRICSTAT_APDEX_TOTAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MonitorFormulaAndFunctionApmMetricStat) GetAllowedValues() []MonitorFormulaAndFunctionApmMetricStat {
	return allowedMonitorFormulaAndFunctionApmMetricStatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MonitorFormulaAndFunctionApmMetricStat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MonitorFormulaAndFunctionApmMetricStat(value)
	return nil
}

// NewMonitorFormulaAndFunctionApmMetricStatFromValue returns a pointer to a valid MonitorFormulaAndFunctionApmMetricStat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMonitorFormulaAndFunctionApmMetricStatFromValue(v string) (*MonitorFormulaAndFunctionApmMetricStat, error) {
	ev := MonitorFormulaAndFunctionApmMetricStat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MonitorFormulaAndFunctionApmMetricStat: valid values are %v", v, allowedMonitorFormulaAndFunctionApmMetricStatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MonitorFormulaAndFunctionApmMetricStat) IsValid() bool {
	for _, existing := range allowedMonitorFormulaAndFunctionApmMetricStatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MonitorFormulaAndFunctionApmMetricStat value.
func (v MonitorFormulaAndFunctionApmMetricStat) Ptr() *MonitorFormulaAndFunctionApmMetricStat {
	return &v
}
