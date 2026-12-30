// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CommitmentsAzurePrePurchasePlanCommitment Azure pre-purchase plan details. Costs are in the unit given by `meta.cost_unit`.
type CommitmentsAzurePrePurchasePlanCommitment struct {
	// The product order ID of the plan.
	CommitmentId string `json:"commitment_id"`
	// The purchase cost of the plan. `null` when unknown.
	Cost datadog.NullableFloat64 `json:"cost"`
	// The discount on the list value of the purchased units, from 0 to 100. `null` when it cannot be derived.
	Discount datadog.NullableFloat64 `json:"discount"`
	// The last day of the plan. Omitted when unknown.
	ExpirationDate *string `json:"expiration_date,omitempty"`
	// The display name of the plan.
	Name string `json:"name"`
	// The number of units purchased. `null` when unknown.
	PurchasedUnits datadog.NullableFloat64 `json:"purchased_units"`
	// The savings realized during the requested time range. `null` when unknown.
	RealizedSavingsInPeriod datadog.NullableFloat64 `json:"realized_savings_in_period"`
	// The cost left to use at the end of the requested time range. `null` when unknown.
	Remaining datadog.NullableFloat64 `json:"remaining"`
	// The percentage of the cost left to use, from 0 to 100. `null` when unknown.
	RemainingPercent datadog.NullableFloat64 `json:"remaining_percent"`
	// The start date of the plan. Omitted when unknown.
	StartDate *string `json:"start_date,omitempty"`
	// Status of an Azure pre-purchase plan. `null` when the expiration date is unknown.
	Status NullableCommitmentsAzurePrePurchasePlanStatus `json:"status"`
	// The plan term in whole months. Omitted when the term is unknown.
	TermLengthMonths *int64 `json:"term_length_months,omitempty"`
	// The Azure meter category of the plan.
	Type string `json:"type"`
	// The label of the purchased units. `null` when unknown.
	UnitLabel datadog.NullableString `json:"unit_label"`
	// The cost used from the purchase to the end of the requested time range. `null` when unknown.
	Used datadog.NullableFloat64 `json:"used"`
	// The cost used during the requested time range. `null` when unknown.
	UsedInPeriod datadog.NullableFloat64 `json:"used_in_period"`
	// The cost an expired plan left unused. `0` for an active plan, and `null` when unknown.
	Wasted datadog.NullableFloat64 `json:"wasted"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCommitmentsAzurePrePurchasePlanCommitment instantiates a new CommitmentsAzurePrePurchasePlanCommitment object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCommitmentsAzurePrePurchasePlanCommitment(commitmentId string, cost datadog.NullableFloat64, discount datadog.NullableFloat64, name string, purchasedUnits datadog.NullableFloat64, realizedSavingsInPeriod datadog.NullableFloat64, remaining datadog.NullableFloat64, remainingPercent datadog.NullableFloat64, status NullableCommitmentsAzurePrePurchasePlanStatus, typeVar string, unitLabel datadog.NullableString, used datadog.NullableFloat64, usedInPeriod datadog.NullableFloat64, wasted datadog.NullableFloat64) *CommitmentsAzurePrePurchasePlanCommitment {
	this := CommitmentsAzurePrePurchasePlanCommitment{}
	this.CommitmentId = commitmentId
	this.Cost = cost
	this.Discount = discount
	this.Name = name
	this.PurchasedUnits = purchasedUnits
	this.RealizedSavingsInPeriod = realizedSavingsInPeriod
	this.Remaining = remaining
	this.RemainingPercent = remainingPercent
	this.Status = status
	this.Type = typeVar
	this.UnitLabel = unitLabel
	this.Used = used
	this.UsedInPeriod = usedInPeriod
	this.Wasted = wasted
	return &this
}

// NewCommitmentsAzurePrePurchasePlanCommitmentWithDefaults instantiates a new CommitmentsAzurePrePurchasePlanCommitment object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCommitmentsAzurePrePurchasePlanCommitmentWithDefaults() *CommitmentsAzurePrePurchasePlanCommitment {
	this := CommitmentsAzurePrePurchasePlanCommitment{}
	return &this
}

// GetCommitmentId returns the CommitmentId field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetCommitmentId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CommitmentId
}

// GetCommitmentIdOk returns a tuple with the CommitmentId field value
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetCommitmentIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CommitmentId, true
}

// SetCommitmentId sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetCommitmentId(v string) {
	o.CommitmentId = v
}

// GetCost returns the Cost field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetCost() float64 {
	if o == nil || o.Cost.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Cost.Get()
}

// GetCostOk returns a tuple with the Cost field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetCostOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Cost.Get(), o.Cost.IsSet()
}

// SetCost sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetCost(v float64) {
	o.Cost.Set(&v)
}

// GetDiscount returns the Discount field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetDiscount() float64 {
	if o == nil || o.Discount.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Discount.Get()
}

// GetDiscountOk returns a tuple with the Discount field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetDiscountOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Discount.Get(), o.Discount.IsSet()
}

// SetDiscount sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetDiscount(v float64) {
	o.Discount.Set(&v)
}

// GetExpirationDate returns the ExpirationDate field value if set, zero value otherwise.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetExpirationDate() string {
	if o == nil || o.ExpirationDate == nil {
		var ret string
		return ret
	}
	return *o.ExpirationDate
}

// GetExpirationDateOk returns a tuple with the ExpirationDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetExpirationDateOk() (*string, bool) {
	if o == nil || o.ExpirationDate == nil {
		return nil, false
	}
	return o.ExpirationDate, true
}

// HasExpirationDate returns a boolean if a field has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) HasExpirationDate() bool {
	return o != nil && o.ExpirationDate != nil
}

// SetExpirationDate gets a reference to the given string and assigns it to the ExpirationDate field.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetExpirationDate(v string) {
	o.ExpirationDate = &v
}

// GetName returns the Name field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetName(v string) {
	o.Name = v
}

// GetPurchasedUnits returns the PurchasedUnits field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetPurchasedUnits() float64 {
	if o == nil || o.PurchasedUnits.Get() == nil {
		var ret float64
		return ret
	}
	return *o.PurchasedUnits.Get()
}

// GetPurchasedUnitsOk returns a tuple with the PurchasedUnits field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetPurchasedUnitsOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.PurchasedUnits.Get(), o.PurchasedUnits.IsSet()
}

// SetPurchasedUnits sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetPurchasedUnits(v float64) {
	o.PurchasedUnits.Set(&v)
}

// GetRealizedSavingsInPeriod returns the RealizedSavingsInPeriod field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRealizedSavingsInPeriod() float64 {
	if o == nil || o.RealizedSavingsInPeriod.Get() == nil {
		var ret float64
		return ret
	}
	return *o.RealizedSavingsInPeriod.Get()
}

// GetRealizedSavingsInPeriodOk returns a tuple with the RealizedSavingsInPeriod field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRealizedSavingsInPeriodOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.RealizedSavingsInPeriod.Get(), o.RealizedSavingsInPeriod.IsSet()
}

// SetRealizedSavingsInPeriod sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetRealizedSavingsInPeriod(v float64) {
	o.RealizedSavingsInPeriod.Set(&v)
}

// GetRemaining returns the Remaining field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRemaining() float64 {
	if o == nil || o.Remaining.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Remaining.Get()
}

// GetRemainingOk returns a tuple with the Remaining field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRemainingOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Remaining.Get(), o.Remaining.IsSet()
}

// SetRemaining sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetRemaining(v float64) {
	o.Remaining.Set(&v)
}

// GetRemainingPercent returns the RemainingPercent field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRemainingPercent() float64 {
	if o == nil || o.RemainingPercent.Get() == nil {
		var ret float64
		return ret
	}
	return *o.RemainingPercent.Get()
}

// GetRemainingPercentOk returns a tuple with the RemainingPercent field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetRemainingPercentOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.RemainingPercent.Get(), o.RemainingPercent.IsSet()
}

// SetRemainingPercent sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetRemainingPercent(v float64) {
	o.RemainingPercent.Set(&v)
}

// GetStartDate returns the StartDate field value if set, zero value otherwise.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetStartDate() string {
	if o == nil || o.StartDate == nil {
		var ret string
		return ret
	}
	return *o.StartDate
}

// GetStartDateOk returns a tuple with the StartDate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetStartDateOk() (*string, bool) {
	if o == nil || o.StartDate == nil {
		return nil, false
	}
	return o.StartDate, true
}

// HasStartDate returns a boolean if a field has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) HasStartDate() bool {
	return o != nil && o.StartDate != nil
}

// SetStartDate gets a reference to the given string and assigns it to the StartDate field.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetStartDate(v string) {
	o.StartDate = &v
}

// GetStatus returns the Status field value.
// If the value is explicit nil, the zero value for CommitmentsAzurePrePurchasePlanStatus will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetStatus() CommitmentsAzurePrePurchasePlanStatus {
	if o == nil || o.Status.Get() == nil {
		var ret CommitmentsAzurePrePurchasePlanStatus
		return ret
	}
	return *o.Status.Get()
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetStatusOk() (*CommitmentsAzurePrePurchasePlanStatus, bool) {
	if o == nil {
		return nil, false
	}
	return o.Status.Get(), o.Status.IsSet()
}

// SetStatus sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetStatus(v CommitmentsAzurePrePurchasePlanStatus) {
	o.Status.Set(&v)
}

// GetTermLengthMonths returns the TermLengthMonths field value if set, zero value otherwise.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetTermLengthMonths() int64 {
	if o == nil || o.TermLengthMonths == nil {
		var ret int64
		return ret
	}
	return *o.TermLengthMonths
}

// GetTermLengthMonthsOk returns a tuple with the TermLengthMonths field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetTermLengthMonthsOk() (*int64, bool) {
	if o == nil || o.TermLengthMonths == nil {
		return nil, false
	}
	return o.TermLengthMonths, true
}

// HasTermLengthMonths returns a boolean if a field has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) HasTermLengthMonths() bool {
	return o != nil && o.TermLengthMonths != nil
}

// SetTermLengthMonths gets a reference to the given int64 and assigns it to the TermLengthMonths field.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetTermLengthMonths(v int64) {
	o.TermLengthMonths = &v
}

// GetType returns the Type field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetType(v string) {
	o.Type = v
}

// GetUnitLabel returns the UnitLabel field value.
// If the value is explicit nil, the zero value for string will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUnitLabel() string {
	if o == nil || o.UnitLabel.Get() == nil {
		var ret string
		return ret
	}
	return *o.UnitLabel.Get()
}

// GetUnitLabelOk returns a tuple with the UnitLabel field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUnitLabelOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.UnitLabel.Get(), o.UnitLabel.IsSet()
}

// SetUnitLabel sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetUnitLabel(v string) {
	o.UnitLabel.Set(&v)
}

// GetUsed returns the Used field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUsed() float64 {
	if o == nil || o.Used.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Used.Get()
}

// GetUsedOk returns a tuple with the Used field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUsedOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Used.Get(), o.Used.IsSet()
}

// SetUsed sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetUsed(v float64) {
	o.Used.Set(&v)
}

// GetUsedInPeriod returns the UsedInPeriod field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUsedInPeriod() float64 {
	if o == nil || o.UsedInPeriod.Get() == nil {
		var ret float64
		return ret
	}
	return *o.UsedInPeriod.Get()
}

// GetUsedInPeriodOk returns a tuple with the UsedInPeriod field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetUsedInPeriodOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.UsedInPeriod.Get(), o.UsedInPeriod.IsSet()
}

// SetUsedInPeriod sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetUsedInPeriod(v float64) {
	o.UsedInPeriod.Set(&v)
}

// GetWasted returns the Wasted field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetWasted() float64 {
	if o == nil || o.Wasted.Get() == nil {
		var ret float64
		return ret
	}
	return *o.Wasted.Get()
}

// GetWastedOk returns a tuple with the Wasted field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CommitmentsAzurePrePurchasePlanCommitment) GetWastedOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.Wasted.Get(), o.Wasted.IsSet()
}

// SetWasted sets field value.
func (o *CommitmentsAzurePrePurchasePlanCommitment) SetWasted(v float64) {
	o.Wasted.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o CommitmentsAzurePrePurchasePlanCommitment) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["commitment_id"] = o.CommitmentId
	toSerialize["cost"] = o.Cost.Get()
	toSerialize["discount"] = o.Discount.Get()
	if o.ExpirationDate != nil {
		toSerialize["expiration_date"] = o.ExpirationDate
	}
	toSerialize["name"] = o.Name
	toSerialize["purchased_units"] = o.PurchasedUnits.Get()
	toSerialize["realized_savings_in_period"] = o.RealizedSavingsInPeriod.Get()
	toSerialize["remaining"] = o.Remaining.Get()
	toSerialize["remaining_percent"] = o.RemainingPercent.Get()
	if o.StartDate != nil {
		toSerialize["start_date"] = o.StartDate
	}
	toSerialize["status"] = o.Status.Get()
	if o.TermLengthMonths != nil {
		toSerialize["term_length_months"] = o.TermLengthMonths
	}
	toSerialize["type"] = o.Type
	toSerialize["unit_label"] = o.UnitLabel.Get()
	toSerialize["used"] = o.Used.Get()
	toSerialize["used_in_period"] = o.UsedInPeriod.Get()
	toSerialize["wasted"] = o.Wasted.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CommitmentsAzurePrePurchasePlanCommitment) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CommitmentId            *string                                       `json:"commitment_id"`
		Cost                    datadog.NullableFloat64                       `json:"cost"`
		Discount                datadog.NullableFloat64                       `json:"discount"`
		ExpirationDate          *string                                       `json:"expiration_date,omitempty"`
		Name                    *string                                       `json:"name"`
		PurchasedUnits          datadog.NullableFloat64                       `json:"purchased_units"`
		RealizedSavingsInPeriod datadog.NullableFloat64                       `json:"realized_savings_in_period"`
		Remaining               datadog.NullableFloat64                       `json:"remaining"`
		RemainingPercent        datadog.NullableFloat64                       `json:"remaining_percent"`
		StartDate               *string                                       `json:"start_date,omitempty"`
		Status                  NullableCommitmentsAzurePrePurchasePlanStatus `json:"status"`
		TermLengthMonths        *int64                                        `json:"term_length_months,omitempty"`
		Type                    *string                                       `json:"type"`
		UnitLabel               datadog.NullableString                        `json:"unit_label"`
		Used                    datadog.NullableFloat64                       `json:"used"`
		UsedInPeriod            datadog.NullableFloat64                       `json:"used_in_period"`
		Wasted                  datadog.NullableFloat64                       `json:"wasted"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CommitmentId == nil {
		return fmt.Errorf("required field commitment_id missing")
	}
	if !all.Cost.IsSet() {
		return fmt.Errorf("required field cost missing")
	}
	if !all.Discount.IsSet() {
		return fmt.Errorf("required field discount missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if !all.PurchasedUnits.IsSet() {
		return fmt.Errorf("required field purchased_units missing")
	}
	if !all.RealizedSavingsInPeriod.IsSet() {
		return fmt.Errorf("required field realized_savings_in_period missing")
	}
	if !all.Remaining.IsSet() {
		return fmt.Errorf("required field remaining missing")
	}
	if !all.RemainingPercent.IsSet() {
		return fmt.Errorf("required field remaining_percent missing")
	}
	if !all.Status.IsSet() {
		return fmt.Errorf("required field status missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	if !all.UnitLabel.IsSet() {
		return fmt.Errorf("required field unit_label missing")
	}
	if !all.Used.IsSet() {
		return fmt.Errorf("required field used missing")
	}
	if !all.UsedInPeriod.IsSet() {
		return fmt.Errorf("required field used_in_period missing")
	}
	if !all.Wasted.IsSet() {
		return fmt.Errorf("required field wasted missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"commitment_id", "cost", "discount", "expiration_date", "name", "purchased_units", "realized_savings_in_period", "remaining", "remaining_percent", "start_date", "status", "term_length_months", "type", "unit_label", "used", "used_in_period", "wasted"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CommitmentId = *all.CommitmentId
	o.Cost = all.Cost
	o.Discount = all.Discount
	o.ExpirationDate = all.ExpirationDate
	o.Name = *all.Name
	o.PurchasedUnits = all.PurchasedUnits
	o.RealizedSavingsInPeriod = all.RealizedSavingsInPeriod
	o.Remaining = all.Remaining
	o.RemainingPercent = all.RemainingPercent
	o.StartDate = all.StartDate
	if all.Status.Get() != nil && !all.Status.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.Status = all.Status
	}
	o.TermLengthMonths = all.TermLengthMonths
	o.Type = *all.Type
	o.UnitLabel = all.UnitLabel
	o.Used = all.Used
	o.UsedInPeriod = all.UsedInPeriod
	o.Wasted = all.Wasted

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
