// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyScope The notification requirement. A responder satisfies it with at least one notification rule for `urgency` that uses `channel` and notifies within `max_delay_minutes`.
type ConfigurationPolicyScope struct {
	// The notification channel a responder must use to satisfy the configuration policy. `any` accepts every channel.
	Channel ConfigurationPolicyChannel `json:"channel"`
	// The maximum delay, in minutes, before the responder is notified. `0` requires an immediate notification.
	MaxDelayMinutes int64 `json:"max_delay_minutes"`
	// The page urgency the configuration policy applies to.
	Urgency ConfigurationPolicyUrgency `json:"urgency"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyScope instantiates a new ConfigurationPolicyScope object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyScope(channel ConfigurationPolicyChannel, maxDelayMinutes int64, urgency ConfigurationPolicyUrgency) *ConfigurationPolicyScope {
	this := ConfigurationPolicyScope{}
	this.Channel = channel
	this.MaxDelayMinutes = maxDelayMinutes
	this.Urgency = urgency
	return &this
}

// NewConfigurationPolicyScopeWithDefaults instantiates a new ConfigurationPolicyScope object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyScopeWithDefaults() *ConfigurationPolicyScope {
	this := ConfigurationPolicyScope{}
	return &this
}

// GetChannel returns the Channel field value.
func (o *ConfigurationPolicyScope) GetChannel() ConfigurationPolicyChannel {
	if o == nil {
		var ret ConfigurationPolicyChannel
		return ret
	}
	return o.Channel
}

// GetChannelOk returns a tuple with the Channel field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyScope) GetChannelOk() (*ConfigurationPolicyChannel, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Channel, true
}

// SetChannel sets field value.
func (o *ConfigurationPolicyScope) SetChannel(v ConfigurationPolicyChannel) {
	o.Channel = v
}

// GetMaxDelayMinutes returns the MaxDelayMinutes field value.
func (o *ConfigurationPolicyScope) GetMaxDelayMinutes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.MaxDelayMinutes
}

// GetMaxDelayMinutesOk returns a tuple with the MaxDelayMinutes field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyScope) GetMaxDelayMinutesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MaxDelayMinutes, true
}

// SetMaxDelayMinutes sets field value.
func (o *ConfigurationPolicyScope) SetMaxDelayMinutes(v int64) {
	o.MaxDelayMinutes = v
}

// GetUrgency returns the Urgency field value.
func (o *ConfigurationPolicyScope) GetUrgency() ConfigurationPolicyUrgency {
	if o == nil {
		var ret ConfigurationPolicyUrgency
		return ret
	}
	return o.Urgency
}

// GetUrgencyOk returns a tuple with the Urgency field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyScope) GetUrgencyOk() (*ConfigurationPolicyUrgency, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Urgency, true
}

// SetUrgency sets field value.
func (o *ConfigurationPolicyScope) SetUrgency(v ConfigurationPolicyUrgency) {
	o.Urgency = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyScope) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["channel"] = o.Channel
	toSerialize["max_delay_minutes"] = o.MaxDelayMinutes
	toSerialize["urgency"] = o.Urgency

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyScope) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Channel         *ConfigurationPolicyChannel `json:"channel"`
		MaxDelayMinutes *int64                      `json:"max_delay_minutes"`
		Urgency         *ConfigurationPolicyUrgency `json:"urgency"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Channel == nil {
		return fmt.Errorf("required field channel missing")
	}
	if all.MaxDelayMinutes == nil {
		return fmt.Errorf("required field max_delay_minutes missing")
	}
	if all.Urgency == nil {
		return fmt.Errorf("required field urgency missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"channel", "max_delay_minutes", "urgency"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Channel.IsValid() {
		hasInvalidField = true
	} else {
		o.Channel = *all.Channel
	}
	o.MaxDelayMinutes = *all.MaxDelayMinutes
	if !all.Urgency.IsValid() {
		hasInvalidField = true
	} else {
		o.Urgency = *all.Urgency
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
