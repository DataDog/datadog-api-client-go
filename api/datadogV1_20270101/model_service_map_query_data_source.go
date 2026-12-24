// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ServiceMapQueryDataSource Data source for the query.
type ServiceMapQueryDataSource string

// List of ServiceMapQueryDataSource.
const (
	SERVICEMAPQUERYDATASOURCE_SERVICE_MAP ServiceMapQueryDataSource = "service_map"
)

var allowedServiceMapQueryDataSourceEnumValues = []ServiceMapQueryDataSource{
	SERVICEMAPQUERYDATASOURCE_SERVICE_MAP,
}

// GetAllowedValues reeturns the list of possible values.
func (v *ServiceMapQueryDataSource) GetAllowedValues() []ServiceMapQueryDataSource {
	return allowedServiceMapQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *ServiceMapQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = ServiceMapQueryDataSource(value)
	return nil
}

// NewServiceMapQueryDataSourceFromValue returns a pointer to a valid ServiceMapQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewServiceMapQueryDataSourceFromValue(v string) (*ServiceMapQueryDataSource, error) {
	ev := ServiceMapQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for ServiceMapQueryDataSource: valid values are %v", v, allowedServiceMapQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v ServiceMapQueryDataSource) IsValid() bool {
	for _, existing := range allowedServiceMapQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to ServiceMapQueryDataSource value.
func (v ServiceMapQueryDataSource) Ptr() *ServiceMapQueryDataSource {
	return &v
}
