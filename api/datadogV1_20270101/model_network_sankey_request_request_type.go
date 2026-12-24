// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyRequestRequestType Request type discriminator.
type NetworkSankeyRequestRequestType string

// List of NetworkSankeyRequestRequestType.
const (
	NETWORKSANKEYREQUESTREQUESTTYPE_NETFLOW_SANKEY NetworkSankeyRequestRequestType = "netflow_sankey"
)

var allowedNetworkSankeyRequestRequestTypeEnumValues = []NetworkSankeyRequestRequestType{
	NETWORKSANKEYREQUESTREQUESTTYPE_NETFLOW_SANKEY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NetworkSankeyRequestRequestType) GetAllowedValues() []NetworkSankeyRequestRequestType {
	return allowedNetworkSankeyRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NetworkSankeyRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NetworkSankeyRequestRequestType(value)
	return nil
}

// NewNetworkSankeyRequestRequestTypeFromValue returns a pointer to a valid NetworkSankeyRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNetworkSankeyRequestRequestTypeFromValue(v string) (*NetworkSankeyRequestRequestType, error) {
	ev := NetworkSankeyRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NetworkSankeyRequestRequestType: valid values are %v", v, allowedNetworkSankeyRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NetworkSankeyRequestRequestType) IsValid() bool {
	for _, existing := range allowedNetworkSankeyRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NetworkSankeyRequestRequestType value.
func (v NetworkSankeyRequestRequestType) Ptr() *NetworkSankeyRequestRequestType {
	return &v
}
