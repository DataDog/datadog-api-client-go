// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateGroupBy A field to group recommendations by.
type RecommendationsAggregateGroupBy struct {
	// Field to group by: `@a.b` for an attribute or a bare name for a tag (for example, `team`). Group by
	// `@cloud_provider` along with `@resource_type`, because a resource type name isn't unique across
	// cloud providers.
	Expression string `json:"expression"`
	// Maximum number of buckets of this field within each bucket of the fields before it. The product
	// of the limits of all fields can't exceed 10,000. With a monetary compute, the buckets are also
	// grouped by currency with a limit of 5 (6 when a field has `total`), so the product of the other
	// limits can't exceed 2,000 (1,666).
	Limit *int64 `json:"limit,omitempty"`
	// The value to group recommendations under when they don't have the field. Can't be `__TOTAL__`,
	// which labels total buckets.
	Missing *string `json:"missing,omitempty"`
	// Order of the buckets of one `group_by` field. Without a sort, buckets are ordered alphabetically, in
	// ascending order. A sort without `order` is descending.
	Sort *RecommendationsAggregateSort `json:"sort,omitempty"`
	// If true, adds buckets with the value `__TOTAL__` for this field, holding the computes over all of
	// its values. With a timeseries compute, only the first `group_by` field can have `total`.
	Total *bool `json:"total,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateGroupBy instantiates a new RecommendationsAggregateGroupBy object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateGroupBy(expression string) *RecommendationsAggregateGroupBy {
	this := RecommendationsAggregateGroupBy{}
	this.Expression = expression
	var limit int64 = 10
	this.Limit = &limit
	var total bool = false
	this.Total = &total
	return &this
}

// NewRecommendationsAggregateGroupByWithDefaults instantiates a new RecommendationsAggregateGroupBy object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateGroupByWithDefaults() *RecommendationsAggregateGroupBy {
	this := RecommendationsAggregateGroupBy{}
	var limit int64 = 10
	this.Limit = &limit
	var total bool = false
	this.Total = &total
	return &this
}

// GetExpression returns the Expression field value.
func (o *RecommendationsAggregateGroupBy) GetExpression() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Expression
}

// GetExpressionOk returns a tuple with the Expression field value
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateGroupBy) GetExpressionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Expression, true
}

// SetExpression sets field value.
func (o *RecommendationsAggregateGroupBy) SetExpression(v string) {
	o.Expression = v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *RecommendationsAggregateGroupBy) GetLimit() int64 {
	if o == nil || o.Limit == nil {
		var ret int64
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateGroupBy) GetLimitOk() (*int64, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *RecommendationsAggregateGroupBy) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given int64 and assigns it to the Limit field.
func (o *RecommendationsAggregateGroupBy) SetLimit(v int64) {
	o.Limit = &v
}

// GetMissing returns the Missing field value if set, zero value otherwise.
func (o *RecommendationsAggregateGroupBy) GetMissing() string {
	if o == nil || o.Missing == nil {
		var ret string
		return ret
	}
	return *o.Missing
}

// GetMissingOk returns a tuple with the Missing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateGroupBy) GetMissingOk() (*string, bool) {
	if o == nil || o.Missing == nil {
		return nil, false
	}
	return o.Missing, true
}

// HasMissing returns a boolean if a field has been set.
func (o *RecommendationsAggregateGroupBy) HasMissing() bool {
	return o != nil && o.Missing != nil
}

// SetMissing gets a reference to the given string and assigns it to the Missing field.
func (o *RecommendationsAggregateGroupBy) SetMissing(v string) {
	o.Missing = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *RecommendationsAggregateGroupBy) GetSort() RecommendationsAggregateSort {
	if o == nil || o.Sort == nil {
		var ret RecommendationsAggregateSort
		return ret
	}
	return *o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateGroupBy) GetSortOk() (*RecommendationsAggregateSort, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *RecommendationsAggregateGroupBy) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given RecommendationsAggregateSort and assigns it to the Sort field.
func (o *RecommendationsAggregateGroupBy) SetSort(v RecommendationsAggregateSort) {
	o.Sort = &v
}

// GetTotal returns the Total field value if set, zero value otherwise.
func (o *RecommendationsAggregateGroupBy) GetTotal() bool {
	if o == nil || o.Total == nil {
		var ret bool
		return ret
	}
	return *o.Total
}

// GetTotalOk returns a tuple with the Total field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateGroupBy) GetTotalOk() (*bool, bool) {
	if o == nil || o.Total == nil {
		return nil, false
	}
	return o.Total, true
}

// HasTotal returns a boolean if a field has been set.
func (o *RecommendationsAggregateGroupBy) HasTotal() bool {
	return o != nil && o.Total != nil
}

// SetTotal gets a reference to the given bool and assigns it to the Total field.
func (o *RecommendationsAggregateGroupBy) SetTotal(v bool) {
	o.Total = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateGroupBy) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["expression"] = o.Expression
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	if o.Missing != nil {
		toSerialize["missing"] = o.Missing
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	if o.Total != nil {
		toSerialize["total"] = o.Total
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RecommendationsAggregateGroupBy) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Expression *string                       `json:"expression"`
		Limit      *int64                        `json:"limit,omitempty"`
		Missing    *string                       `json:"missing,omitempty"`
		Sort       *RecommendationsAggregateSort `json:"sort,omitempty"`
		Total      *bool                         `json:"total,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Expression == nil {
		return fmt.Errorf("required field expression missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"expression", "limit", "missing", "sort", "total"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Expression = *all.Expression
	o.Limit = all.Limit
	o.Missing = all.Missing
	if all.Sort != nil && all.Sort.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sort = all.Sort
	o.Total = all.Total

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
