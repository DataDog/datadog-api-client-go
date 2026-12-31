// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NetworkSankeyQueryMode Display or operating mode.
type NetworkSankeyQueryMode string

// List of NetworkSankeyQueryMode.
const (
	NETWORKSANKEYQUERYMODE_TARGET NetworkSankeyQueryMode = "target"
)

var allowedNetworkSankeyQueryModeEnumValues = []NetworkSankeyQueryMode{
	NETWORKSANKEYQUERYMODE_TARGET,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NetworkSankeyQueryMode) GetAllowedValues() []NetworkSankeyQueryMode {
	return allowedNetworkSankeyQueryModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NetworkSankeyQueryMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NetworkSankeyQueryMode(value)
	return nil
}

// NewNetworkSankeyQueryModeFromValue returns a pointer to a valid NetworkSankeyQueryMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNetworkSankeyQueryModeFromValue(v string) (*NetworkSankeyQueryMode, error) {
	ev := NetworkSankeyQueryMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NetworkSankeyQueryMode: valid values are %v", v, allowedNetworkSankeyQueryModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NetworkSankeyQueryMode) IsValid() bool {
	for _, existing := range allowedNetworkSankeyQueryModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NetworkSankeyQueryMode value.
func (v NetworkSankeyQueryMode) Ptr() *NetworkSankeyQueryMode {
	return &v
}
