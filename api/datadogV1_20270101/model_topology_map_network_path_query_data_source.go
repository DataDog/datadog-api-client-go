// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapNetworkPathQueryDataSource Data source for the query.
type TopologyMapNetworkPathQueryDataSource string

// List of TopologyMapNetworkPathQueryDataSource.
const (
	TOPOLOGYMAPNETWORKPATHQUERYDATASOURCE_NETWORK_PATH TopologyMapNetworkPathQueryDataSource = "network_path"
)

var allowedTopologyMapNetworkPathQueryDataSourceEnumValues = []TopologyMapNetworkPathQueryDataSource{
	TOPOLOGYMAPNETWORKPATHQUERYDATASOURCE_NETWORK_PATH,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TopologyMapNetworkPathQueryDataSource) GetAllowedValues() []TopologyMapNetworkPathQueryDataSource {
	return allowedTopologyMapNetworkPathQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TopologyMapNetworkPathQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TopologyMapNetworkPathQueryDataSource(value)
	return nil
}

// NewTopologyMapNetworkPathQueryDataSourceFromValue returns a pointer to a valid TopologyMapNetworkPathQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTopologyMapNetworkPathQueryDataSourceFromValue(v string) (*TopologyMapNetworkPathQueryDataSource, error) {
	ev := TopologyMapNetworkPathQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TopologyMapNetworkPathQueryDataSource: valid values are %v", v, allowedTopologyMapNetworkPathQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TopologyMapNetworkPathQueryDataSource) IsValid() bool {
	for _, existing := range allowedTopologyMapNetworkPathQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TopologyMapNetworkPathQueryDataSource value.
func (v TopologyMapNetworkPathQueryDataSource) Ptr() *TopologyMapNetworkPathQueryDataSource {
	return &v
}
