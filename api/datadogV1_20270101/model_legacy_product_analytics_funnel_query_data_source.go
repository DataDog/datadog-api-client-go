// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyProductAnalyticsFunnelQueryDataSource Data source for the query.
type LegacyProductAnalyticsFunnelQueryDataSource string

// List of LegacyProductAnalyticsFunnelQueryDataSource.
const (
	LEGACYPRODUCTANALYTICSFUNNELQUERYDATASOURCE_PRODUCT_ANALYTICS LegacyProductAnalyticsFunnelQueryDataSource = "product_analytics"
)

var allowedLegacyProductAnalyticsFunnelQueryDataSourceEnumValues = []LegacyProductAnalyticsFunnelQueryDataSource{
	LEGACYPRODUCTANALYTICSFUNNELQUERYDATASOURCE_PRODUCT_ANALYTICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LegacyProductAnalyticsFunnelQueryDataSource) GetAllowedValues() []LegacyProductAnalyticsFunnelQueryDataSource {
	return allowedLegacyProductAnalyticsFunnelQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LegacyProductAnalyticsFunnelQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LegacyProductAnalyticsFunnelQueryDataSource(value)
	return nil
}

// NewLegacyProductAnalyticsFunnelQueryDataSourceFromValue returns a pointer to a valid LegacyProductAnalyticsFunnelQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLegacyProductAnalyticsFunnelQueryDataSourceFromValue(v string) (*LegacyProductAnalyticsFunnelQueryDataSource, error) {
	ev := LegacyProductAnalyticsFunnelQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LegacyProductAnalyticsFunnelQueryDataSource: valid values are %v", v, allowedLegacyProductAnalyticsFunnelQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LegacyProductAnalyticsFunnelQueryDataSource) IsValid() bool {
	for _, existing := range allowedLegacyProductAnalyticsFunnelQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LegacyProductAnalyticsFunnelQueryDataSource value.
func (v LegacyProductAnalyticsFunnelQueryDataSource) Ptr() *LegacyProductAnalyticsFunnelQueryDataSource {
	return &v
}
