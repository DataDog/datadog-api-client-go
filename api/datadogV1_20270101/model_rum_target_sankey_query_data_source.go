// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumTargetSankeyQueryDataSource Data source for the query.
type RumTargetSankeyQueryDataSource string

// List of RumTargetSankeyQueryDataSource.
const (
	RUMTARGETSANKEYQUERYDATASOURCE_RUM               RumTargetSankeyQueryDataSource = "rum"
	RUMTARGETSANKEYQUERYDATASOURCE_PRODUCT_ANALYTICS RumTargetSankeyQueryDataSource = "product_analytics"
)

var allowedRumTargetSankeyQueryDataSourceEnumValues = []RumTargetSankeyQueryDataSource{
	RUMTARGETSANKEYQUERYDATASOURCE_RUM,
	RUMTARGETSANKEYQUERYDATASOURCE_PRODUCT_ANALYTICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RumTargetSankeyQueryDataSource) GetAllowedValues() []RumTargetSankeyQueryDataSource {
	return allowedRumTargetSankeyQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RumTargetSankeyQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RumTargetSankeyQueryDataSource(value)
	return nil
}

// NewRumTargetSankeyQueryDataSourceFromValue returns a pointer to a valid RumTargetSankeyQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRumTargetSankeyQueryDataSourceFromValue(v string) (*RumTargetSankeyQueryDataSource, error) {
	ev := RumTargetSankeyQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RumTargetSankeyQueryDataSource: valid values are %v", v, allowedRumTargetSankeyQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RumTargetSankeyQueryDataSource) IsValid() bool {
	for _, existing := range allowedRumTargetSankeyQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RumTargetSankeyQueryDataSource value.
func (v RumTargetSankeyQueryDataSource) Ptr() *RumTargetSankeyQueryDataSource {
	return &v
}
