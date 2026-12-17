// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthFieldPresence The presence of a field the rule's queries rely on, within a scope.
type SecurityMonitoringRuleHealthFieldPresence struct {
	// The name of the field.
	FieldName string `json:"fieldName"`
	// The field value the rule's query matches, as it appears in logs. Only present when the query matches a value.
	FieldValue *string `json:"fieldValue,omitempty"`
	// The drift gates evaluated on the field, each `true` when the gate fired. Only present when
	// `includeFieldGates` is `true`.
	Gates *SecurityMonitoringRuleHealthFieldGates `json:"gates,omitempty"`
	// The number of logs containing the field in the latest evaluation. Only present when available.
	LogCount *int64 `json:"logCount,omitempty"`
	// The field's daily log counts over the last 30 days, in ascending date order. Days
	// without data are omitted. Only present when `includeLogCounts` is `true`.
	LogCounts []SecurityMonitoringRuleHealthLogCount `json:"logCounts,omitempty"`
	// The rate at which the field is present in the scope's logs. Only present when available.
	PresenceRate *float64 `json:"presenceRate,omitempty"`
	// The relative change between `logCount` and the field's 29-day baseline average log count,
	// or `null` if either value is missing.
	PresenceRateChange datadog.NullableFloat64 `json:"presenceRateChange"`
	// The log scope the field presence is measured in, as a `source`, `service`, or `@ocsf.class_uid`
	// query, such as `source:cloudtrail`.
	Scope string `json:"scope"`
	// The presence status of a field.
	// - `MONITORING`: no issue was found with the field.
	// - `DRIFTING`: the field's log volume drifted from its baseline.
	// - `TRAILING_SILENCE`: the field stopped appearing in recent logs.
	// - `NO_MATCHES`: the field did not appear in any log of the period.
	// - `UNSUPPORTED`: the field has no presence data.
	Status SecurityMonitoringRuleHealthFieldPresenceStatus `json:"status"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHealthFieldPresence instantiates a new SecurityMonitoringRuleHealthFieldPresence object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHealthFieldPresence(fieldName string, presenceRateChange datadog.NullableFloat64, scope string, status SecurityMonitoringRuleHealthFieldPresenceStatus) *SecurityMonitoringRuleHealthFieldPresence {
	this := SecurityMonitoringRuleHealthFieldPresence{}
	this.FieldName = fieldName
	this.PresenceRateChange = presenceRateChange
	this.Scope = scope
	this.Status = status
	return &this
}

// NewSecurityMonitoringRuleHealthFieldPresenceWithDefaults instantiates a new SecurityMonitoringRuleHealthFieldPresence object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHealthFieldPresenceWithDefaults() *SecurityMonitoringRuleHealthFieldPresence {
	this := SecurityMonitoringRuleHealthFieldPresence{}
	return &this
}

// GetFieldName returns the FieldName field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetFieldName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.FieldName
}

// GetFieldNameOk returns a tuple with the FieldName field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetFieldNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FieldName, true
}

// SetFieldName sets field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetFieldName(v string) {
	o.FieldName = v
}

// GetFieldValue returns the FieldValue field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetFieldValue() string {
	if o == nil || o.FieldValue == nil {
		var ret string
		return ret
	}
	return *o.FieldValue
}

// GetFieldValueOk returns a tuple with the FieldValue field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetFieldValueOk() (*string, bool) {
	if o == nil || o.FieldValue == nil {
		return nil, false
	}
	return o.FieldValue, true
}

// HasFieldValue returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) HasFieldValue() bool {
	return o != nil && o.FieldValue != nil
}

// SetFieldValue gets a reference to the given string and assigns it to the FieldValue field.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetFieldValue(v string) {
	o.FieldValue = &v
}

// GetGates returns the Gates field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetGates() SecurityMonitoringRuleHealthFieldGates {
	if o == nil || o.Gates == nil {
		var ret SecurityMonitoringRuleHealthFieldGates
		return ret
	}
	return *o.Gates
}

// GetGatesOk returns a tuple with the Gates field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetGatesOk() (*SecurityMonitoringRuleHealthFieldGates, bool) {
	if o == nil || o.Gates == nil {
		return nil, false
	}
	return o.Gates, true
}

// HasGates returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) HasGates() bool {
	return o != nil && o.Gates != nil
}

// SetGates gets a reference to the given SecurityMonitoringRuleHealthFieldGates and assigns it to the Gates field.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetGates(v SecurityMonitoringRuleHealthFieldGates) {
	o.Gates = &v
}

// GetLogCount returns the LogCount field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetLogCount() int64 {
	if o == nil || o.LogCount == nil {
		var ret int64
		return ret
	}
	return *o.LogCount
}

// GetLogCountOk returns a tuple with the LogCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetLogCountOk() (*int64, bool) {
	if o == nil || o.LogCount == nil {
		return nil, false
	}
	return o.LogCount, true
}

// HasLogCount returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) HasLogCount() bool {
	return o != nil && o.LogCount != nil
}

// SetLogCount gets a reference to the given int64 and assigns it to the LogCount field.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetLogCount(v int64) {
	o.LogCount = &v
}

// GetLogCounts returns the LogCounts field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetLogCounts() []SecurityMonitoringRuleHealthLogCount {
	if o == nil || o.LogCounts == nil {
		var ret []SecurityMonitoringRuleHealthLogCount
		return ret
	}
	return o.LogCounts
}

// GetLogCountsOk returns a tuple with the LogCounts field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetLogCountsOk() (*[]SecurityMonitoringRuleHealthLogCount, bool) {
	if o == nil || o.LogCounts == nil {
		return nil, false
	}
	return &o.LogCounts, true
}

// HasLogCounts returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) HasLogCounts() bool {
	return o != nil && o.LogCounts != nil
}

// SetLogCounts gets a reference to the given []SecurityMonitoringRuleHealthLogCount and assigns it to the LogCounts field.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetLogCounts(v []SecurityMonitoringRuleHealthLogCount) {
	o.LogCounts = v
}

// GetPresenceRate returns the PresenceRate field value if set, zero value otherwise.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetPresenceRate() float64 {
	if o == nil || o.PresenceRate == nil {
		var ret float64
		return ret
	}
	return *o.PresenceRate
}

// GetPresenceRateOk returns a tuple with the PresenceRate field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetPresenceRateOk() (*float64, bool) {
	if o == nil || o.PresenceRate == nil {
		return nil, false
	}
	return o.PresenceRate, true
}

// HasPresenceRate returns a boolean if a field has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) HasPresenceRate() bool {
	return o != nil && o.PresenceRate != nil
}

// SetPresenceRate gets a reference to the given float64 and assigns it to the PresenceRate field.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetPresenceRate(v float64) {
	o.PresenceRate = &v
}

// GetPresenceRateChange returns the PresenceRateChange field value.
// If the value is explicit nil, the zero value for float64 will be returned.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetPresenceRateChange() float64 {
	if o == nil || o.PresenceRateChange.Get() == nil {
		var ret float64
		return ret
	}
	return *o.PresenceRateChange.Get()
}

// GetPresenceRateChangeOk returns a tuple with the PresenceRateChange field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetPresenceRateChangeOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return o.PresenceRateChange.Get(), o.PresenceRateChange.IsSet()
}

// SetPresenceRateChange sets field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetPresenceRateChange(v float64) {
	o.PresenceRateChange.Set(&v)
}

// GetScope returns the Scope field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetScope() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Scope
}

// GetScopeOk returns a tuple with the Scope field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetScopeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Scope, true
}

// SetScope sets field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetScope(v string) {
	o.Scope = v
}

// GetStatus returns the Status field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetStatus() SecurityMonitoringRuleHealthFieldPresenceStatus {
	if o == nil {
		var ret SecurityMonitoringRuleHealthFieldPresenceStatus
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldPresence) GetStatusOk() (*SecurityMonitoringRuleHealthFieldPresenceStatus, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SecurityMonitoringRuleHealthFieldPresence) SetStatus(v SecurityMonitoringRuleHealthFieldPresenceStatus) {
	o.Status = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHealthFieldPresence) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["fieldName"] = o.FieldName
	if o.FieldValue != nil {
		toSerialize["fieldValue"] = o.FieldValue
	}
	if o.Gates != nil {
		toSerialize["gates"] = o.Gates
	}
	if o.LogCount != nil {
		toSerialize["logCount"] = o.LogCount
	}
	if o.LogCounts != nil {
		toSerialize["logCounts"] = o.LogCounts
	}
	if o.PresenceRate != nil {
		toSerialize["presenceRate"] = o.PresenceRate
	}
	toSerialize["presenceRateChange"] = o.PresenceRateChange.Get()
	toSerialize["scope"] = o.Scope
	toSerialize["status"] = o.Status

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHealthFieldPresence) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		FieldName          *string                                          `json:"fieldName"`
		FieldValue         *string                                          `json:"fieldValue,omitempty"`
		Gates              *SecurityMonitoringRuleHealthFieldGates          `json:"gates,omitempty"`
		LogCount           *int64                                           `json:"logCount,omitempty"`
		LogCounts          []SecurityMonitoringRuleHealthLogCount           `json:"logCounts,omitempty"`
		PresenceRate       *float64                                         `json:"presenceRate,omitempty"`
		PresenceRateChange datadog.NullableFloat64                          `json:"presenceRateChange"`
		Scope              *string                                          `json:"scope"`
		Status             *SecurityMonitoringRuleHealthFieldPresenceStatus `json:"status"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FieldName == nil {
		return fmt.Errorf("required field fieldName missing")
	}
	if !all.PresenceRateChange.IsSet() {
		return fmt.Errorf("required field presenceRateChange missing")
	}
	if all.Scope == nil {
		return fmt.Errorf("required field scope missing")
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"fieldName", "fieldValue", "gates", "logCount", "logCounts", "presenceRate", "presenceRateChange", "scope", "status"})
	} else {
		return err
	}

	hasInvalidField := false
	o.FieldName = *all.FieldName
	o.FieldValue = all.FieldValue
	if all.Gates != nil && all.Gates.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Gates = all.Gates
	o.LogCount = all.LogCount
	o.LogCounts = all.LogCounts
	o.PresenceRate = all.PresenceRate
	o.PresenceRateChange = all.PresenceRateChange
	o.Scope = *all.Scope
	if !all.Status.IsValid() {
		hasInvalidField = true
	} else {
		o.Status = *all.Status
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
