// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// CostRecommendationDataAttributesDailyCost Current daily cost of the resource, the same amount as the `@daily_cost` attribute. Multiply by 30
// for a monthly amount or by 365 for a yearly amount.
type CostRecommendationDataAttributesDailyCost struct {
	// Numeric amount of the daily cost.
	Amount float64 `json:"amount"`
	// ISO 4217 currency code for the amount, the organization's Cloud Cost Management display currency
	// (the `@daily_cost_currency` attribute).
	Currency string `json:"currency"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCostRecommendationDataAttributesDailyCost instantiates a new CostRecommendationDataAttributesDailyCost object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCostRecommendationDataAttributesDailyCost(amount float64, currency string) *CostRecommendationDataAttributesDailyCost {
	this := CostRecommendationDataAttributesDailyCost{}
	this.Amount = amount
	this.Currency = currency
	return &this
}

// NewCostRecommendationDataAttributesDailyCostWithDefaults instantiates a new CostRecommendationDataAttributesDailyCost object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCostRecommendationDataAttributesDailyCostWithDefaults() *CostRecommendationDataAttributesDailyCost {
	this := CostRecommendationDataAttributesDailyCost{}
	return &this
}

// GetAmount returns the Amount field value.
func (o *CostRecommendationDataAttributesDailyCost) GetAmount() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.Amount
}

// GetAmountOk returns a tuple with the Amount field value
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributesDailyCost) GetAmountOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Amount, true
}

// SetAmount sets field value.
func (o *CostRecommendationDataAttributesDailyCost) SetAmount(v float64) {
	o.Amount = v
}

// GetCurrency returns the Currency field value.
func (o *CostRecommendationDataAttributesDailyCost) GetCurrency() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Currency
}

// GetCurrencyOk returns a tuple with the Currency field value
// and a boolean to check if the value has been set.
func (o *CostRecommendationDataAttributesDailyCost) GetCurrencyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Currency, true
}

// SetCurrency sets field value.
func (o *CostRecommendationDataAttributesDailyCost) SetCurrency(v string) {
	o.Currency = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CostRecommendationDataAttributesDailyCost) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["amount"] = o.Amount
	toSerialize["currency"] = o.Currency

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CostRecommendationDataAttributesDailyCost) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Amount   *float64 `json:"amount"`
		Currency *string  `json:"currency"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Amount == nil {
		return fmt.Errorf("required field amount missing")
	}
	if all.Currency == nil {
		return fmt.Errorf("required field currency missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"amount", "currency"})
	} else {
		return err
	}
	o.Amount = *all.Amount
	o.Currency = *all.Currency

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
