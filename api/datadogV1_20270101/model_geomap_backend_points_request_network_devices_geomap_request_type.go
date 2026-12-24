// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendPointsRequestNetworkDevicesGeomapRequestType Request type discriminator.
type GeomapBackendPointsRequestNetworkDevicesGeomapRequestType string

// List of GeomapBackendPointsRequestNetworkDevicesGeomapRequestType.
const (
	GEOMAPBACKENDPOINTSREQUESTNETWORKDEVICESGEOMAPREQUESTTYPE_NETWORK_DEVICES_GEOMAP GeomapBackendPointsRequestNetworkDevicesGeomapRequestType = "network_devices_geomap"
)

var allowedGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeEnumValues = []GeomapBackendPointsRequestNetworkDevicesGeomapRequestType{
	GEOMAPBACKENDPOINTSREQUESTNETWORKDEVICESGEOMAPREQUESTTYPE_NETWORK_DEVICES_GEOMAP,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GeomapBackendPointsRequestNetworkDevicesGeomapRequestType) GetAllowedValues() []GeomapBackendPointsRequestNetworkDevicesGeomapRequestType {
	return allowedGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GeomapBackendPointsRequestNetworkDevicesGeomapRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GeomapBackendPointsRequestNetworkDevicesGeomapRequestType(value)
	return nil
}

// NewGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeFromValue returns a pointer to a valid GeomapBackendPointsRequestNetworkDevicesGeomapRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeFromValue(v string) (*GeomapBackendPointsRequestNetworkDevicesGeomapRequestType, error) {
	ev := GeomapBackendPointsRequestNetworkDevicesGeomapRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GeomapBackendPointsRequestNetworkDevicesGeomapRequestType: valid values are %v", v, allowedGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GeomapBackendPointsRequestNetworkDevicesGeomapRequestType) IsValid() bool {
	for _, existing := range allowedGeomapBackendPointsRequestNetworkDevicesGeomapRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GeomapBackendPointsRequestNetworkDevicesGeomapRequestType value.
func (v GeomapBackendPointsRequestNetworkDevicesGeomapRequestType) Ptr() *GeomapBackendPointsRequestNetworkDevicesGeomapRequestType {
	return &v
}
