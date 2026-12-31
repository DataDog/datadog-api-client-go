// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// BackendRetentionGridQueryDataSource Data source for the query.
type BackendRetentionGridQueryDataSource string

// List of BackendRetentionGridQueryDataSource.
const (
	BACKENDRETENTIONGRIDQUERYDATASOURCE_PRODUCT_ANALYTICS_RETENTION BackendRetentionGridQueryDataSource = "product_analytics_retention"
)

var allowedBackendRetentionGridQueryDataSourceEnumValues = []BackendRetentionGridQueryDataSource{
	BACKENDRETENTIONGRIDQUERYDATASOURCE_PRODUCT_ANALYTICS_RETENTION,
}

// GetAllowedValues reeturns the list of possible values.
func (v *BackendRetentionGridQueryDataSource) GetAllowedValues() []BackendRetentionGridQueryDataSource {
	return allowedBackendRetentionGridQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *BackendRetentionGridQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = BackendRetentionGridQueryDataSource(value)
	return nil
}

// NewBackendRetentionGridQueryDataSourceFromValue returns a pointer to a valid BackendRetentionGridQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewBackendRetentionGridQueryDataSourceFromValue(v string) (*BackendRetentionGridQueryDataSource, error) {
	ev := BackendRetentionGridQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for BackendRetentionGridQueryDataSource: valid values are %v", v, allowedBackendRetentionGridQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v BackendRetentionGridQueryDataSource) IsValid() bool {
	for _, existing := range allowedBackendRetentionGridQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to BackendRetentionGridQueryDataSource value.
func (v BackendRetentionGridQueryDataSource) Ptr() *BackendRetentionGridQueryDataSource {
	return &v
}
