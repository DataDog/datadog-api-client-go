// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateBucketValueTimeseries The points of a `timeseries` compute, ordered by time.
type RecommendationsAggregateBucketValueTimeseries struct {
	Items []RecommendationsAggregateBucketValueTimeseriesPoint

	// UnparsedObject contains the raw value of the array if there was an error when deserializing into the struct
	UnparsedObject []interface{} `json:"-"`
}

// NewRecommendationsAggregateBucketValueTimeseries instantiates a new RecommendationsAggregateBucketValueTimeseries object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateBucketValueTimeseries() *RecommendationsAggregateBucketValueTimeseries {
	this := RecommendationsAggregateBucketValueTimeseries{}
	return &this
}

// NewRecommendationsAggregateBucketValueTimeseriesWithDefaults instantiates a new RecommendationsAggregateBucketValueTimeseries object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateBucketValueTimeseriesWithDefaults() *RecommendationsAggregateBucketValueTimeseries {
	this := RecommendationsAggregateBucketValueTimeseries{}
	return &this
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateBucketValueTimeseries) MarshalJSON() ([]byte, error) {
	toSerialize := make([]interface{}, len(o.Items))
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	for i, item := range o.Items {
		toSerialize[i] = item
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateBucketValueTimeseries) UnmarshalJSON(bytes []byte) (err error) {
	if err = datadog.Unmarshal(bytes, &o.Items); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	if o.Items != nil && len(o.Items) > 0 {
		for _, v := range o.Items {
			if v.UnparsedObject != nil {
				return datadog.Unmarshal(bytes, &o.UnparsedObject)
			}
		}
	}

	return nil
}
