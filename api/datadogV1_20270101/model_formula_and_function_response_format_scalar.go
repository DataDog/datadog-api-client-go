// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FormulaAndFunctionResponseFormatScalar Scalar response format discriminator.
type FormulaAndFunctionResponseFormatScalar string

// List of FormulaAndFunctionResponseFormatScalar.
const (
	FORMULAANDFUNCTIONRESPONSEFORMATSCALAR_SCALAR FormulaAndFunctionResponseFormatScalar = "scalar"
)

var allowedFormulaAndFunctionResponseFormatScalarEnumValues = []FormulaAndFunctionResponseFormatScalar{
	FORMULAANDFUNCTIONRESPONSEFORMATSCALAR_SCALAR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FormulaAndFunctionResponseFormatScalar) GetAllowedValues() []FormulaAndFunctionResponseFormatScalar {
	return allowedFormulaAndFunctionResponseFormatScalarEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FormulaAndFunctionResponseFormatScalar) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FormulaAndFunctionResponseFormatScalar(value)
	return nil
}

// NewFormulaAndFunctionResponseFormatScalarFromValue returns a pointer to a valid FormulaAndFunctionResponseFormatScalar
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFormulaAndFunctionResponseFormatScalarFromValue(v string) (*FormulaAndFunctionResponseFormatScalar, error) {
	ev := FormulaAndFunctionResponseFormatScalar(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FormulaAndFunctionResponseFormatScalar: valid values are %v", v, allowedFormulaAndFunctionResponseFormatScalarEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FormulaAndFunctionResponseFormatScalar) IsValid() bool {
	for _, existing := range allowedFormulaAndFunctionResponseFormatScalarEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FormulaAndFunctionResponseFormatScalar value.
func (v FormulaAndFunctionResponseFormatScalar) Ptr() *FormulaAndFunctionResponseFormatScalar {
	return &v
}
