// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TopologyMapNetworkPathQueryTestIdsItemIdType Topology Map Network Path Query Test Ids Item Id Type.
type TopologyMapNetworkPathQueryTestIdsItemIdType string

// List of TopologyMapNetworkPathQueryTestIdsItemIdType.
const (
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_ID           TopologyMapNetworkPathQueryTestIdsItemIdType = "test_id"
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_CONFIG_ID    TopologyMapNetworkPathQueryTestIdsItemIdType = "test_config_id"
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_RESULT_ID    TopologyMapNetworkPathQueryTestIdsItemIdType = "test_result_id"
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_ON_DEMAND_TASK_ID TopologyMapNetworkPathQueryTestIdsItemIdType = "on_demand_task_id"
)

var allowedTopologyMapNetworkPathQueryTestIdsItemIdTypeEnumValues = []TopologyMapNetworkPathQueryTestIdsItemIdType{
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_ID,
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_CONFIG_ID,
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_TEST_RESULT_ID,
	TOPOLOGYMAPNETWORKPATHQUERYTESTIDSITEMIDTYPE_ON_DEMAND_TASK_ID,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TopologyMapNetworkPathQueryTestIdsItemIdType) GetAllowedValues() []TopologyMapNetworkPathQueryTestIdsItemIdType {
	return allowedTopologyMapNetworkPathQueryTestIdsItemIdTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TopologyMapNetworkPathQueryTestIdsItemIdType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TopologyMapNetworkPathQueryTestIdsItemIdType(value)
	return nil
}

// NewTopologyMapNetworkPathQueryTestIdsItemIdTypeFromValue returns a pointer to a valid TopologyMapNetworkPathQueryTestIdsItemIdType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTopologyMapNetworkPathQueryTestIdsItemIdTypeFromValue(v string) (*TopologyMapNetworkPathQueryTestIdsItemIdType, error) {
	ev := TopologyMapNetworkPathQueryTestIdsItemIdType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TopologyMapNetworkPathQueryTestIdsItemIdType: valid values are %v", v, allowedTopologyMapNetworkPathQueryTestIdsItemIdTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TopologyMapNetworkPathQueryTestIdsItemIdType) IsValid() bool {
	for _, existing := range allowedTopologyMapNetworkPathQueryTestIdsItemIdTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TopologyMapNetworkPathQueryTestIdsItemIdType value.
func (v TopologyMapNetworkPathQueryTestIdsItemIdType) Ptr() *TopologyMapNetworkPathQueryTestIdsItemIdType {
	return &v
}
