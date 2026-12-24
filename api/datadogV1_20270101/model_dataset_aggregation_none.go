// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DatasetAggregationNone Dataset Aggregation None.
type DatasetAggregationNone string

// List of DatasetAggregationNone.
const (
	DATASETAGGREGATIONNONE_NONE DatasetAggregationNone = "none"
)

var allowedDatasetAggregationNoneEnumValues = []DatasetAggregationNone{
	DATASETAGGREGATIONNONE_NONE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DatasetAggregationNone) GetAllowedValues() []DatasetAggregationNone {
	return allowedDatasetAggregationNoneEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DatasetAggregationNone) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DatasetAggregationNone(value)
	return nil
}

// NewDatasetAggregationNoneFromValue returns a pointer to a valid DatasetAggregationNone
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDatasetAggregationNoneFromValue(v string) (*DatasetAggregationNone, error) {
	ev := DatasetAggregationNone(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DatasetAggregationNone: valid values are %v", v, allowedDatasetAggregationNoneEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DatasetAggregationNone) IsValid() bool {
	for _, existing := range allowedDatasetAggregationNoneEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DatasetAggregationNone value.
func (v DatasetAggregationNone) Ptr() *DatasetAggregationNone {
	return &v
}
