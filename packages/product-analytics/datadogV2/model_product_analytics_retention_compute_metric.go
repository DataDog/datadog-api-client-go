// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ProductAnalyticsRetentionComputeMetric The retention metric to compute. Use `__dd.retention` for the number of retained entities, or
// `__dd.retention_rate` for the share of the cohort that was retained. The API rejects any other value.
type ProductAnalyticsRetentionComputeMetric string

// List of ProductAnalyticsRetentionComputeMetric.
const (
	PRODUCTANALYTICSRETENTIONCOMPUTEMETRIC_RETENTION      ProductAnalyticsRetentionComputeMetric = "__dd.retention"
	PRODUCTANALYTICSRETENTIONCOMPUTEMETRIC_RETENTION_RATE ProductAnalyticsRetentionComputeMetric = "__dd.retention_rate"
)

var allowedProductAnalyticsRetentionComputeMetricEnumValues = []ProductAnalyticsRetentionComputeMetric{
	PRODUCTANALYTICSRETENTIONCOMPUTEMETRIC_RETENTION,
	PRODUCTANALYTICSRETENTIONCOMPUTEMETRIC_RETENTION_RATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ProductAnalyticsRetentionComputeMetric) GetAllowedValues() []ProductAnalyticsRetentionComputeMetric {
	return allowedProductAnalyticsRetentionComputeMetricEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ProductAnalyticsRetentionComputeMetric) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ProductAnalyticsRetentionComputeMetric(value)
	return nil
}

// NewProductAnalyticsRetentionComputeMetricFromValue returns a pointer to a valid ProductAnalyticsRetentionComputeMetric
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewProductAnalyticsRetentionComputeMetricFromValue(v string) (*ProductAnalyticsRetentionComputeMetric, error) {
	ev := ProductAnalyticsRetentionComputeMetric(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ProductAnalyticsRetentionComputeMetric: valid values are %v", v, allowedProductAnalyticsRetentionComputeMetricEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ProductAnalyticsRetentionComputeMetric) IsValid() bool {
	for _, existing := range allowedProductAnalyticsRetentionComputeMetricEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ProductAnalyticsRetentionComputeMetric value.
func (v ProductAnalyticsRetentionComputeMetric) Ptr() *ProductAnalyticsRetentionComputeMetric {
	return &v
}
