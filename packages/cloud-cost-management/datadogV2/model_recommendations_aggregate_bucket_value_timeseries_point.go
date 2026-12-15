// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateBucketValueTimeseriesPoint One point of a `timeseries` compute.
type RecommendationsAggregateBucketValueTimeseriesPoint struct {
	// Start of the point's interval. Intervals start at 00:00 UTC, so with `interval: 1d` each point
	// is the UTC day of one generation.
	Time time.Time `json:"time"`
	// The value for this point.
	Value float64 `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateBucketValueTimeseriesPoint instantiates a new RecommendationsAggregateBucketValueTimeseriesPoint object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateBucketValueTimeseriesPoint(time time.Time, value float64) *RecommendationsAggregateBucketValueTimeseriesPoint {
	this := RecommendationsAggregateBucketValueTimeseriesPoint{}
	this.Time = time
	this.Value = value
	return &this
}

// NewRecommendationsAggregateBucketValueTimeseriesPointWithDefaults instantiates a new RecommendationsAggregateBucketValueTimeseriesPoint object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateBucketValueTimeseriesPointWithDefaults() *RecommendationsAggregateBucketValueTimeseriesPoint {
	this := RecommendationsAggregateBucketValueTimeseriesPoint{}
	return &this
}

// GetTime returns the Time field value.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) GetTime() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.Time
}

// GetTimeOk returns a tuple with the Time field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) GetTimeOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Time, true
}

// SetTime sets field value.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) SetTime(v time.Time) {
	o.Time = v
}

// GetValue returns the Value field value.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) GetValue() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) GetValueOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) SetValue(v float64) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateBucketValueTimeseriesPoint) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Time.Nanosecond() == 0 {
		toSerialize["time"] = o.Time.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["time"] = o.Time.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateBucketValueTimeseriesPoint) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Time  *time.Time `json:"time"`
		Value *float64   `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Time == nil {
		return fmt.Errorf("required field time missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"time", "value"})
	} else {
		return err
	}
	o.Time = *all.Time
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
