// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentSettingsAttributes Organization settings for Bits Security Analyst.
type SecurityAgentSettingsAttributes struct {
	// Whether Bits Security Analyst investigations are enabled for the organization.
	Activated bool `json:"activated"`
	// Minimum count of prior benign investigations before suggesting rule tuning (`>= 1`).
	BenignNoiseThreshold int64 `json:"benign_noise_threshold"`
	// Optional signal filter query limiting which signals Bits Security Analyst investigates.
	FilterQuery string `json:"filter_query"`
	// Signal grouping configuration for Bits Security Analyst investigations.
	GroupingSettings SecurityAgentGroupingSettings `json:"grouping_settings"`
	// Whether Bits Security Analyst runs in standalone mode.
	IsStandalone bool `json:"is_standalone"`
	// Minimum percentage of signals filtered before suggesting a rule tuning adjustment (`1` to `100`).
	MinFilteredPct int32 `json:"min_filtered_pct"`
	// Minimum Cloud SIEM signal severity investigated by Bits Security Analyst
	// (`0` = info, `1` = low, `2` = medium, `3` = high, `4` = critical).
	MinSeverity int32 `json:"min_severity"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentSettingsAttributes instantiates a new SecurityAgentSettingsAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentSettingsAttributes(activated bool, benignNoiseThreshold int64, filterQuery string, groupingSettings SecurityAgentGroupingSettings, isStandalone bool, minFilteredPct int32, minSeverity int32) *SecurityAgentSettingsAttributes {
	this := SecurityAgentSettingsAttributes{}
	this.Activated = activated
	this.BenignNoiseThreshold = benignNoiseThreshold
	this.FilterQuery = filterQuery
	this.GroupingSettings = groupingSettings
	this.IsStandalone = isStandalone
	this.MinFilteredPct = minFilteredPct
	this.MinSeverity = minSeverity
	return &this
}

// NewSecurityAgentSettingsAttributesWithDefaults instantiates a new SecurityAgentSettingsAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentSettingsAttributesWithDefaults() *SecurityAgentSettingsAttributes {
	this := SecurityAgentSettingsAttributes{}
	return &this
}

// GetActivated returns the Activated field value.
func (o *SecurityAgentSettingsAttributes) GetActivated() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Activated
}

// GetActivatedOk returns a tuple with the Activated field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetActivatedOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Activated, true
}

// SetActivated sets field value.
func (o *SecurityAgentSettingsAttributes) SetActivated(v bool) {
	o.Activated = v
}

// GetBenignNoiseThreshold returns the BenignNoiseThreshold field value.
func (o *SecurityAgentSettingsAttributes) GetBenignNoiseThreshold() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.BenignNoiseThreshold
}

// GetBenignNoiseThresholdOk returns a tuple with the BenignNoiseThreshold field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetBenignNoiseThresholdOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.BenignNoiseThreshold, true
}

// SetBenignNoiseThreshold sets field value.
func (o *SecurityAgentSettingsAttributes) SetBenignNoiseThreshold(v int64) {
	o.BenignNoiseThreshold = v
}

// GetFilterQuery returns the FilterQuery field value.
func (o *SecurityAgentSettingsAttributes) GetFilterQuery() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.FilterQuery
}

// GetFilterQueryOk returns a tuple with the FilterQuery field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetFilterQueryOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FilterQuery, true
}

// SetFilterQuery sets field value.
func (o *SecurityAgentSettingsAttributes) SetFilterQuery(v string) {
	o.FilterQuery = v
}

// GetGroupingSettings returns the GroupingSettings field value.
func (o *SecurityAgentSettingsAttributes) GetGroupingSettings() SecurityAgentGroupingSettings {
	if o == nil {
		var ret SecurityAgentGroupingSettings
		return ret
	}
	return o.GroupingSettings
}

// GetGroupingSettingsOk returns a tuple with the GroupingSettings field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetGroupingSettingsOk() (*SecurityAgentGroupingSettings, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupingSettings, true
}

// SetGroupingSettings sets field value.
func (o *SecurityAgentSettingsAttributes) SetGroupingSettings(v SecurityAgentGroupingSettings) {
	o.GroupingSettings = v
}

// GetIsStandalone returns the IsStandalone field value.
func (o *SecurityAgentSettingsAttributes) GetIsStandalone() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsStandalone
}

// GetIsStandaloneOk returns a tuple with the IsStandalone field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetIsStandaloneOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsStandalone, true
}

// SetIsStandalone sets field value.
func (o *SecurityAgentSettingsAttributes) SetIsStandalone(v bool) {
	o.IsStandalone = v
}

// GetMinFilteredPct returns the MinFilteredPct field value.
func (o *SecurityAgentSettingsAttributes) GetMinFilteredPct() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.MinFilteredPct
}

// GetMinFilteredPctOk returns a tuple with the MinFilteredPct field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetMinFilteredPctOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MinFilteredPct, true
}

// SetMinFilteredPct sets field value.
func (o *SecurityAgentSettingsAttributes) SetMinFilteredPct(v int32) {
	o.MinFilteredPct = v
}

// GetMinSeverity returns the MinSeverity field value.
func (o *SecurityAgentSettingsAttributes) GetMinSeverity() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.MinSeverity
}

// GetMinSeverityOk returns a tuple with the MinSeverity field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentSettingsAttributes) GetMinSeverityOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MinSeverity, true
}

// SetMinSeverity sets field value.
func (o *SecurityAgentSettingsAttributes) SetMinSeverity(v int32) {
	o.MinSeverity = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentSettingsAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["activated"] = o.Activated
	toSerialize["benign_noise_threshold"] = o.BenignNoiseThreshold
	toSerialize["filter_query"] = o.FilterQuery
	toSerialize["grouping_settings"] = o.GroupingSettings
	toSerialize["is_standalone"] = o.IsStandalone
	toSerialize["min_filtered_pct"] = o.MinFilteredPct
	toSerialize["min_severity"] = o.MinSeverity

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentSettingsAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Activated            *bool                          `json:"activated"`
		BenignNoiseThreshold *int64                         `json:"benign_noise_threshold"`
		FilterQuery          *string                        `json:"filter_query"`
		GroupingSettings     *SecurityAgentGroupingSettings `json:"grouping_settings"`
		IsStandalone         *bool                          `json:"is_standalone"`
		MinFilteredPct       *int32                         `json:"min_filtered_pct"`
		MinSeverity          *int32                         `json:"min_severity"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Activated == nil {
		return fmt.Errorf("required field activated missing")
	}
	if all.BenignNoiseThreshold == nil {
		return fmt.Errorf("required field benign_noise_threshold missing")
	}
	if all.FilterQuery == nil {
		return fmt.Errorf("required field filter_query missing")
	}
	if all.GroupingSettings == nil {
		return fmt.Errorf("required field grouping_settings missing")
	}
	if all.IsStandalone == nil {
		return fmt.Errorf("required field is_standalone missing")
	}
	if all.MinFilteredPct == nil {
		return fmt.Errorf("required field min_filtered_pct missing")
	}
	if all.MinSeverity == nil {
		return fmt.Errorf("required field min_severity missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"activated", "benign_noise_threshold", "filter_query", "grouping_settings", "is_standalone", "min_filtered_pct", "min_severity"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Activated = *all.Activated
	o.BenignNoiseThreshold = *all.BenignNoiseThreshold
	o.FilterQuery = *all.FilterQuery
	if all.GroupingSettings.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.GroupingSettings = *all.GroupingSettings
	o.IsStandalone = *all.IsStandalone
	o.MinFilteredPct = *all.MinFilteredPct
	o.MinSeverity = *all.MinSeverity

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
