// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2ResourceType The type of the configuration policy resource.
type FleetConfigPolicyV2ResourceType string

// List of FleetConfigPolicyV2ResourceType.
const (
	FLEETCONFIGPOLICYV2RESOURCETYPE_CONFIG_POLICY FleetConfigPolicyV2ResourceType = "config_policy"
)

var allowedFleetConfigPolicyV2ResourceTypeEnumValues = []FleetConfigPolicyV2ResourceType{
	FLEETCONFIGPOLICYV2RESOURCETYPE_CONFIG_POLICY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FleetConfigPolicyV2ResourceType) GetAllowedValues() []FleetConfigPolicyV2ResourceType {
	return allowedFleetConfigPolicyV2ResourceTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FleetConfigPolicyV2ResourceType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FleetConfigPolicyV2ResourceType(value)
	return nil
}

// NewFleetConfigPolicyV2ResourceTypeFromValue returns a pointer to a valid FleetConfigPolicyV2ResourceType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFleetConfigPolicyV2ResourceTypeFromValue(v string) (*FleetConfigPolicyV2ResourceType, error) {
	ev := FleetConfigPolicyV2ResourceType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FleetConfigPolicyV2ResourceType: valid values are %v", v, allowedFleetConfigPolicyV2ResourceTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FleetConfigPolicyV2ResourceType) IsValid() bool {
	for _, existing := range allowedFleetConfigPolicyV2ResourceTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FleetConfigPolicyV2ResourceType value.
func (v FleetConfigPolicyV2ResourceType) Ptr() *FleetConfigPolicyV2ResourceType {
	return &v
}
