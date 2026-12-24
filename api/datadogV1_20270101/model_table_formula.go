// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TableFormula - Table Formula.
type TableFormula struct {
	TableFormulaFormula_20270101  *TableFormulaFormula
	TableFormulaVariant2_20270101 *TableFormulaVariant2

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TableFormulaFormula_20270101AsTableFormula is a convenience function that returns TableFormulaFormula wrapped in TableFormula.
func TableFormulaFormula_20270101AsTableFormula(v *TableFormulaFormula) TableFormula {
	return TableFormula{TableFormulaFormula_20270101: v}
}

// TableFormulaVariant2_20270101AsTableFormula is a convenience function that returns TableFormulaVariant2 wrapped in TableFormula.
func TableFormulaVariant2_20270101AsTableFormula(v *TableFormulaVariant2) TableFormula {
	return TableFormula{TableFormulaVariant2_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TableFormula) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TableFormulaFormula_20270101
	err = datadog.Unmarshal(data, &obj.TableFormulaFormula_20270101)
	if err == nil {
		if obj.TableFormulaFormula_20270101 != nil && obj.TableFormulaFormula_20270101.UnparsedObject == nil {
			jsonTableFormulaFormula_20270101, _ := datadog.Marshal(obj.TableFormulaFormula_20270101)
			if string(jsonTableFormulaFormula_20270101) == "{}" { // empty struct
				obj.TableFormulaFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TableFormulaFormula_20270101 = nil
		}
	} else {
		obj.TableFormulaFormula_20270101 = nil
	}

	// try to unmarshal data into TableFormulaVariant2_20270101
	err = datadog.Unmarshal(data, &obj.TableFormulaVariant2_20270101)
	if err == nil {
		if obj.TableFormulaVariant2_20270101 != nil && obj.TableFormulaVariant2_20270101.UnparsedObject == nil {
			jsonTableFormulaVariant2_20270101, _ := datadog.Marshal(obj.TableFormulaVariant2_20270101)
			if string(jsonTableFormulaVariant2_20270101) == "{}" { // empty struct
				obj.TableFormulaVariant2_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TableFormulaVariant2_20270101 = nil
		}
	} else {
		obj.TableFormulaVariant2_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TableFormulaFormula_20270101 = nil
		obj.TableFormulaVariant2_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TableFormula) MarshalJSON() ([]byte, error) {
	if obj.TableFormulaFormula_20270101 != nil {
		return datadog.Marshal(&obj.TableFormulaFormula_20270101)
	}

	if obj.TableFormulaVariant2_20270101 != nil {
		return datadog.Marshal(&obj.TableFormulaVariant2_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TableFormula) GetActualInstance() interface{} {
	if obj.TableFormulaFormula_20270101 != nil {
		return obj.TableFormulaFormula_20270101
	}

	if obj.TableFormulaVariant2_20270101 != nil {
		return obj.TableFormulaVariant2_20270101
	}

	// all schemas are nil
	return nil
}
