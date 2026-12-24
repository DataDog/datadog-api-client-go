// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DataStreamsTopologyRequestRequestType Request type discriminator.
type DataStreamsTopologyRequestRequestType string

// List of DataStreamsTopologyRequestRequestType.
const (
	DATASTREAMSTOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY DataStreamsTopologyRequestRequestType = "topology"
)

var allowedDataStreamsTopologyRequestRequestTypeEnumValues = []DataStreamsTopologyRequestRequestType{
	DATASTREAMSTOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DataStreamsTopologyRequestRequestType) GetAllowedValues() []DataStreamsTopologyRequestRequestType {
	return allowedDataStreamsTopologyRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DataStreamsTopologyRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DataStreamsTopologyRequestRequestType(value)
	return nil
}

// NewDataStreamsTopologyRequestRequestTypeFromValue returns a pointer to a valid DataStreamsTopologyRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDataStreamsTopologyRequestRequestTypeFromValue(v string) (*DataStreamsTopologyRequestRequestType, error) {
	ev := DataStreamsTopologyRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DataStreamsTopologyRequestRequestType: valid values are %v", v, allowedDataStreamsTopologyRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DataStreamsTopologyRequestRequestType) IsValid() bool {
	for _, existing := range allowedDataStreamsTopologyRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DataStreamsTopologyRequestRequestType value.
func (v DataStreamsTopologyRequestRequestType) Ptr() *DataStreamsTopologyRequestRequestType {
	return &v
}
