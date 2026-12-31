// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TableFormulaFormulaCellDisplayMode Table Formula Formula Cell Display Mode.
type TableFormulaFormulaCellDisplayMode string

// List of TableFormulaFormulaCellDisplayMode.
const (
	TABLEFORMULAFORMULACELLDISPLAYMODE_NUMBER TableFormulaFormulaCellDisplayMode = "number"
	TABLEFORMULAFORMULACELLDISPLAYMODE_BAR    TableFormulaFormulaCellDisplayMode = "bar"
)

var allowedTableFormulaFormulaCellDisplayModeEnumValues = []TableFormulaFormulaCellDisplayMode{
	TABLEFORMULAFORMULACELLDISPLAYMODE_NUMBER,
	TABLEFORMULAFORMULACELLDISPLAYMODE_BAR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TableFormulaFormulaCellDisplayMode) GetAllowedValues() []TableFormulaFormulaCellDisplayMode {
	return allowedTableFormulaFormulaCellDisplayModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TableFormulaFormulaCellDisplayMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TableFormulaFormulaCellDisplayMode(value)
	return nil
}

// NewTableFormulaFormulaCellDisplayModeFromValue returns a pointer to a valid TableFormulaFormulaCellDisplayMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTableFormulaFormulaCellDisplayModeFromValue(v string) (*TableFormulaFormulaCellDisplayMode, error) {
	ev := TableFormulaFormulaCellDisplayMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TableFormulaFormulaCellDisplayMode: valid values are %v", v, allowedTableFormulaFormulaCellDisplayModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TableFormulaFormulaCellDisplayMode) IsValid() bool {
	for _, existing := range allowedTableFormulaFormulaCellDisplayModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TableFormulaFormulaCellDisplayMode value.
func (v TableFormulaFormulaCellDisplayMode) Ptr() *TableFormulaFormulaCellDisplayMode {
	return &v
}
