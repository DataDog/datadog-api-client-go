// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyQuerySortOrder Network Sankey Query Sort Order.
type NetworkSankeyQuerySortOrder string

// List of NetworkSankeyQuerySortOrder.
const (
	NETWORKSANKEYQUERYSORTORDER_DESC NetworkSankeyQuerySortOrder = "desc"
	NETWORKSANKEYQUERYSORTORDER_ASC  NetworkSankeyQuerySortOrder = "asc"
)

var allowedNetworkSankeyQuerySortOrderEnumValues = []NetworkSankeyQuerySortOrder{
	NETWORKSANKEYQUERYSORTORDER_DESC,
	NETWORKSANKEYQUERYSORTORDER_ASC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NetworkSankeyQuerySortOrder) GetAllowedValues() []NetworkSankeyQuerySortOrder {
	return allowedNetworkSankeyQuerySortOrderEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NetworkSankeyQuerySortOrder) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NetworkSankeyQuerySortOrder(value)
	return nil
}

// NewNetworkSankeyQuerySortOrderFromValue returns a pointer to a valid NetworkSankeyQuerySortOrder
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNetworkSankeyQuerySortOrderFromValue(v string) (*NetworkSankeyQuerySortOrder, error) {
	ev := NetworkSankeyQuerySortOrder(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NetworkSankeyQuerySortOrder: valid values are %v", v, allowedNetworkSankeyQuerySortOrderEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NetworkSankeyQuerySortOrder) IsValid() bool {
	for _, existing := range allowedNetworkSankeyQuerySortOrderEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NetworkSankeyQuerySortOrder value.
func (v NetworkSankeyQuerySortOrder) Ptr() *NetworkSankeyQuerySortOrder {
	return &v
}
