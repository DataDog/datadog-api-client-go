// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DemJourneyBurnRateSnapshot The stored SLO burn-rate snapshot, if available. This detail is returned when you get a single journey and can be omitted from search results. An omitted numeric field doesn't mean the value is zero.
type DemJourneyBurnRateSnapshot struct {
	// The percentage of the error budget consumed over the snapshot window. For example, `12.5` means 12.5% of the budget is consumed. Values above 100 indicate that the budget is exceeded.
	ErrorBudgetConsumed *float64 `json:"error_budget_consumed,omitempty"`
	// The time this snapshot was computed or stored, if available. Use this value to assess the freshness of the snapshot, independent of the requested analysis window.
	IndexedAt *time.Time `json:"indexed_at,omitempty"`
	// Window over which this burn rate and budget-consumed value were computed.
	Timeframe *string `json:"timeframe,omitempty"`
	// The burn rate as a multiple of the sustainable error rate. A value of 1 means the error budget is being consumed at exactly the sustainable rate. This value isn't a percentage of budget consumed.
	Value *float64 `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewDemJourneyBurnRateSnapshot instantiates a new DemJourneyBurnRateSnapshot object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewDemJourneyBurnRateSnapshot() *DemJourneyBurnRateSnapshot {
	this := DemJourneyBurnRateSnapshot{}
	return &this
}

// NewDemJourneyBurnRateSnapshotWithDefaults instantiates a new DemJourneyBurnRateSnapshot object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewDemJourneyBurnRateSnapshotWithDefaults() *DemJourneyBurnRateSnapshot {
	this := DemJourneyBurnRateSnapshot{}
	return &this
}

// GetErrorBudgetConsumed returns the ErrorBudgetConsumed field value if set, zero value otherwise.
func (o *DemJourneyBurnRateSnapshot) GetErrorBudgetConsumed() float64 {
	if o == nil || o.ErrorBudgetConsumed == nil {
		var ret float64
		return ret
	}
	return *o.ErrorBudgetConsumed
}

// GetErrorBudgetConsumedOk returns a tuple with the ErrorBudgetConsumed field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyBurnRateSnapshot) GetErrorBudgetConsumedOk() (*float64, bool) {
	if o == nil || o.ErrorBudgetConsumed == nil {
		return nil, false
	}
	return o.ErrorBudgetConsumed, true
}

// HasErrorBudgetConsumed returns a boolean if a field has been set.
func (o *DemJourneyBurnRateSnapshot) HasErrorBudgetConsumed() bool {
	return o != nil && o.ErrorBudgetConsumed != nil
}

// SetErrorBudgetConsumed gets a reference to the given float64 and assigns it to the ErrorBudgetConsumed field.
func (o *DemJourneyBurnRateSnapshot) SetErrorBudgetConsumed(v float64) {
	o.ErrorBudgetConsumed = &v
}

// GetIndexedAt returns the IndexedAt field value if set, zero value otherwise.
func (o *DemJourneyBurnRateSnapshot) GetIndexedAt() time.Time {
	if o == nil || o.IndexedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.IndexedAt
}

// GetIndexedAtOk returns a tuple with the IndexedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyBurnRateSnapshot) GetIndexedAtOk() (*time.Time, bool) {
	if o == nil || o.IndexedAt == nil {
		return nil, false
	}
	return o.IndexedAt, true
}

// HasIndexedAt returns a boolean if a field has been set.
func (o *DemJourneyBurnRateSnapshot) HasIndexedAt() bool {
	return o != nil && o.IndexedAt != nil
}

// SetIndexedAt gets a reference to the given time.Time and assigns it to the IndexedAt field.
func (o *DemJourneyBurnRateSnapshot) SetIndexedAt(v time.Time) {
	o.IndexedAt = &v
}

// GetTimeframe returns the Timeframe field value if set, zero value otherwise.
func (o *DemJourneyBurnRateSnapshot) GetTimeframe() string {
	if o == nil || o.Timeframe == nil {
		var ret string
		return ret
	}
	return *o.Timeframe
}

// GetTimeframeOk returns a tuple with the Timeframe field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyBurnRateSnapshot) GetTimeframeOk() (*string, bool) {
	if o == nil || o.Timeframe == nil {
		return nil, false
	}
	return o.Timeframe, true
}

// HasTimeframe returns a boolean if a field has been set.
func (o *DemJourneyBurnRateSnapshot) HasTimeframe() bool {
	return o != nil && o.Timeframe != nil
}

// SetTimeframe gets a reference to the given string and assigns it to the Timeframe field.
func (o *DemJourneyBurnRateSnapshot) SetTimeframe(v string) {
	o.Timeframe = &v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *DemJourneyBurnRateSnapshot) GetValue() float64 {
	if o == nil || o.Value == nil {
		var ret float64
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *DemJourneyBurnRateSnapshot) GetValueOk() (*float64, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *DemJourneyBurnRateSnapshot) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given float64 and assigns it to the Value field.
func (o *DemJourneyBurnRateSnapshot) SetValue(v float64) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o DemJourneyBurnRateSnapshot) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ErrorBudgetConsumed != nil {
		toSerialize["error_budget_consumed"] = o.ErrorBudgetConsumed
	}
	if o.IndexedAt != nil {
		if o.IndexedAt.Nanosecond() == 0 {
			toSerialize["indexed_at"] = o.IndexedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["indexed_at"] = o.IndexedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Timeframe != nil {
		toSerialize["timeframe"] = o.Timeframe
	}
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *DemJourneyBurnRateSnapshot) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ErrorBudgetConsumed *float64   `json:"error_budget_consumed,omitempty"`
		IndexedAt           *time.Time `json:"indexed_at,omitempty"`
		Timeframe           *string    `json:"timeframe,omitempty"`
		Value               *float64   `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"error_budget_consumed", "indexed_at", "timeframe", "value"})
	} else {
		return err
	}
	o.ErrorBudgetConsumed = all.ErrorBudgetConsumed
	o.IndexedAt = all.IndexedAt
	o.Timeframe = all.Timeframe
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
