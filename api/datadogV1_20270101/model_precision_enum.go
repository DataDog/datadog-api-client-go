// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// PrecisionEnum Precision Enum.
type PrecisionEnum string

// List of PrecisionEnum.
const (
	PRECISIONENUM_ALL     PrecisionEnum = "*"
	PRECISIONENUM_INTEGER PrecisionEnum = "integer"
)

var allowedPrecisionEnumEnumValues = []PrecisionEnum{
	PRECISIONENUM_ALL,
	PRECISIONENUM_INTEGER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *PrecisionEnum) GetAllowedValues() []PrecisionEnum {
	return allowedPrecisionEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *PrecisionEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = PrecisionEnum(value)
	return nil
}

// NewPrecisionEnumFromValue returns a pointer to a valid PrecisionEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewPrecisionEnumFromValue(v string) (*PrecisionEnum, error) {
	ev := PrecisionEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for PrecisionEnum: valid values are %v", v, allowedPrecisionEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v PrecisionEnum) IsValid() bool {
	for _, existing := range allowedPrecisionEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to PrecisionEnum value.
func (v PrecisionEnum) Ptr() *PrecisionEnum {
	return &v
}
