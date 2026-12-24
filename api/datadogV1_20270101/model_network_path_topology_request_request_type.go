// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkPathTopologyRequestRequestType Request type discriminator.
type NetworkPathTopologyRequestRequestType string

// List of NetworkPathTopologyRequestRequestType.
const (
	NETWORKPATHTOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY NetworkPathTopologyRequestRequestType = "topology"
)

var allowedNetworkPathTopologyRequestRequestTypeEnumValues = []NetworkPathTopologyRequestRequestType{
	NETWORKPATHTOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NetworkPathTopologyRequestRequestType) GetAllowedValues() []NetworkPathTopologyRequestRequestType {
	return allowedNetworkPathTopologyRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NetworkPathTopologyRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NetworkPathTopologyRequestRequestType(value)
	return nil
}

// NewNetworkPathTopologyRequestRequestTypeFromValue returns a pointer to a valid NetworkPathTopologyRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNetworkPathTopologyRequestRequestTypeFromValue(v string) (*NetworkPathTopologyRequestRequestType, error) {
	ev := NetworkPathTopologyRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NetworkPathTopologyRequestRequestType: valid values are %v", v, allowedNetworkPathTopologyRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NetworkPathTopologyRequestRequestType) IsValid() bool {
	for _, existing := range allowedNetworkPathTopologyRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NetworkPathTopologyRequestRequestType value.
func (v NetworkPathTopologyRequestRequestType) Ptr() *NetworkPathTopologyRequestRequestType {
	return &v
}
