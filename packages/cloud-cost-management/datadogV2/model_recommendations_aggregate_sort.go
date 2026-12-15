// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// RecommendationsAggregateSort Order of the buckets of one `group_by` field. Without a sort, buckets are ordered alphabetically, in
// ascending order. A sort without `order` is descending.
type RecommendationsAggregateSort struct {
	// Aggregation to compute. `cardinality` counts distinct values; `pc75` to `pc99` are percentiles.
	Aggregation *RecommendationsAggregateFunction `json:"aggregation,omitempty"`
	// Field of the compute to sort by (only for `type: measure`). `aggregation` and `expression` must
	// match one of the request's computes; for `count`, the expression can be omitted.
	Expression *string `json:"expression,omitempty"`
	// Direction of sort.
	Order *QuerySortOrder `json:"order,omitempty"`
	// `alphabetical` orders by the field's value; `measure` orders by one of the request's computes.
	Type *RecommendationsAggregateSortType `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRecommendationsAggregateSort instantiates a new RecommendationsAggregateSort object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRecommendationsAggregateSort() *RecommendationsAggregateSort {
	this := RecommendationsAggregateSort{}
	var order QuerySortOrder = QUERYSORTORDER_DESC
	this.Order = &order
	var typeVar RecommendationsAggregateSortType = RECOMMENDATIONSAGGREGATESORTTYPE_ALPHABETICAL
	this.Type = &typeVar
	return &this
}

// NewRecommendationsAggregateSortWithDefaults instantiates a new RecommendationsAggregateSort object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRecommendationsAggregateSortWithDefaults() *RecommendationsAggregateSort {
	this := RecommendationsAggregateSort{}
	var order QuerySortOrder = QUERYSORTORDER_DESC
	this.Order = &order
	var typeVar RecommendationsAggregateSortType = RECOMMENDATIONSAGGREGATESORTTYPE_ALPHABETICAL
	this.Type = &typeVar
	return &this
}

// GetAggregation returns the Aggregation field value if set, zero value otherwise.
func (o *RecommendationsAggregateSort) GetAggregation() RecommendationsAggregateFunction {
	if o == nil || o.Aggregation == nil {
		var ret RecommendationsAggregateFunction
		return ret
	}
	return *o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateSort) GetAggregationOk() (*RecommendationsAggregateFunction, bool) {
	if o == nil || o.Aggregation == nil {
		return nil, false
	}
	return o.Aggregation, true
}

// HasAggregation returns a boolean if a field has been set.
func (o *RecommendationsAggregateSort) HasAggregation() bool {
	return o != nil && o.Aggregation != nil
}

// SetAggregation gets a reference to the given RecommendationsAggregateFunction and assigns it to the Aggregation field.
func (o *RecommendationsAggregateSort) SetAggregation(v RecommendationsAggregateFunction) {
	o.Aggregation = &v
}

// GetExpression returns the Expression field value if set, zero value otherwise.
func (o *RecommendationsAggregateSort) GetExpression() string {
	if o == nil || o.Expression == nil {
		var ret string
		return ret
	}
	return *o.Expression
}

// GetExpressionOk returns a tuple with the Expression field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateSort) GetExpressionOk() (*string, bool) {
	if o == nil || o.Expression == nil {
		return nil, false
	}
	return o.Expression, true
}

// HasExpression returns a boolean if a field has been set.
func (o *RecommendationsAggregateSort) HasExpression() bool {
	return o != nil && o.Expression != nil
}

// SetExpression gets a reference to the given string and assigns it to the Expression field.
func (o *RecommendationsAggregateSort) SetExpression(v string) {
	o.Expression = &v
}

// GetOrder returns the Order field value if set, zero value otherwise.
func (o *RecommendationsAggregateSort) GetOrder() QuerySortOrder {
	if o == nil || o.Order == nil {
		var ret QuerySortOrder
		return ret
	}
	return *o.Order
}

// GetOrderOk returns a tuple with the Order field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateSort) GetOrderOk() (*QuerySortOrder, bool) {
	if o == nil || o.Order == nil {
		return nil, false
	}
	return o.Order, true
}

// HasOrder returns a boolean if a field has been set.
func (o *RecommendationsAggregateSort) HasOrder() bool {
	return o != nil && o.Order != nil
}

// SetOrder gets a reference to the given QuerySortOrder and assigns it to the Order field.
func (o *RecommendationsAggregateSort) SetOrder(v QuerySortOrder) {
	o.Order = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *RecommendationsAggregateSort) GetType() RecommendationsAggregateSortType {
	if o == nil || o.Type == nil {
		var ret RecommendationsAggregateSortType
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RecommendationsAggregateSort) GetTypeOk() (*RecommendationsAggregateSortType, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *RecommendationsAggregateSort) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given RecommendationsAggregateSortType and assigns it to the Type field.
func (o *RecommendationsAggregateSort) SetType(v RecommendationsAggregateSortType) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RecommendationsAggregateSort) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Aggregation != nil {
		toSerialize["aggregation"] = o.Aggregation
	}
	if o.Expression != nil {
		toSerialize["expression"] = o.Expression
	}
	if o.Order != nil {
		toSerialize["order"] = o.Order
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
func (o *RecommendationsAggregateSort) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *RecommendationsAggregateFunction `json:"aggregation,omitempty"`
		Expression  *string                           `json:"expression,omitempty"`
		Order       *QuerySortOrder                   `json:"order,omitempty"`
		Type        *RecommendationsAggregateSortType `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregation", "expression", "order", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Aggregation != nil && !all.Aggregation.IsValid() {
		hasInvalidField = true
	} else {
		o.Aggregation = all.Aggregation
	}
	o.Expression = all.Expression
	if all.Order != nil && !all.Order.IsValid() {
		hasInvalidField = true
	} else {
		o.Order = all.Order
	}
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
