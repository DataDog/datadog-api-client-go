// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityMonitoringRuleHealthFieldGates The drift gates evaluated on the field, each `true` when the gate fired. Only present when
// `includeFieldGates` is `true`.
type SecurityMonitoringRuleHealthFieldGates struct {
	// The field did not appear in any log of the period.
	AllZero bool `json:"allZero"`
	// The drift is explained by a day-of-week pattern.
	DowMisaligned bool `json:"dowMisaligned"`
	// The field's log volume drifted from its baseline.
	Drift bool `json:"drift"`
	// The field is too new to have a baseline.
	FieldTooNew bool `json:"fieldTooNew"`
	// The field has too little activity to detect drift.
	InsufficientActivity bool `json:"insufficientActivity"`
	// The field has no baseline to compare against.
	NoBaseline bool `json:"noBaseline"`
	// The whole scope's log volume drifted from its baseline.
	ScopeSelfDrift bool `json:"scopeSelfDrift"`
	// The scope is too new to have a baseline.
	ScopeSelfTooNew bool `json:"scopeSelfTooNew"`
	// The whole scope stopped receiving logs recently.
	ScopeZeroTrailing bool `json:"scopeZeroTrailing"`
	// The field stopped appearing in recent logs.
	TrailingSilence bool `json:"trailingSilence"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityMonitoringRuleHealthFieldGates instantiates a new SecurityMonitoringRuleHealthFieldGates object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityMonitoringRuleHealthFieldGates(allZero bool, dowMisaligned bool, drift bool, fieldTooNew bool, insufficientActivity bool, noBaseline bool, scopeSelfDrift bool, scopeSelfTooNew bool, scopeZeroTrailing bool, trailingSilence bool) *SecurityMonitoringRuleHealthFieldGates {
	this := SecurityMonitoringRuleHealthFieldGates{}
	this.AllZero = allZero
	this.DowMisaligned = dowMisaligned
	this.Drift = drift
	this.FieldTooNew = fieldTooNew
	this.InsufficientActivity = insufficientActivity
	this.NoBaseline = noBaseline
	this.ScopeSelfDrift = scopeSelfDrift
	this.ScopeSelfTooNew = scopeSelfTooNew
	this.ScopeZeroTrailing = scopeZeroTrailing
	this.TrailingSilence = trailingSilence
	return &this
}

// NewSecurityMonitoringRuleHealthFieldGatesWithDefaults instantiates a new SecurityMonitoringRuleHealthFieldGates object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityMonitoringRuleHealthFieldGatesWithDefaults() *SecurityMonitoringRuleHealthFieldGates {
	this := SecurityMonitoringRuleHealthFieldGates{}
	return &this
}

// GetAllZero returns the AllZero field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetAllZero() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.AllZero
}

// GetAllZeroOk returns a tuple with the AllZero field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetAllZeroOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AllZero, true
}

// SetAllZero sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetAllZero(v bool) {
	o.AllZero = v
}

// GetDowMisaligned returns the DowMisaligned field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetDowMisaligned() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.DowMisaligned
}

// GetDowMisalignedOk returns a tuple with the DowMisaligned field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetDowMisalignedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DowMisaligned, true
}

// SetDowMisaligned sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetDowMisaligned(v bool) {
	o.DowMisaligned = v
}

// GetDrift returns the Drift field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetDrift() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Drift
}

// GetDriftOk returns a tuple with the Drift field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetDriftOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Drift, true
}

// SetDrift sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetDrift(v bool) {
	o.Drift = v
}

// GetFieldTooNew returns the FieldTooNew field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetFieldTooNew() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.FieldTooNew
}

// GetFieldTooNewOk returns a tuple with the FieldTooNew field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetFieldTooNewOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FieldTooNew, true
}

// SetFieldTooNew sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetFieldTooNew(v bool) {
	o.FieldTooNew = v
}

// GetInsufficientActivity returns the InsufficientActivity field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetInsufficientActivity() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.InsufficientActivity
}

// GetInsufficientActivityOk returns a tuple with the InsufficientActivity field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetInsufficientActivityOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.InsufficientActivity, true
}

// SetInsufficientActivity sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetInsufficientActivity(v bool) {
	o.InsufficientActivity = v
}

// GetNoBaseline returns the NoBaseline field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetNoBaseline() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.NoBaseline
}

// GetNoBaselineOk returns a tuple with the NoBaseline field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetNoBaselineOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.NoBaseline, true
}

// SetNoBaseline sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetNoBaseline(v bool) {
	o.NoBaseline = v
}

// GetScopeSelfDrift returns the ScopeSelfDrift field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeSelfDrift() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ScopeSelfDrift
}

// GetScopeSelfDriftOk returns a tuple with the ScopeSelfDrift field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeSelfDriftOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScopeSelfDrift, true
}

// SetScopeSelfDrift sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetScopeSelfDrift(v bool) {
	o.ScopeSelfDrift = v
}

// GetScopeSelfTooNew returns the ScopeSelfTooNew field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeSelfTooNew() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ScopeSelfTooNew
}

// GetScopeSelfTooNewOk returns a tuple with the ScopeSelfTooNew field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeSelfTooNewOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScopeSelfTooNew, true
}

// SetScopeSelfTooNew sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetScopeSelfTooNew(v bool) {
	o.ScopeSelfTooNew = v
}

// GetScopeZeroTrailing returns the ScopeZeroTrailing field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeZeroTrailing() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.ScopeZeroTrailing
}

// GetScopeZeroTrailingOk returns a tuple with the ScopeZeroTrailing field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetScopeZeroTrailingOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScopeZeroTrailing, true
}

// SetScopeZeroTrailing sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetScopeZeroTrailing(v bool) {
	o.ScopeZeroTrailing = v
}

// GetTrailingSilence returns the TrailingSilence field value.
func (o *SecurityMonitoringRuleHealthFieldGates) GetTrailingSilence() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.TrailingSilence
}

// GetTrailingSilenceOk returns a tuple with the TrailingSilence field value
// and a boolean to check if the value has been set.
func (o *SecurityMonitoringRuleHealthFieldGates) GetTrailingSilenceOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TrailingSilence, true
}

// SetTrailingSilence sets field value.
func (o *SecurityMonitoringRuleHealthFieldGates) SetTrailingSilence(v bool) {
	o.TrailingSilence = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityMonitoringRuleHealthFieldGates) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["allZero"] = o.AllZero
	toSerialize["dowMisaligned"] = o.DowMisaligned
	toSerialize["drift"] = o.Drift
	toSerialize["fieldTooNew"] = o.FieldTooNew
	toSerialize["insufficientActivity"] = o.InsufficientActivity
	toSerialize["noBaseline"] = o.NoBaseline
	toSerialize["scopeSelfDrift"] = o.ScopeSelfDrift
	toSerialize["scopeSelfTooNew"] = o.ScopeSelfTooNew
	toSerialize["scopeZeroTrailing"] = o.ScopeZeroTrailing
	toSerialize["trailingSilence"] = o.TrailingSilence

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityMonitoringRuleHealthFieldGates) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AllZero              *bool `json:"allZero"`
		DowMisaligned        *bool `json:"dowMisaligned"`
		Drift                *bool `json:"drift"`
		FieldTooNew          *bool `json:"fieldTooNew"`
		InsufficientActivity *bool `json:"insufficientActivity"`
		NoBaseline           *bool `json:"noBaseline"`
		ScopeSelfDrift       *bool `json:"scopeSelfDrift"`
		ScopeSelfTooNew      *bool `json:"scopeSelfTooNew"`
		ScopeZeroTrailing    *bool `json:"scopeZeroTrailing"`
		TrailingSilence      *bool `json:"trailingSilence"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AllZero == nil {
		return fmt.Errorf("required field allZero missing")
	}
	if all.DowMisaligned == nil {
		return fmt.Errorf("required field dowMisaligned missing")
	}
	if all.Drift == nil {
		return fmt.Errorf("required field drift missing")
	}
	if all.FieldTooNew == nil {
		return fmt.Errorf("required field fieldTooNew missing")
	}
	if all.InsufficientActivity == nil {
		return fmt.Errorf("required field insufficientActivity missing")
	}
	if all.NoBaseline == nil {
		return fmt.Errorf("required field noBaseline missing")
	}
	if all.ScopeSelfDrift == nil {
		return fmt.Errorf("required field scopeSelfDrift missing")
	}
	if all.ScopeSelfTooNew == nil {
		return fmt.Errorf("required field scopeSelfTooNew missing")
	}
	if all.ScopeZeroTrailing == nil {
		return fmt.Errorf("required field scopeZeroTrailing missing")
	}
	if all.TrailingSilence == nil {
		return fmt.Errorf("required field trailingSilence missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"allZero", "dowMisaligned", "drift", "fieldTooNew", "insufficientActivity", "noBaseline", "scopeSelfDrift", "scopeSelfTooNew", "scopeZeroTrailing", "trailingSilence"})
	} else {
		return err
	}
	o.AllZero = *all.AllZero
	o.DowMisaligned = *all.DowMisaligned
	o.Drift = *all.Drift
	o.FieldTooNew = *all.FieldTooNew
	o.InsufficientActivity = *all.InsufficientActivity
	o.NoBaseline = *all.NoBaseline
	o.ScopeSelfDrift = *all.ScopeSelfDrift
	o.ScopeSelfTooNew = *all.ScopeSelfTooNew
	o.ScopeZeroTrailing = *all.ScopeZeroTrailing
	o.TrailingSilence = *all.TrailingSilence

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
