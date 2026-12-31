// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UserJourneyFunnelQueryCompute Aggregation computation configuration.
type UserJourneyFunnelQueryCompute struct {
	// User Journey Funnel Query Compute Aggregation.
	Aggregation UserJourneyFunnelQueryComputeAggregation `json:"aggregation"`
	// User Journey Funnel Query Compute Metric.
	Metric UserJourneyFunnelQueryComputeMetric `json:"metric"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewUserJourneyFunnelQueryCompute instantiates a new UserJourneyFunnelQueryCompute object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUserJourneyFunnelQueryCompute(aggregation UserJourneyFunnelQueryComputeAggregation, metric UserJourneyFunnelQueryComputeMetric) *UserJourneyFunnelQueryCompute {
	this := UserJourneyFunnelQueryCompute{}
	this.Aggregation = aggregation
	this.Metric = metric
	return &this
}

// NewUserJourneyFunnelQueryComputeWithDefaults instantiates a new UserJourneyFunnelQueryCompute object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUserJourneyFunnelQueryComputeWithDefaults() *UserJourneyFunnelQueryCompute {
	this := UserJourneyFunnelQueryCompute{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *UserJourneyFunnelQueryCompute) GetAggregation() UserJourneyFunnelQueryComputeAggregation {
	if o == nil {
		var ret UserJourneyFunnelQueryComputeAggregation
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQueryCompute) GetAggregationOk() (*UserJourneyFunnelQueryComputeAggregation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *UserJourneyFunnelQueryCompute) SetAggregation(v UserJourneyFunnelQueryComputeAggregation) {
	o.Aggregation = v
}

// GetMetric returns the Metric field value.
func (o *UserJourneyFunnelQueryCompute) GetMetric() UserJourneyFunnelQueryComputeMetric {
	if o == nil {
		var ret UserJourneyFunnelQueryComputeMetric
		return ret
	}
	return o.Metric
}

// GetMetricOk returns a tuple with the Metric field value
// and a boolean to check if the value has been set.
func (o *UserJourneyFunnelQueryCompute) GetMetricOk() (*UserJourneyFunnelQueryComputeMetric, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Metric, true
}

// SetMetric sets field value.
func (o *UserJourneyFunnelQueryCompute) SetMetric(v UserJourneyFunnelQueryComputeMetric) {
	o.Metric = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UserJourneyFunnelQueryCompute) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	toSerialize["metric"] = o.Metric
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UserJourneyFunnelQueryCompute) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *UserJourneyFunnelQueryComputeAggregation `json:"aggregation"`
		Metric      *UserJourneyFunnelQueryComputeMetric      `json:"metric"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregation == nil {
		return fmt.Errorf("required field aggregation missing")
	}
	if all.Metric == nil {
		return fmt.Errorf("required field metric missing")
	}

	hasInvalidField := false
	if !all.Aggregation.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregation = *all.Aggregation
	}
	if !all.Metric.IsValid() {
		hasInvalidField = true
	} else {
		o.Metric = *all.Metric
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
