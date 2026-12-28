// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MetricPercentileAggregationType The type of percentile aggregation resource.
type MetricPercentileAggregationType string

// List of MetricPercentileAggregationType.
const (
	METRICPERCENTILEAGGREGATIONTYPE_PERCENTILE_AGGREGATIONS MetricPercentileAggregationType = "percentile_aggregations"
)

var allowedMetricPercentileAggregationTypeEnumValues = []MetricPercentileAggregationType{
	METRICPERCENTILEAGGREGATIONTYPE_PERCENTILE_AGGREGATIONS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *MetricPercentileAggregationType) GetAllowedValues() []MetricPercentileAggregationType {
	return allowedMetricPercentileAggregationTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *MetricPercentileAggregationType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = MetricPercentileAggregationType(value)
	return nil
}

// NewMetricPercentileAggregationTypeFromValue returns a pointer to a valid MetricPercentileAggregationType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewMetricPercentileAggregationTypeFromValue(v string) (*MetricPercentileAggregationType, error) {
	ev := MetricPercentileAggregationType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for MetricPercentileAggregationType: valid values are %v", v, allowedMetricPercentileAggregationTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v MetricPercentileAggregationType) IsValid() bool {
	for _, existing := range allowedMetricPercentileAggregationTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to MetricPercentileAggregationType value.
func (v MetricPercentileAggregationType) Ptr() *MetricPercentileAggregationType {
	return &v
}
