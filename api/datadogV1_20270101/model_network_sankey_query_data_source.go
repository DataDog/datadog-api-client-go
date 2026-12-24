// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyQueryDataSource Network data sources, used in NDM and CNM products respectively
type NetworkSankeyQueryDataSource string

// List of NetworkSankeyQueryDataSource.
const (
	NETWORKSANKEYQUERYDATASOURCE_NETWORK              NetworkSankeyQueryDataSource = "network"
	NETWORKSANKEYQUERYDATASOURCE_NETWORK_DEVICE_FLOWS NetworkSankeyQueryDataSource = "network_device_flows"
)

var allowedNetworkSankeyQueryDataSourceEnumValues = []NetworkSankeyQueryDataSource{
	NETWORKSANKEYQUERYDATASOURCE_NETWORK,
	NETWORKSANKEYQUERYDATASOURCE_NETWORK_DEVICE_FLOWS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NetworkSankeyQueryDataSource) GetAllowedValues() []NetworkSankeyQueryDataSource {
	return allowedNetworkSankeyQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NetworkSankeyQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NetworkSankeyQueryDataSource(value)
	return nil
}

// NewNetworkSankeyQueryDataSourceFromValue returns a pointer to a valid NetworkSankeyQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNetworkSankeyQueryDataSourceFromValue(v string) (*NetworkSankeyQueryDataSource, error) {
	ev := NetworkSankeyQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NetworkSankeyQueryDataSource: valid values are %v", v, allowedNetworkSankeyQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NetworkSankeyQueryDataSource) IsValid() bool {
	for _, existing := range allowedNetworkSankeyQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NetworkSankeyQueryDataSource value.
func (v NetworkSankeyQueryDataSource) Ptr() *NetworkSankeyQueryDataSource {
	return &v
}
