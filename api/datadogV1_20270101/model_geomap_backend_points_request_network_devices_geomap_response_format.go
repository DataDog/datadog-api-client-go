// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat Response format for the request.
type GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat string

// List of GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat.
const (
	GEOMAPBACKENDPOINTSREQUESTNETWORKDEVICESGEOMAPRESPONSEFORMAT_TABULAR GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat = "tabular"
)

var allowedGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatEnumValues = []GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat{
	GEOMAPBACKENDPOINTSREQUESTNETWORKDEVICESGEOMAPRESPONSEFORMAT_TABULAR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) GetAllowedValues() []GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat {
	return allowedGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat(value)
	return nil
}

// NewGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatFromValue returns a pointer to a valid GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatFromValue(v string) (*GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat, error) {
	ev := GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat: valid values are %v", v, allowedGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) IsValid() bool {
	for _, existing := range allowedGeomapBackendPointsRequestNetworkDevicesGeomapResponseFormatEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat value.
func (v GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat) Ptr() *GeomapBackendPointsRequestNetworkDevicesGeomapResponseFormat {
	return &v
}
