// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapDataObservabilityLineageQueryDataSource Data source for the query.
type TopologyMapDataObservabilityLineageQueryDataSource string

// List of TopologyMapDataObservabilityLineageQueryDataSource.
const (
	TOPOLOGYMAPDATAOBSERVABILITYLINEAGEQUERYDATASOURCE_DATA_OBSERVABILITY_LINEAGE TopologyMapDataObservabilityLineageQueryDataSource = "data_observability_lineage"
)

var allowedTopologyMapDataObservabilityLineageQueryDataSourceEnumValues = []TopologyMapDataObservabilityLineageQueryDataSource{
	TOPOLOGYMAPDATAOBSERVABILITYLINEAGEQUERYDATASOURCE_DATA_OBSERVABILITY_LINEAGE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TopologyMapDataObservabilityLineageQueryDataSource) GetAllowedValues() []TopologyMapDataObservabilityLineageQueryDataSource {
	return allowedTopologyMapDataObservabilityLineageQueryDataSourceEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TopologyMapDataObservabilityLineageQueryDataSource) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TopologyMapDataObservabilityLineageQueryDataSource(value)
	return nil
}

// NewTopologyMapDataObservabilityLineageQueryDataSourceFromValue returns a pointer to a valid TopologyMapDataObservabilityLineageQueryDataSource
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTopologyMapDataObservabilityLineageQueryDataSourceFromValue(v string) (*TopologyMapDataObservabilityLineageQueryDataSource, error) {
	ev := TopologyMapDataObservabilityLineageQueryDataSource(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TopologyMapDataObservabilityLineageQueryDataSource: valid values are %v", v, allowedTopologyMapDataObservabilityLineageQueryDataSourceEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TopologyMapDataObservabilityLineageQueryDataSource) IsValid() bool {
	for _, existing := range allowedTopologyMapDataObservabilityLineageQueryDataSourceEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TopologyMapDataObservabilityLineageQueryDataSource value.
func (v TopologyMapDataObservabilityLineageQueryDataSource) Ptr() *TopologyMapDataObservabilityLineageQueryDataSource {
	return &v
}
