// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BetweenModeQueryDataSource Data source for the query.
type BetweenModeQueryDataSource string

// List of BetweenModeQueryDataSource.
const (
	BETWEENMODEQUERYDATASOURCE_PRODUCT_ANALYTICS_JOURNEY BetweenModeQueryDataSource = "product_analytics_journey"
	BETWEENMODEQUERYDATASOURCE_RUM_JOURNEY               BetweenModeQueryDataSource = "rum_journey"
)

var allowedBetweenModeQueryDataSourceEnumValues = []BetweenModeQueryDataSource{
	BETWEENMODEQUERYDATASOURCE_PRODUCT_ANALYTICS_JOURNEY,
	BETWEENMODEQUERYDATASOURCE_RUM_JOURNEY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BetweenModeQueryDataSource) GetAllowedValues() []BetweenModeQueryDataSource {
	return allowedBetweenModeQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BetweenModeQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BetweenModeQueryDataSource(value)
	return nil
}

// NewBetweenModeQueryDataSourceFromValue returns a pointer to a valid BetweenModeQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBetweenModeQueryDataSourceFromValue(v string) (*BetweenModeQueryDataSource, error) {
	ev := BetweenModeQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BetweenModeQueryDataSource: valid values are %v", v, allowedBetweenModeQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BetweenModeQueryDataSource) IsValid() bool {
	for _, existing := range allowedBetweenModeQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BetweenModeQueryDataSource value.
func (v BetweenModeQueryDataSource) Ptr() *BetweenModeQueryDataSource {
	return &v
}
