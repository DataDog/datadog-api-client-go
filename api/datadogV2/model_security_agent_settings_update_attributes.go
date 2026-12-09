// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSettingsUpdateAttributes Attributes to partially update on Bits Security Analyst organization settings.
type SecurityAgentSettingsUpdateAttributes struct {
	// Enable or pause Bits Security Analyst investigations. Activation does not auto-enable rules; pausing is
	// non-destructive and preserves existing rule activations, filter query, and minimum severity.
	Activated *bool `json:"activated,omitempty"`
	// Minimum count of prior benign investigations before suggesting rule tuning (`>= 1`).
	BenignNoiseThreshold *int64 `json:"benign_noise_threshold,omitempty"`
	// Signal filter query limiting which signals Bits Security Analyst investigates.
	FilterQuery *string `json:"filter_query,omitempty"`
	// Signal grouping configuration for Bits Security Analyst investigations.
	GroupingSettings *SecurityAgentGroupingSettings `json:"grouping_settings,omitempty"`
	// Whether Bits Security Analyst runs in standalone mode.
	IsStandalone *bool `json:"is_standalone,omitempty"`
	// Minimum percentage of signals filtered before suggesting a rule tuning adjustment (`1` to `100`).
	MinFilteredPct *int32 `json:"min_filtered_pct,omitempty"`
	// Minimum Cloud SIEM signal severity investigated by Bits Security Analyst
	// (`0` = info, `1` = low, `2` = medium, `3` = high, `4` = critical).
	MinSeverity *int32 `json:"min_severity,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSettingsUpdateAttributes instantiates a new SecurityAgentSettingsUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSettingsUpdateAttributes() *SecurityAgentSettingsUpdateAttributes {
	this := SecurityAgentSettingsUpdateAttributes{}
	return &this
}

// NewSecurityAgentSettingsUpdateAttributesWithDefaults instantiates a new SecurityAgentSettingsUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSettingsUpdateAttributesWithDefaults() *SecurityAgentSettingsUpdateAttributes {
	this := SecurityAgentSettingsUpdateAttributes{}
	return &this
}

// GetActivated returns the Activated field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetActivated() bool {
	if o == nil || o.Activated == nil {
		var ret bool
		return ret
	}
	return *o.Activated
}

// GetActivatedOk returns a tuple with the Activated field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetActivatedOk() (*bool, bool) {
	if o == nil || o.Activated == nil {
		return nil, false
	}
	return o.Activated, true
}

// HasActivated returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasActivated() bool {
	return o != nil && o.Activated != nil
}

// SetActivated gets a reference to the given bool and assigns it to the Activated field.
func (o *SecurityAgentSettingsUpdateAttributes) SetActivated(v bool) {
	o.Activated = &v
}

// GetBenignNoiseThreshold returns the BenignNoiseThreshold field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetBenignNoiseThreshold() int64 {
	if o == nil || o.BenignNoiseThreshold == nil {
		var ret int64
		return ret
	}
	return *o.BenignNoiseThreshold
}

// GetBenignNoiseThresholdOk returns a tuple with the BenignNoiseThreshold field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetBenignNoiseThresholdOk() (*int64, bool) {
	if o == nil || o.BenignNoiseThreshold == nil {
		return nil, false
	}
	return o.BenignNoiseThreshold, true
}

// HasBenignNoiseThreshold returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasBenignNoiseThreshold() bool {
	return o != nil && o.BenignNoiseThreshold != nil
}

// SetBenignNoiseThreshold gets a reference to the given int64 and assigns it to the BenignNoiseThreshold field.
func (o *SecurityAgentSettingsUpdateAttributes) SetBenignNoiseThreshold(v int64) {
	o.BenignNoiseThreshold = &v
}

// GetFilterQuery returns the FilterQuery field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetFilterQuery() string {
	if o == nil || o.FilterQuery == nil {
		var ret string
		return ret
	}
	return *o.FilterQuery
}

// GetFilterQueryOk returns a tuple with the FilterQuery field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetFilterQueryOk() (*string, bool) {
	if o == nil || o.FilterQuery == nil {
		return nil, false
	}
	return o.FilterQuery, true
}

// HasFilterQuery returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasFilterQuery() bool {
	return o != nil && o.FilterQuery != nil
}

// SetFilterQuery gets a reference to the given string and assigns it to the FilterQuery field.
func (o *SecurityAgentSettingsUpdateAttributes) SetFilterQuery(v string) {
	o.FilterQuery = &v
}

// GetGroupingSettings returns the GroupingSettings field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetGroupingSettings() SecurityAgentGroupingSettings {
	if o == nil || o.GroupingSettings == nil {
		var ret SecurityAgentGroupingSettings
		return ret
	}
	return *o.GroupingSettings
}

// GetGroupingSettingsOk returns a tuple with the GroupingSettings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetGroupingSettingsOk() (*SecurityAgentGroupingSettings, bool) {
	if o == nil || o.GroupingSettings == nil {
		return nil, false
	}
	return o.GroupingSettings, true
}

// HasGroupingSettings returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasGroupingSettings() bool {
	return o != nil && o.GroupingSettings != nil
}

// SetGroupingSettings gets a reference to the given SecurityAgentGroupingSettings and assigns it to the GroupingSettings field.
func (o *SecurityAgentSettingsUpdateAttributes) SetGroupingSettings(v SecurityAgentGroupingSettings) {
	o.GroupingSettings = &v
}

// GetIsStandalone returns the IsStandalone field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetIsStandalone() bool {
	if o == nil || o.IsStandalone == nil {
		var ret bool
		return ret
	}
	return *o.IsStandalone
}

// GetIsStandaloneOk returns a tuple with the IsStandalone field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetIsStandaloneOk() (*bool, bool) {
	if o == nil || o.IsStandalone == nil {
		return nil, false
	}
	return o.IsStandalone, true
}

// HasIsStandalone returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasIsStandalone() bool {
	return o != nil && o.IsStandalone != nil
}

// SetIsStandalone gets a reference to the given bool and assigns it to the IsStandalone field.
func (o *SecurityAgentSettingsUpdateAttributes) SetIsStandalone(v bool) {
	o.IsStandalone = &v
}

// GetMinFilteredPct returns the MinFilteredPct field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinFilteredPct() int32 {
	if o == nil || o.MinFilteredPct == nil {
		var ret int32
		return ret
	}
	return *o.MinFilteredPct
}

// GetMinFilteredPctOk returns a tuple with the MinFilteredPct field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinFilteredPctOk() (*int32, bool) {
	if o == nil || o.MinFilteredPct == nil {
		return nil, false
	}
	return o.MinFilteredPct, true
}

// HasMinFilteredPct returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasMinFilteredPct() bool {
	return o != nil && o.MinFilteredPct != nil
}

// SetMinFilteredPct gets a reference to the given int32 and assigns it to the MinFilteredPct field.
func (o *SecurityAgentSettingsUpdateAttributes) SetMinFilteredPct(v int32) {
	o.MinFilteredPct = &v
}

// GetMinSeverity returns the MinSeverity field value if set, zero value otherwise.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinSeverity() int32 {
	if o == nil || o.MinSeverity == nil {
		var ret int32
		return ret
	}
	return *o.MinSeverity
}

// GetMinSeverityOk returns a tuple with the MinSeverity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsUpdateAttributes) GetMinSeverityOk() (*int32, bool) {
	if o == nil || o.MinSeverity == nil {
		return nil, false
	}
	return o.MinSeverity, true
}

// HasMinSeverity returns a boolean if a field has been set.
func (o *SecurityAgentSettingsUpdateAttributes) HasMinSeverity() bool {
	return o != nil && o.MinSeverity != nil
}

// SetMinSeverity gets a reference to the given int32 and assigns it to the MinSeverity field.
func (o *SecurityAgentSettingsUpdateAttributes) SetMinSeverity(v int32) {
	o.MinSeverity = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSettingsUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Activated != nil {
		toSerialize["activated"] = o.Activated
	}
	if o.BenignNoiseThreshold != nil {
		toSerialize["benign_noise_threshold"] = o.BenignNoiseThreshold
	}
	if o.FilterQuery != nil {
		toSerialize["filter_query"] = o.FilterQuery
	}
	if o.GroupingSettings != nil {
		toSerialize["grouping_settings"] = o.GroupingSettings
	}
	if o.IsStandalone != nil {
		toSerialize["is_standalone"] = o.IsStandalone
	}
	if o.MinFilteredPct != nil {
		toSerialize["min_filtered_pct"] = o.MinFilteredPct
	}
	if o.MinSeverity != nil {
		toSerialize["min_severity"] = o.MinSeverity
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSettingsUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Activated            *bool                          `json:"activated,omitempty"`
		BenignNoiseThreshold *int64                         `json:"benign_noise_threshold,omitempty"`
		FilterQuery          *string                        `json:"filter_query,omitempty"`
		GroupingSettings     *SecurityAgentGroupingSettings `json:"grouping_settings,omitempty"`
		IsStandalone         *bool                          `json:"is_standalone,omitempty"`
		MinFilteredPct       *int32                         `json:"min_filtered_pct,omitempty"`
		MinSeverity          *int32                         `json:"min_severity,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"activated", "benign_noise_threshold", "filter_query", "grouping_settings", "is_standalone", "min_filtered_pct", "min_severity"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Activated = all.Activated
	o.BenignNoiseThreshold = all.BenignNoiseThreshold
	o.FilterQuery = all.FilterQuery
	if all.GroupingSettings != nil && all.GroupingSettings.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.GroupingSettings = all.GroupingSettings
	o.IsStandalone = all.IsStandalone
	o.MinFilteredPct = all.MinFilteredPct
	o.MinSeverity = all.MinSeverity

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
