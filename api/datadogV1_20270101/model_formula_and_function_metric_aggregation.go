// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FormulaAndFunctionMetricAggregation Formula And Function Metric Aggregation.
type FormulaAndFunctionMetricAggregation string

// List of FormulaAndFunctionMetricAggregation.
const (
	FORMULAANDFUNCTIONMETRICAGGREGATION_MIN          FormulaAndFunctionMetricAggregation = "min"
	FORMULAANDFUNCTIONMETRICAGGREGATION_AVG          FormulaAndFunctionMetricAggregation = "avg"
	FORMULAANDFUNCTIONMETRICAGGREGATION_SUM          FormulaAndFunctionMetricAggregation = "sum"
	FORMULAANDFUNCTIONMETRICAGGREGATION_MAX          FormulaAndFunctionMetricAggregation = "max"
	FORMULAANDFUNCTIONMETRICAGGREGATION_LAST         FormulaAndFunctionMetricAggregation = "last"
	FORMULAANDFUNCTIONMETRICAGGREGATION_AREA         FormulaAndFunctionMetricAggregation = "area"
	FORMULAANDFUNCTIONMETRICAGGREGATION_L2NORM       FormulaAndFunctionMetricAggregation = "l2norm"
	FORMULAANDFUNCTIONMETRICAGGREGATION_PERCENTILE   FormulaAndFunctionMetricAggregation = "percentile"
	FORMULAANDFUNCTIONMETRICAGGREGATION_STDDEV       FormulaAndFunctionMetricAggregation = "stddev"
	FORMULAANDFUNCTIONMETRICAGGREGATION_COUNT_UNIQUE FormulaAndFunctionMetricAggregation = "count_unique"
)

var allowedFormulaAndFunctionMetricAggregationEnumValues = []FormulaAndFunctionMetricAggregation{
	FORMULAANDFUNCTIONMETRICAGGREGATION_MIN,
	FORMULAANDFUNCTIONMETRICAGGREGATION_AVG,
	FORMULAANDFUNCTIONMETRICAGGREGATION_SUM,
	FORMULAANDFUNCTIONMETRICAGGREGATION_MAX,
	FORMULAANDFUNCTIONMETRICAGGREGATION_LAST,
	FORMULAANDFUNCTIONMETRICAGGREGATION_AREA,
	FORMULAANDFUNCTIONMETRICAGGREGATION_L2NORM,
	FORMULAANDFUNCTIONMETRICAGGREGATION_PERCENTILE,
	FORMULAANDFUNCTIONMETRICAGGREGATION_STDDEV,
	FORMULAANDFUNCTIONMETRICAGGREGATION_COUNT_UNIQUE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FormulaAndFunctionMetricAggregation) GetAllowedValues() []FormulaAndFunctionMetricAggregation {
	return allowedFormulaAndFunctionMetricAggregationEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FormulaAndFunctionMetricAggregation) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FormulaAndFunctionMetricAggregation(value)
	return nil
}

// NewFormulaAndFunctionMetricAggregationFromValue returns a pointer to a valid FormulaAndFunctionMetricAggregation
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFormulaAndFunctionMetricAggregationFromValue(v string) (*FormulaAndFunctionMetricAggregation, error) {
	ev := FormulaAndFunctionMetricAggregation(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FormulaAndFunctionMetricAggregation: valid values are %v", v, allowedFormulaAndFunctionMetricAggregationEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FormulaAndFunctionMetricAggregation) IsValid() bool {
	for _, existing := range allowedFormulaAndFunctionMetricAggregationEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FormulaAndFunctionMetricAggregation value.
func (v FormulaAndFunctionMetricAggregation) Ptr() *FormulaAndFunctionMetricAggregation {
	return &v
}
