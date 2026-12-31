// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RetentionQueryDataSource Data source for the query.
type RetentionQueryDataSource string

// List of RetentionQueryDataSource.
const (
	RETENTIONQUERYDATASOURCE_PRODUCT_ANALYTICS_RETENTION RetentionQueryDataSource = "product_analytics_retention"
)

var allowedRetentionQueryDataSourceEnumValues = []RetentionQueryDataSource{
	RETENTIONQUERYDATASOURCE_PRODUCT_ANALYTICS_RETENTION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RetentionQueryDataSource) GetAllowedValues() []RetentionQueryDataSource {
	return allowedRetentionQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RetentionQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RetentionQueryDataSource(value)
	return nil
}

// NewRetentionQueryDataSourceFromValue returns a pointer to a valid RetentionQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRetentionQueryDataSourceFromValue(v string) (*RetentionQueryDataSource, error) {
	ev := RetentionQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RetentionQueryDataSource: valid values are %v", v, allowedRetentionQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RetentionQueryDataSource) IsValid() bool {
	for _, existing := range allowedRetentionQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RetentionQueryDataSource value.
func (v RetentionQueryDataSource) Ptr() *RetentionQueryDataSource {
	return &v
}
