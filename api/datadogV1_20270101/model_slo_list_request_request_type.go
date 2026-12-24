// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SloListRequestRequestType Request type discriminator.
type SloListRequestRequestType string

// List of SloListRequestRequestType.
const (
	SLOLISTREQUESTREQUESTTYPE_SLO_LIST SloListRequestRequestType = "slo_list"
)

var allowedSloListRequestRequestTypeEnumValues = []SloListRequestRequestType{
	SLOLISTREQUESTREQUESTTYPE_SLO_LIST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *SloListRequestRequestType) GetAllowedValues() []SloListRequestRequestType {
	return allowedSloListRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *SloListRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = SloListRequestRequestType(value)
	return nil
}

// NewSloListRequestRequestTypeFromValue returns a pointer to a valid SloListRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewSloListRequestRequestTypeFromValue(v string) (*SloListRequestRequestType, error) {
	ev := SloListRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for SloListRequestRequestType: valid values are %v", v, allowedSloListRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v SloListRequestRequestType) IsValid() bool {
	for _, existing := range allowedSloListRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to SloListRequestRequestType value.
func (v SloListRequestRequestType) Ptr() *SloListRequestRequestType {
	return &v
}
