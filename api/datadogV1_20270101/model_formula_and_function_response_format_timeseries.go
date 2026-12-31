// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// FormulaAndFunctionResponseFormatTimeseries Timeseries response format discriminator.
type FormulaAndFunctionResponseFormatTimeseries string

// List of FormulaAndFunctionResponseFormatTimeseries.
const (
	FORMULAANDFUNCTIONRESPONSEFORMATTIMESERIES_TIMESERIES FormulaAndFunctionResponseFormatTimeseries = "timeseries"
)

var allowedFormulaAndFunctionResponseFormatTimeseriesEnumValues = []FormulaAndFunctionResponseFormatTimeseries{
	FORMULAANDFUNCTIONRESPONSEFORMATTIMESERIES_TIMESERIES,
}

// GetAllowedValues reeturns the list of possible values.
func (v *FormulaAndFunctionResponseFormatTimeseries) GetAllowedValues() []FormulaAndFunctionResponseFormatTimeseries {
	return allowedFormulaAndFunctionResponseFormatTimeseriesEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *FormulaAndFunctionResponseFormatTimeseries) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = FormulaAndFunctionResponseFormatTimeseries(value)
	return nil
}

// NewFormulaAndFunctionResponseFormatTimeseriesFromValue returns a pointer to a valid FormulaAndFunctionResponseFormatTimeseries
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewFormulaAndFunctionResponseFormatTimeseriesFromValue(v string) (*FormulaAndFunctionResponseFormatTimeseries, error) {
	ev := FormulaAndFunctionResponseFormatTimeseries(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for FormulaAndFunctionResponseFormatTimeseries: valid values are %v", v, allowedFormulaAndFunctionResponseFormatTimeseriesEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v FormulaAndFunctionResponseFormatTimeseries) IsValid() bool {
	for _, existing := range allowedFormulaAndFunctionResponseFormatTimeseriesEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to FormulaAndFunctionResponseFormatTimeseries value.
func (v FormulaAndFunctionResponseFormatTimeseries) Ptr() *FormulaAndFunctionResponseFormatTimeseries {
	return &v
}
