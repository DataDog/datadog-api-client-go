// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TableFormulaVariant2CellDisplayMode Table Formula Variant2 Cell Display Mode.
type TableFormulaVariant2CellDisplayMode string

// List of TableFormulaVariant2CellDisplayMode.
const (
	TABLEFORMULAVARIANT2CELLDISPLAYMODE_TREND TableFormulaVariant2CellDisplayMode = "trend"
)

var allowedTableFormulaVariant2CellDisplayModeEnumValues = []TableFormulaVariant2CellDisplayMode{
	TABLEFORMULAVARIANT2CELLDISPLAYMODE_TREND,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TableFormulaVariant2CellDisplayMode) GetAllowedValues() []TableFormulaVariant2CellDisplayMode {
	return allowedTableFormulaVariant2CellDisplayModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TableFormulaVariant2CellDisplayMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TableFormulaVariant2CellDisplayMode(value)
	return nil
}

// NewTableFormulaVariant2CellDisplayModeFromValue returns a pointer to a valid TableFormulaVariant2CellDisplayMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTableFormulaVariant2CellDisplayModeFromValue(v string) (*TableFormulaVariant2CellDisplayMode, error) {
	ev := TableFormulaVariant2CellDisplayMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TableFormulaVariant2CellDisplayMode: valid values are %v", v, allowedTableFormulaVariant2CellDisplayModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TableFormulaVariant2CellDisplayMode) IsValid() bool {
	for _, existing := range allowedTableFormulaVariant2CellDisplayModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TableFormulaVariant2CellDisplayMode value.
func (v TableFormulaVariant2CellDisplayMode) Ptr() *TableFormulaVariant2CellDisplayMode {
	return &v
}
