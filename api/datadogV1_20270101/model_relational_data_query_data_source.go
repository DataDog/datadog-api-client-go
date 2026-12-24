// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RelationalDataQueryDataSource Table source type to query: `reference_table` for customer-managed reference tables, or `managed_resource` for Datadog-managed resource tables.
type RelationalDataQueryDataSource string

// List of RelationalDataQueryDataSource.
const (
	RELATIONALDATAQUERYDATASOURCE_REFERENCE_TABLE  RelationalDataQueryDataSource = "reference_table"
	RELATIONALDATAQUERYDATASOURCE_MANAGED_RESOURCE RelationalDataQueryDataSource = "managed_resource"
)

var allowedRelationalDataQueryDataSourceEnumValues = []RelationalDataQueryDataSource{
	RELATIONALDATAQUERYDATASOURCE_REFERENCE_TABLE,
	RELATIONALDATAQUERYDATASOURCE_MANAGED_RESOURCE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RelationalDataQueryDataSource) GetAllowedValues() []RelationalDataQueryDataSource {
	return allowedRelationalDataQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RelationalDataQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RelationalDataQueryDataSource(value)
	return nil
}

// NewRelationalDataQueryDataSourceFromValue returns a pointer to a valid RelationalDataQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRelationalDataQueryDataSourceFromValue(v string) (*RelationalDataQueryDataSource, error) {
	ev := RelationalDataQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RelationalDataQueryDataSource: valid values are %v", v, allowedRelationalDataQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RelationalDataQueryDataSource) IsValid() bool {
	for _, existing := range allowedRelationalDataQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RelationalDataQueryDataSource value.
func (v RelationalDataQueryDataSource) Ptr() *RelationalDataQueryDataSource {
	return &v
}
