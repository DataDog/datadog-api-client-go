// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FleetConfigPolicyV2Status Lifecycle status of a configuration policy.
type FleetConfigPolicyV2Status string

// List of FleetConfigPolicyV2Status.
const (
	FLEETCONFIGPOLICYV2STATUS_ACTIVE   FleetConfigPolicyV2Status = "active"
	FLEETCONFIGPOLICYV2STATUS_INACTIVE FleetConfigPolicyV2Status = "inactive"
)

var allowedFleetConfigPolicyV2StatusEnumValues = []FleetConfigPolicyV2Status{
	FLEETCONFIGPOLICYV2STATUS_ACTIVE,
	FLEETCONFIGPOLICYV2STATUS_INACTIVE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FleetConfigPolicyV2Status) GetAllowedValues() []FleetConfigPolicyV2Status {
	return allowedFleetConfigPolicyV2StatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FleetConfigPolicyV2Status) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FleetConfigPolicyV2Status(value)
	return nil
}

// NewFleetConfigPolicyV2StatusFromValue returns a pointer to a valid FleetConfigPolicyV2Status
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFleetConfigPolicyV2StatusFromValue(v string) (*FleetConfigPolicyV2Status, error) {
	ev := FleetConfigPolicyV2Status(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FleetConfigPolicyV2Status: valid values are %v", v, allowedFleetConfigPolicyV2StatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FleetConfigPolicyV2Status) IsValid() bool {
	for _, existing := range allowedFleetConfigPolicyV2StatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FleetConfigPolicyV2Status value.
func (v FleetConfigPolicyV2Status) Ptr() *FleetConfigPolicyV2Status {
	return &v
}
