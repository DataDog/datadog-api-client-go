// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumSourceSankeyQueryDataSource Data source for the query.
type RumSourceSankeyQueryDataSource string

// List of RumSourceSankeyQueryDataSource.
const (
	RUMSOURCESANKEYQUERYDATASOURCE_RUM               RumSourceSankeyQueryDataSource = "rum"
	RUMSOURCESANKEYQUERYDATASOURCE_PRODUCT_ANALYTICS RumSourceSankeyQueryDataSource = "product_analytics"
)

var allowedRumSourceSankeyQueryDataSourceEnumValues = []RumSourceSankeyQueryDataSource{
	RUMSOURCESANKEYQUERYDATASOURCE_RUM,
	RUMSOURCESANKEYQUERYDATASOURCE_PRODUCT_ANALYTICS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RumSourceSankeyQueryDataSource) GetAllowedValues() []RumSourceSankeyQueryDataSource {
	return allowedRumSourceSankeyQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RumSourceSankeyQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RumSourceSankeyQueryDataSource(value)
	return nil
}

// NewRumSourceSankeyQueryDataSourceFromValue returns a pointer to a valid RumSourceSankeyQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRumSourceSankeyQueryDataSourceFromValue(v string) (*RumSourceSankeyQueryDataSource, error) {
	ev := RumSourceSankeyQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RumSourceSankeyQueryDataSource: valid values are %v", v, allowedRumSourceSankeyQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RumSourceSankeyQueryDataSource) IsValid() bool {
	for _, existing := range allowedRumSourceSankeyQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RumSourceSankeyQueryDataSource value.
func (v RumSourceSankeyQueryDataSource) Ptr() *RumSourceSankeyQueryDataSource {
	return &v
}
