// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DatasetSortAggregationEnum Dataset Sort Aggregation Enum.
type DatasetSortAggregationEnum string

// List of DatasetSortAggregationEnum.
const (
	DATASETSORTAGGREGATIONENUM_GROUP DatasetSortAggregationEnum = "group"
	DATASETSORTAGGREGATIONENUM_NONE  DatasetSortAggregationEnum = "none"
)

var allowedDatasetSortAggregationEnumEnumValues = []DatasetSortAggregationEnum{
	DATASETSORTAGGREGATIONENUM_GROUP,
	DATASETSORTAGGREGATIONENUM_NONE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *DatasetSortAggregationEnum) GetAllowedValues() []DatasetSortAggregationEnum {
	return allowedDatasetSortAggregationEnumEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *DatasetSortAggregationEnum) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = DatasetSortAggregationEnum(value)
	return nil
}

// NewDatasetSortAggregationEnumFromValue returns a pointer to a valid DatasetSortAggregationEnum
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewDatasetSortAggregationEnumFromValue(v string) (*DatasetSortAggregationEnum, error) {
	ev := DatasetSortAggregationEnum(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for DatasetSortAggregationEnum: valid values are %v", v, allowedDatasetSortAggregationEnumEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v DatasetSortAggregationEnum) IsValid() bool {
	for _, existing := range allowedDatasetSortAggregationEnumEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to DatasetSortAggregationEnum value.
func (v DatasetSortAggregationEnum) Ptr() *DatasetSortAggregationEnum {
	return &v
}
