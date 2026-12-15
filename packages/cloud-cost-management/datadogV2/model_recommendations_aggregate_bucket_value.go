// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateBucketValue - The value of a compute in a bucket, a number for a `total` compute or a list of points for a
// `timeseries` compute.
type RecommendationsAggregateBucketValue struct {
	RecommendationsAggregateBucketValueSingleNumber *float64
	RecommendationsAggregateBucketValueTimeseries   *RecommendationsAggregateBucketValueTimeseries

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// RecommendationsAggregateBucketValueSingleNumberAsRecommendationsAggregateBucketValue is a convenience function that returns float64 wrapped in RecommendationsAggregateBucketValue.
func RecommendationsAggregateBucketValueSingleNumberAsRecommendationsAggregateBucketValue(v *float64) RecommendationsAggregateBucketValue {
	return RecommendationsAggregateBucketValue{RecommendationsAggregateBucketValueSingleNumber: v}
}

// RecommendationsAggregateBucketValueTimeseriesAsRecommendationsAggregateBucketValue is a convenience function that returns RecommendationsAggregateBucketValueTimeseries wrapped in RecommendationsAggregateBucketValue.
func RecommendationsAggregateBucketValueTimeseriesAsRecommendationsAggregateBucketValue(v *RecommendationsAggregateBucketValueTimeseries) RecommendationsAggregateBucketValue {
	return RecommendationsAggregateBucketValue{RecommendationsAggregateBucketValueTimeseries: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *RecommendationsAggregateBucketValue) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into RecommendationsAggregateBucketValueSingleNumber
	err = datadog.Unmarshal(data, &obj.RecommendationsAggregateBucketValueSingleNumber)
	if err == nil {
		if obj.RecommendationsAggregateBucketValueSingleNumber != nil {
			jsonRecommendationsAggregateBucketValueSingleNumber, _ := datadog.Marshal(obj.RecommendationsAggregateBucketValueSingleNumber)
			if string(jsonRecommendationsAggregateBucketValueSingleNumber) == "{}" { // empty struct
				obj.RecommendationsAggregateBucketValueSingleNumber = nil
			} else {
				match++
			}
		} else {
			obj.RecommendationsAggregateBucketValueSingleNumber = nil
		}
	} else {
		obj.RecommendationsAggregateBucketValueSingleNumber = nil
	}

	// try to unmarshal data into RecommendationsAggregateBucketValueTimeseries
	err = datadog.Unmarshal(data, &obj.RecommendationsAggregateBucketValueTimeseries)
	if err == nil {
		if obj.RecommendationsAggregateBucketValueTimeseries != nil {
			jsonRecommendationsAggregateBucketValueTimeseries, _ := datadog.Marshal(obj.RecommendationsAggregateBucketValueTimeseries)
			if string(jsonRecommendationsAggregateBucketValueTimeseries) == "{}" && string(data) != "{}" { // empty struct
				obj.RecommendationsAggregateBucketValueTimeseries = nil
			} else {
				match++
			}
		} else {
			obj.RecommendationsAggregateBucketValueTimeseries = nil
		}
	} else {
		obj.RecommendationsAggregateBucketValueTimeseries = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.RecommendationsAggregateBucketValueSingleNumber = nil
		obj.RecommendationsAggregateBucketValueTimeseries = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj RecommendationsAggregateBucketValue) MarshalJSON() ([]byte, error) {
	if obj.RecommendationsAggregateBucketValueSingleNumber != nil {
		return datadog.Marshal(&obj.RecommendationsAggregateBucketValueSingleNumber)
	}

	if obj.RecommendationsAggregateBucketValueTimeseries != nil {
		return datadog.Marshal(&obj.RecommendationsAggregateBucketValueTimeseries)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *RecommendationsAggregateBucketValue) GetActualInstance() interface{} {
	if obj.RecommendationsAggregateBucketValueSingleNumber != nil {
		return obj.RecommendationsAggregateBucketValueSingleNumber
	}

	if obj.RecommendationsAggregateBucketValueTimeseries != nil {
		return obj.RecommendationsAggregateBucketValueTimeseries
	}

	// all schemas are nil
	return nil
}
