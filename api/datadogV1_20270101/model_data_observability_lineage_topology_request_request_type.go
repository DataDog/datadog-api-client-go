// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DataObservabilityLineageTopologyRequestRequestType Request type discriminator.
type DataObservabilityLineageTopologyRequestRequestType string

// List of DataObservabilityLineageTopologyRequestRequestType.
const (
	DATAOBSERVABILITYLINEAGETOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY DataObservabilityLineageTopologyRequestRequestType = "topology"
)

var allowedDataObservabilityLineageTopologyRequestRequestTypeEnumValues = []DataObservabilityLineageTopologyRequestRequestType{
	DATAOBSERVABILITYLINEAGETOPOLOGYREQUESTREQUESTTYPE_TOPOLOGY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DataObservabilityLineageTopologyRequestRequestType) GetAllowedValues() []DataObservabilityLineageTopologyRequestRequestType {
	return allowedDataObservabilityLineageTopologyRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DataObservabilityLineageTopologyRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DataObservabilityLineageTopologyRequestRequestType(value)
	return nil
}

// NewDataObservabilityLineageTopologyRequestRequestTypeFromValue returns a pointer to a valid DataObservabilityLineageTopologyRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDataObservabilityLineageTopologyRequestRequestTypeFromValue(v string) (*DataObservabilityLineageTopologyRequestRequestType, error) {
	ev := DataObservabilityLineageTopologyRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DataObservabilityLineageTopologyRequestRequestType: valid values are %v", v, allowedDataObservabilityLineageTopologyRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DataObservabilityLineageTopologyRequestRequestType) IsValid() bool {
	for _, existing := range allowedDataObservabilityLineageTopologyRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DataObservabilityLineageTopologyRequestRequestType value.
func (v DataObservabilityLineageTopologyRequestRequestType) Ptr() *DataObservabilityLineageTopologyRequestRequestType {
	return &v
}
