// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationNotificationRule The notification rule being created or updated, using the fields of the notification rules API.
type ConfigurationPolicyValidationNotificationRule struct {
	// Specifies the category a notification rule will apply to
	Category OnCallNotificationRuleCategory `json:"category"`
	// The channel type of the notification rule being validated.
	ChannelType ConfigurationPolicyValidationChannelType `json:"channel_type"`
	// Minutes before the notification is sent.
	DelayMinutes int64 `json:"delay_minutes"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyValidationNotificationRule instantiates a new ConfigurationPolicyValidationNotificationRule object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyValidationNotificationRule(category OnCallNotificationRuleCategory, channelType ConfigurationPolicyValidationChannelType, delayMinutes int64) *ConfigurationPolicyValidationNotificationRule {
	this := ConfigurationPolicyValidationNotificationRule{}
	this.Category = category
	this.ChannelType = channelType
	this.DelayMinutes = delayMinutes
	return &this
}

// NewConfigurationPolicyValidationNotificationRuleWithDefaults instantiates a new ConfigurationPolicyValidationNotificationRule object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyValidationNotificationRuleWithDefaults() *ConfigurationPolicyValidationNotificationRule {
	this := ConfigurationPolicyValidationNotificationRule{}
	var category OnCallNotificationRuleCategory = ONCALLNOTIFICATIONRULECATEGORY_HIGH_URGENCY
	this.Category = category
	return &this
}

// GetCategory returns the Category field value.
func (o *ConfigurationPolicyValidationNotificationRule) GetCategory() OnCallNotificationRuleCategory {
	if o == nil {
		var ret OnCallNotificationRuleCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationNotificationRule) GetCategoryOk() (*OnCallNotificationRuleCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *ConfigurationPolicyValidationNotificationRule) SetCategory(v OnCallNotificationRuleCategory) {
	o.Category = v
}

// GetChannelType returns the ChannelType field value.
func (o *ConfigurationPolicyValidationNotificationRule) GetChannelType() ConfigurationPolicyValidationChannelType {
	if o == nil {
		var ret ConfigurationPolicyValidationChannelType
		return ret
	}
	return o.ChannelType
}

// GetChannelTypeOk returns a tuple with the ChannelType field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationNotificationRule) GetChannelTypeOk() (*ConfigurationPolicyValidationChannelType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ChannelType, true
}

// SetChannelType sets field value.
func (o *ConfigurationPolicyValidationNotificationRule) SetChannelType(v ConfigurationPolicyValidationChannelType) {
	o.ChannelType = v
}

// GetDelayMinutes returns the DelayMinutes field value.
func (o *ConfigurationPolicyValidationNotificationRule) GetDelayMinutes() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.DelayMinutes
}

// GetDelayMinutesOk returns a tuple with the DelayMinutes field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationNotificationRule) GetDelayMinutesOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DelayMinutes, true
}

// SetDelayMinutes sets field value.
func (o *ConfigurationPolicyValidationNotificationRule) SetDelayMinutes(v int64) {
	o.DelayMinutes = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyValidationNotificationRule) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["channel_type"] = o.ChannelType
	toSerialize["delay_minutes"] = o.DelayMinutes

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyValidationNotificationRule) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category     *OnCallNotificationRuleCategory           `json:"category"`
		ChannelType  *ConfigurationPolicyValidationChannelType `json:"channel_type"`
		DelayMinutes *int64                                    `json:"delay_minutes"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.ChannelType == nil {
		return fmt.Errorf("required field channel_type missing")
	}
	if all.DelayMinutes == nil {
		return fmt.Errorf("required field delay_minutes missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "channel_type", "delay_minutes"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = *all.Category
	}
	if !all.ChannelType.IsValid() {
		hasInvalidField = true
	} else {
		o.ChannelType = *all.ChannelType
	}
	o.DelayMinutes = *all.DelayMinutes

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
