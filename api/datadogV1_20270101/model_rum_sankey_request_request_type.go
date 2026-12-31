// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RumSankeyRequestRequestType Request type discriminator.
type RumSankeyRequestRequestType string

// List of RumSankeyRequestRequestType.
const (
	RUMSANKEYREQUESTREQUESTTYPE_SANKEY RumSankeyRequestRequestType = "sankey"
)

var allowedRumSankeyRequestRequestTypeEnumValues = []RumSankeyRequestRequestType{
	RUMSANKEYREQUESTREQUESTTYPE_SANKEY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *RumSankeyRequestRequestType) GetAllowedValues() []RumSankeyRequestRequestType {
	return allowedRumSankeyRequestRequestTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *RumSankeyRequestRequestType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = RumSankeyRequestRequestType(value)
	return nil
}

// NewRumSankeyRequestRequestTypeFromValue returns a pointer to a valid RumSankeyRequestRequestType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewRumSankeyRequestRequestTypeFromValue(v string) (*RumSankeyRequestRequestType, error) {
	ev := RumSankeyRequestRequestType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for RumSankeyRequestRequestType: valid values are %v", v, allowedRumSankeyRequestRequestTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v RumSankeyRequestRequestType) IsValid() bool {
	for _, existing := range allowedRumSankeyRequestRequestTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to RumSankeyRequestRequestType value.
func (v RumSankeyRequestRequestType) Ptr() *RumSankeyRequestRequestType {
	return &v
}
