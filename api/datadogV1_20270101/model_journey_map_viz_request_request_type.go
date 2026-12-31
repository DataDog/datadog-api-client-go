// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// JourneyMapVizRequestRequestType Request type discriminator.
type JourneyMapVizRequestRequestType string

// List of JourneyMapVizRequestRequestType.
const (
	JOURNEYMAPVIZREQUESTREQUESTTYPE_JOURNEY_MAP JourneyMapVizRequestRequestType = "journey_map"
)

var allowedJourneyMapVizRequestRequestTypeEnumValues = []JourneyMapVizRequestRequestType{
	JOURNEYMAPVIZREQUESTREQUESTTYPE_JOURNEY_MAP,
}

// GetAllowedValues reeturns the list of possible values.
func (v *JourneyMapVizRequestRequestType) GetAllowedValues() []JourneyMapVizRequestRequestType {
	return allowedJourneyMapVizRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *JourneyMapVizRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = JourneyMapVizRequestRequestType(value)
	return nil
}

// NewJourneyMapVizRequestRequestTypeFromValue returns a pointer to a valid JourneyMapVizRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewJourneyMapVizRequestRequestTypeFromValue(v string) (*JourneyMapVizRequestRequestType, error) {
	ev := JourneyMapVizRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for JourneyMapVizRequestRequestType: valid values are %v", v, allowedJourneyMapVizRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v JourneyMapVizRequestRequestType) IsValid() bool {
	for _, existing := range allowedJourneyMapVizRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to JourneyMapVizRequestRequestType value.
func (v JourneyMapVizRequestRequestType) Ptr() *JourneyMapVizRequestRequestType {
	return &v
}
