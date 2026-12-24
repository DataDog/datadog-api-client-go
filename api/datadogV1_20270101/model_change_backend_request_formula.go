// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ChangeBackendRequestFormula Change Backend Request Formula.
type ChangeBackendRequestFormula struct {
	// Change Type Options.
	ChangeType *ChangeTypeOptions `json:"change_type,omitempty"`
	// List of formulas that operate on queries.
	Formulas []WidgetFormula `json:"formulas,omitempty"`
	// Increase good.
	IncreaseGood *bool `json:"increase_good,omitempty"`
	// Limits the number of rows shown in the Change widget's table UI.
	// This is applied after all the change calculations done in the widget code
	// unlike any query or request-level limits.
	Limit *float64 `json:"limit,omitempty"`
	// Order By Options.
	OrderBy *OrderByOptions `json:"order_by,omitempty"`
	// Query Sort Order.
	OrderDir *QuerySortOrder `json:"order_dir,omitempty"`
	// Array of formula queries, used in the formulas request to run multiple queries before operating on their results
	Queries []FormulaAndFunctionQueryDefinition `json:"queries"`
	// Scalar response format discriminator.
	ResponseFormat FormulaAndFunctionResponseFormatScalar `json:"response_format"`
	// Show present.
	ShowPresent *bool `json:"show_present,omitempty"`
	// Scalar Formula Sort.
	Sort *ScalarFormulaSort `json:"sort,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewChangeBackendRequestFormula instantiates a new ChangeBackendRequestFormula object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewChangeBackendRequestFormula(queries []FormulaAndFunctionQueryDefinition, responseFormat FormulaAndFunctionResponseFormatScalar) *ChangeBackendRequestFormula {
	this := ChangeBackendRequestFormula{}
	this.Queries = queries
	this.ResponseFormat = responseFormat
	return &this
}

// NewChangeBackendRequestFormulaWithDefaults instantiates a new ChangeBackendRequestFormula object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewChangeBackendRequestFormulaWithDefaults() *ChangeBackendRequestFormula {
	this := ChangeBackendRequestFormula{}
	return &this
}

// GetChangeType returns the ChangeType field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetChangeType() ChangeTypeOptions {
	if o == nil || o.ChangeType == nil {
		var ret ChangeTypeOptions
		return ret
	}
	return *o.ChangeType
}

// GetChangeTypeOk returns a tuple with the ChangeType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetChangeTypeOk() (*ChangeTypeOptions, bool) {
	if o == nil || o.ChangeType == nil {
		return nil, false
	}
	return o.ChangeType, true
}

// HasChangeType returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasChangeType() bool {
	return o != nil && o.ChangeType != nil
}

// SetChangeType gets a reference to the given ChangeTypeOptions and assigns it to the ChangeType field.
func (o *ChangeBackendRequestFormula) SetChangeType(v ChangeTypeOptions) {
	o.ChangeType = &v
}

// GetFormulas returns the Formulas field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetFormulas() []WidgetFormula {
	if o == nil || o.Formulas == nil {
		var ret []WidgetFormula
		return ret
	}
	return o.Formulas
}

// GetFormulasOk returns a tuple with the Formulas field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetFormulasOk() (*[]WidgetFormula, bool) {
	if o == nil || o.Formulas == nil {
		return nil, false
	}
	return &o.Formulas, true
}

// HasFormulas returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasFormulas() bool {
	return o != nil && o.Formulas != nil
}

// SetFormulas gets a reference to the given []WidgetFormula and assigns it to the Formulas field.
func (o *ChangeBackendRequestFormula) SetFormulas(v []WidgetFormula) {
	o.Formulas = v
}

// GetIncreaseGood returns the IncreaseGood field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetIncreaseGood() bool {
	if o == nil || o.IncreaseGood == nil {
		var ret bool
		return ret
	}
	return *o.IncreaseGood
}

// GetIncreaseGoodOk returns a tuple with the IncreaseGood field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetIncreaseGoodOk() (*bool, bool) {
	if o == nil || o.IncreaseGood == nil {
		return nil, false
	}
	return o.IncreaseGood, true
}

// HasIncreaseGood returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasIncreaseGood() bool {
	return o != nil && o.IncreaseGood != nil
}

// SetIncreaseGood gets a reference to the given bool and assigns it to the IncreaseGood field.
func (o *ChangeBackendRequestFormula) SetIncreaseGood(v bool) {
	o.IncreaseGood = &v
}

// GetLimit returns the Limit field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetLimit() float64 {
	if o == nil || o.Limit == nil {
		var ret float64
		return ret
	}
	return *o.Limit
}

// GetLimitOk returns a tuple with the Limit field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetLimitOk() (*float64, bool) {
	if o == nil || o.Limit == nil {
		return nil, false
	}
	return o.Limit, true
}

// HasLimit returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasLimit() bool {
	return o != nil && o.Limit != nil
}

// SetLimit gets a reference to the given float64 and assigns it to the Limit field.
func (o *ChangeBackendRequestFormula) SetLimit(v float64) {
	o.Limit = &v
}

// GetOrderBy returns the OrderBy field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetOrderBy() OrderByOptions {
	if o == nil || o.OrderBy == nil {
		var ret OrderByOptions
		return ret
	}
	return *o.OrderBy
}

// GetOrderByOk returns a tuple with the OrderBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetOrderByOk() (*OrderByOptions, bool) {
	if o == nil || o.OrderBy == nil {
		return nil, false
	}
	return o.OrderBy, true
}

// HasOrderBy returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasOrderBy() bool {
	return o != nil && o.OrderBy != nil
}

// SetOrderBy gets a reference to the given OrderByOptions and assigns it to the OrderBy field.
func (o *ChangeBackendRequestFormula) SetOrderBy(v OrderByOptions) {
	o.OrderBy = &v
}

// GetOrderDir returns the OrderDir field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetOrderDir() QuerySortOrder {
	if o == nil || o.OrderDir == nil {
		var ret QuerySortOrder
		return ret
	}
	return *o.OrderDir
}

// GetOrderDirOk returns a tuple with the OrderDir field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetOrderDirOk() (*QuerySortOrder, bool) {
	if o == nil || o.OrderDir == nil {
		return nil, false
	}
	return o.OrderDir, true
}

// HasOrderDir returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasOrderDir() bool {
	return o != nil && o.OrderDir != nil
}

// SetOrderDir gets a reference to the given QuerySortOrder and assigns it to the OrderDir field.
func (o *ChangeBackendRequestFormula) SetOrderDir(v QuerySortOrder) {
	o.OrderDir = &v
}

// GetQueries returns the Queries field value.
func (o *ChangeBackendRequestFormula) GetQueries() []FormulaAndFunctionQueryDefinition {
	if o == nil {
		var ret []FormulaAndFunctionQueryDefinition
		return ret
	}
	return o.Queries
}

// GetQueriesOk returns a tuple with the Queries field value
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetQueriesOk() (*[]FormulaAndFunctionQueryDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Queries, true
}

// SetQueries sets field value.
func (o *ChangeBackendRequestFormula) SetQueries(v []FormulaAndFunctionQueryDefinition) {
	o.Queries = v
}

// GetResponseFormat returns the ResponseFormat field value.
func (o *ChangeBackendRequestFormula) GetResponseFormat() FormulaAndFunctionResponseFormatScalar {
	if o == nil {
		var ret FormulaAndFunctionResponseFormatScalar
		return ret
	}
	return o.ResponseFormat
}

// GetResponseFormatOk returns a tuple with the ResponseFormat field value
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetResponseFormatOk() (*FormulaAndFunctionResponseFormatScalar, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResponseFormat, true
}

// SetResponseFormat sets field value.
func (o *ChangeBackendRequestFormula) SetResponseFormat(v FormulaAndFunctionResponseFormatScalar) {
	o.ResponseFormat = v
}

// GetShowPresent returns the ShowPresent field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetShowPresent() bool {
	if o == nil || o.ShowPresent == nil {
		var ret bool
		return ret
	}
	return *o.ShowPresent
}

// GetShowPresentOk returns a tuple with the ShowPresent field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetShowPresentOk() (*bool, bool) {
	if o == nil || o.ShowPresent == nil {
		return nil, false
	}
	return o.ShowPresent, true
}

// HasShowPresent returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasShowPresent() bool {
	return o != nil && o.ShowPresent != nil
}

// SetShowPresent gets a reference to the given bool and assigns it to the ShowPresent field.
func (o *ChangeBackendRequestFormula) SetShowPresent(v bool) {
	o.ShowPresent = &v
}

// GetSort returns the Sort field value if set, zero value otherwise.
func (o *ChangeBackendRequestFormula) GetSort() ScalarFormulaSort {
	if o == nil || o.Sort == nil {
		var ret ScalarFormulaSort
		return ret
	}
	return *o.Sort
}

// GetSortOk returns a tuple with the Sort field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ChangeBackendRequestFormula) GetSortOk() (*ScalarFormulaSort, bool) {
	if o == nil || o.Sort == nil {
		return nil, false
	}
	return o.Sort, true
}

// HasSort returns a boolean if a field has been set.
func (o *ChangeBackendRequestFormula) HasSort() bool {
	return o != nil && o.Sort != nil
}

// SetSort gets a reference to the given ScalarFormulaSort and assigns it to the Sort field.
func (o *ChangeBackendRequestFormula) SetSort(v ScalarFormulaSort) {
	o.Sort = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ChangeBackendRequestFormula) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ChangeType != nil {
		toSerialize["change_type"] = o.ChangeType
	}
	if o.Formulas != nil {
		toSerialize["formulas"] = o.Formulas
	}
	if o.IncreaseGood != nil {
		toSerialize["increase_good"] = o.IncreaseGood
	}
	if o.Limit != nil {
		toSerialize["limit"] = o.Limit
	}
	if o.OrderBy != nil {
		toSerialize["order_by"] = o.OrderBy
	}
	if o.OrderDir != nil {
		toSerialize["order_dir"] = o.OrderDir
	}
	toSerialize["queries"] = o.Queries
	toSerialize["response_format"] = o.ResponseFormat
	if o.ShowPresent != nil {
		toSerialize["show_present"] = o.ShowPresent
	}
	if o.Sort != nil {
		toSerialize["sort"] = o.Sort
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ChangeBackendRequestFormula) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ChangeType     *ChangeTypeOptions                      `json:"change_type,omitempty"`
		Formulas       []WidgetFormula                         `json:"formulas,omitempty"`
		IncreaseGood   *bool                                   `json:"increase_good,omitempty"`
		Limit          *float64                                `json:"limit,omitempty"`
		OrderBy        *OrderByOptions                         `json:"order_by,omitempty"`
		OrderDir       *QuerySortOrder                         `json:"order_dir,omitempty"`
		Queries        *[]FormulaAndFunctionQueryDefinition    `json:"queries"`
		ResponseFormat *FormulaAndFunctionResponseFormatScalar `json:"response_format"`
		ShowPresent    *bool                                   `json:"show_present,omitempty"`
		Sort           *ScalarFormulaSort                      `json:"sort,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Queries == nil {
		return fmt.Errorf("required field queries missing")
	}
	if all.ResponseFormat == nil {
		return fmt.Errorf("required field response_format missing")
	}

	hasInvalidField := false
	if all.ChangeType != nil && !all.ChangeType.IsValid() {
		hasInvalidField = true
	} else {
		o.ChangeType = all.ChangeType
	}
	o.Formulas = all.Formulas
	o.IncreaseGood = all.IncreaseGood
	o.Limit = all.Limit
	if all.OrderBy != nil && !all.OrderBy.IsValid() {
		hasInvalidField = true
	} else {
		o.OrderBy = all.OrderBy
	}
	if all.OrderDir != nil && !all.OrderDir.IsValid() {
		hasInvalidField = true
	} else {
		o.OrderDir = all.OrderDir
	}
	o.Queries = *all.Queries
	if !all.ResponseFormat.IsValid() {
		hasInvalidField = true
	} else {
		o.ResponseFormat = *all.ResponseFormat
	}
	o.ShowPresent = all.ShowPresent
	if all.Sort != nil && all.Sort.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Sort = all.Sort

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
