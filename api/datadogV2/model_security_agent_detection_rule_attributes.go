// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentDetectionRuleAttributes A detection rule's Bits Security Analyst setting.
type SecurityAgentDetectionRuleAttributes struct {
	// Whether Bits Security Analyst can investigate the rule's signals. Only an eligible rule can be turned
	// on. Eligibility can change, for example when the rule is disabled.
	Eligible bool `json:"eligible"`
	// Whether Bits Security Analyst is turned on for the rule, as its toggle in the settings shows: `false`
	// when the toggle was never set. A rule whose toggle was never set can still be investigated. Send
	// `false` to make sure it is not.
	// Turning Bits Security Analyst off for the organization turns every rule off. Turning it on turns on
	// most eligible rules of medium severity or higher; list the rules to see which ones are on.
	Enabled bool `json:"enabled"`
	// The name of the detection rule.
	Name string `json:"name"`
	// The rule's distinct severities, highest first. Known values: `critical`, `high`, `medium`, `low`,
	// `info`.
	Severities []string `json:"severities"`
	// The log sources the rule's metadata names. Empty when it names none.
	Sources []string `json:"sources"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentDetectionRuleAttributes instantiates a new SecurityAgentDetectionRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentDetectionRuleAttributes(eligible bool, enabled bool, name string, severities []string, sources []string) *SecurityAgentDetectionRuleAttributes {
	this := SecurityAgentDetectionRuleAttributes{}
	this.Eligible = eligible
	this.Enabled = enabled
	this.Name = name
	this.Severities = severities
	this.Sources = sources
	return &this
}

// NewSecurityAgentDetectionRuleAttributesWithDefaults instantiates a new SecurityAgentDetectionRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentDetectionRuleAttributesWithDefaults() *SecurityAgentDetectionRuleAttributes {
	this := SecurityAgentDetectionRuleAttributes{}
	return &this
}

// GetEligible returns the Eligible field value.
func (o *SecurityAgentDetectionRuleAttributes) GetEligible() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Eligible
}

// GetEligibleOk returns a tuple with the Eligible field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleAttributes) GetEligibleOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Eligible, true
}

// SetEligible sets field value.
func (o *SecurityAgentDetectionRuleAttributes) SetEligible(v bool) {
	o.Eligible = v
}

// GetEnabled returns the Enabled field value.
func (o *SecurityAgentDetectionRuleAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *SecurityAgentDetectionRuleAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetName returns the Name field value.
func (o *SecurityAgentDetectionRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SecurityAgentDetectionRuleAttributes) SetName(v string) {
	o.Name = v
}

// GetSeverities returns the Severities field value.
func (o *SecurityAgentDetectionRuleAttributes) GetSeverities() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Severities
}

// GetSeveritiesOk returns a tuple with the Severities field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleAttributes) GetSeveritiesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Severities, true
}

// SetSeverities sets field value.
func (o *SecurityAgentDetectionRuleAttributes) SetSeverities(v []string) {
	o.Severities = v
}

// GetSources returns the Sources field value.
func (o *SecurityAgentDetectionRuleAttributes) GetSources() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Sources
}

// GetSourcesOk returns a tuple with the Sources field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentDetectionRuleAttributes) GetSourcesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Sources, true
}

// SetSources sets field value.
func (o *SecurityAgentDetectionRuleAttributes) SetSources(v []string) {
	o.Sources = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentDetectionRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["eligible"] = o.Eligible
	toSerialize["enabled"] = o.Enabled
	toSerialize["name"] = o.Name
	toSerialize["severities"] = o.Severities
	toSerialize["sources"] = o.Sources

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentDetectionRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Eligible   *bool     `json:"eligible"`
		Enabled    *bool     `json:"enabled"`
		Name       *string   `json:"name"`
		Severities *[]string `json:"severities"`
		Sources    *[]string `json:"sources"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Eligible == nil {
		return fmt.Errorf("required field eligible missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Severities == nil {
		return fmt.Errorf("required field severities missing")
	}
	if all.Sources == nil {
		return fmt.Errorf("required field sources missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"eligible", "enabled", "name", "severities", "sources"})
	} else {
		return err
	}
	o.Eligible = *all.Eligible
	o.Enabled = *all.Enabled
	o.Name = *all.Name
	o.Severities = *all.Severities
	o.Sources = *all.Sources

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
