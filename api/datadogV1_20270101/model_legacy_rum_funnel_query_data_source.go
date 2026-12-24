// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// LegacyRumFunnelQueryDataSource Data source for the query.
type LegacyRumFunnelQueryDataSource string

// List of LegacyRumFunnelQueryDataSource.
const (
	LEGACYRUMFUNNELQUERYDATASOURCE_RUM LegacyRumFunnelQueryDataSource = "rum"
)

var allowedLegacyRumFunnelQueryDataSourceEnumValues = []LegacyRumFunnelQueryDataSource{
	LEGACYRUMFUNNELQUERYDATASOURCE_RUM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *LegacyRumFunnelQueryDataSource) GetAllowedValues() []LegacyRumFunnelQueryDataSource {
	return allowedLegacyRumFunnelQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *LegacyRumFunnelQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = LegacyRumFunnelQueryDataSource(value)
	return nil
}

// NewLegacyRumFunnelQueryDataSourceFromValue returns a pointer to a valid LegacyRumFunnelQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewLegacyRumFunnelQueryDataSourceFromValue(v string) (*LegacyRumFunnelQueryDataSource, error) {
	ev := LegacyRumFunnelQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for LegacyRumFunnelQueryDataSource: valid values are %v", v, allowedLegacyRumFunnelQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v LegacyRumFunnelQueryDataSource) IsValid() bool {
	for _, existing := range allowedLegacyRumFunnelQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to LegacyRumFunnelQueryDataSource value.
func (v LegacyRumFunnelQueryDataSource) Ptr() *LegacyRumFunnelQueryDataSource {
	return &v
}
