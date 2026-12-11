// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateCompute A value to compute for each bucket.
type RecommendationsAggregateCompute struct {
	// Aggregation to compute. `cardinality` counts distinct values; `pc75` to `pc99` are percentiles.
	Aggregation RecommendationsAggregateFunction `json:"aggregation"`
	// Field to aggregate, for example `@potential_daily_savings`. Required for every aggregation except
	// `count`, where it can be omitted or set to `*` to count recommendations. Use `cardinality` of `@id`
	// to count distinct recommendations across generations.
	Expression *string `json:"expression,omitempty"`
	// Width of each timeseries point, a whole number of days from `1d` to `3650d`, such as `1d` or `7d`.
	// Defaults to `1d`, where each point is one generation. A longer interval aggregates every generation
	// it covers. A timeseries can have at most 100 points, and all timeseries computes in a request must
	// use the same interval.
	Interval *string `json:"interval,omitempty"`
	// Name of the compute in each bucket's `computes`. Defaults to `c` followed by the index of the
	// compute (`c0`, `c1`). Names must be unique.
	Output *string `json:"output,omitempty"`
	// `total` returns one value per bucket. `timeseries` returns one point per `interval`. Defaults to
	// `timeseries` when the time range holds more than one generation or `interval` is set, and to
	// `total` otherwise.
	Type *RecommendationsAggregateComputeType `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateCompute instantiates a new RecommendationsAggregateCompute object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateCompute(aggregation RecommendationsAggregateFunction) *RecommendationsAggregateCompute {
	this := RecommendationsAggregateCompute{}
	this.Aggregation = aggregation
	return &this
}

// NewRecommendationsAggregateComputeWithDefaults instantiates a new RecommendationsAggregateCompute object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateComputeWithDefaults() *RecommendationsAggregateCompute {
	this := RecommendationsAggregateCompute{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *RecommendationsAggregateCompute) GetAggregation() RecommendationsAggregateFunction {
	if o == nil {
		var ret RecommendationsAggregateFunction
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateCompute) GetAggregationOk() (*RecommendationsAggregateFunction, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *RecommendationsAggregateCompute) SetAggregation(v RecommendationsAggregateFunction) {
	o.Aggregation = v
}

// GetExpression returns the Expression field value if set, zero value otherwise.
func (o *RecommendationsAggregateCompute) GetExpression() string {
	if o == nil || o.Expression == nil {
		var ret string
		return ret
	}
	return *o.Expression
}

// GetExpressionOk returns a tuple with the Expression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateCompute) GetExpressionOk() (*string, bool) {
	if o == nil || o.Expression == nil {
		return nil, false
	}
	return o.Expression, true
}

// HasExpression returns a boolean if a field has been set.
func (o *RecommendationsAggregateCompute) HasExpression() bool {
	return o != nil && o.Expression != nil
}

// SetExpression gets a reference to the given string and assigns it to the Expression field.
func (o *RecommendationsAggregateCompute) SetExpression(v string) {
	o.Expression = &v
}

// GetInterval returns the Interval field value if set, zero value otherwise.
func (o *RecommendationsAggregateCompute) GetInterval() string {
	if o == nil || o.Interval == nil {
		var ret string
		return ret
	}
	return *o.Interval
}

// GetIntervalOk returns a tuple with the Interval field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateCompute) GetIntervalOk() (*string, bool) {
	if o == nil || o.Interval == nil {
		return nil, false
	}
	return o.Interval, true
}

// HasInterval returns a boolean if a field has been set.
func (o *RecommendationsAggregateCompute) HasInterval() bool {
	return o != nil && o.Interval != nil
}

// SetInterval gets a reference to the given string and assigns it to the Interval field.
func (o *RecommendationsAggregateCompute) SetInterval(v string) {
	o.Interval = &v
}

// GetOutput returns the Output field value if set, zero value otherwise.
func (o *RecommendationsAggregateCompute) GetOutput() string {
	if o == nil || o.Output == nil {
		var ret string
		return ret
	}
	return *o.Output
}

// GetOutputOk returns a tuple with the Output field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateCompute) GetOutputOk() (*string, bool) {
	if o == nil || o.Output == nil {
		return nil, false
	}
	return o.Output, true
}

// HasOutput returns a boolean if a field has been set.
func (o *RecommendationsAggregateCompute) HasOutput() bool {
	return o != nil && o.Output != nil
}

// SetOutput gets a reference to the given string and assigns it to the Output field.
func (o *RecommendationsAggregateCompute) SetOutput(v string) {
	o.Output = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *RecommendationsAggregateCompute) GetType() RecommendationsAggregateComputeType {
	if o == nil || o.Type == nil {
		var ret RecommendationsAggregateComputeType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateCompute) GetTypeOk() (*RecommendationsAggregateComputeType, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *RecommendationsAggregateCompute) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given RecommendationsAggregateComputeType and assigns it to the Type field.
func (o *RecommendationsAggregateCompute) SetType(v RecommendationsAggregateComputeType) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateCompute) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	if o.Expression != nil {
		toSerialize["expression"] = o.Expression
	}
	if o.Interval != nil {
		toSerialize["interval"] = o.Interval
	}
	if o.Output != nil {
		toSerialize["output"] = o.Output
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateCompute) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *RecommendationsAggregateFunction    `json:"aggregation"`
		Expression  *string                              `json:"expression,omitempty"`
		Interval    *string                              `json:"interval,omitempty"`
		Output      *string                              `json:"output,omitempty"`
		Type        *RecommendationsAggregateComputeType `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregation == nil {
		return fmt.Errorf("required field aggregation missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregation", "expression", "interval", "output", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Aggregation.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregation = *all.Aggregation
	}
	o.Expression = all.Expression
	o.Interval = all.Interval
	o.Output = all.Output
	if all.Type != nil && !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
