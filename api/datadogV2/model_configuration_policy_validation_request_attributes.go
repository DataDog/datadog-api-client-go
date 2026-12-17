// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyValidationRequestAttributes The notification rule change to validate. Set `notification_rule` to validate a create, `notification_rule_id` and `notification_rule` to validate an update, or only `notification_rule_id` to validate a delete. At least one of the two is required.
type ConfigurationPolicyValidationRequestAttributes struct {
	// The notification rule being created or updated, using the fields of the notification rules API.
	NotificationRule *ConfigurationPolicyValidationNotificationRule `json:"notification_rule,omitempty"`
	// The ID of the caller's notification rule being updated or deleted.
	NotificationRuleId *string `json:"notification_rule_id,omitempty"`
	// The kind of requirement the configuration policy enforces. `notification_profile` checks responders' notification rules.
	PolicyType ConfigurationPolicyPolicyType `json:"policy_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyValidationRequestAttributes instantiates a new ConfigurationPolicyValidationRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyValidationRequestAttributes(policyType ConfigurationPolicyPolicyType) *ConfigurationPolicyValidationRequestAttributes {
	this := ConfigurationPolicyValidationRequestAttributes{}
	this.PolicyType = policyType
	return &this
}

// NewConfigurationPolicyValidationRequestAttributesWithDefaults instantiates a new ConfigurationPolicyValidationRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyValidationRequestAttributesWithDefaults() *ConfigurationPolicyValidationRequestAttributes {
	this := ConfigurationPolicyValidationRequestAttributes{}
	var policyType ConfigurationPolicyPolicyType = CONFIGURATIONPOLICYPOLICYTYPE_NOTIFICATION_PROFILE
	this.PolicyType = policyType
	return &this
}

// GetNotificationRule returns the NotificationRule field value if set, zero value otherwise.
func (o *ConfigurationPolicyValidationRequestAttributes) GetNotificationRule() ConfigurationPolicyValidationNotificationRule {
	if o == nil || o.NotificationRule == nil {
		var ret ConfigurationPolicyValidationNotificationRule
		return ret
	}
	return *o.NotificationRule
}

// GetNotificationRuleOk returns a tuple with the NotificationRule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationRequestAttributes) GetNotificationRuleOk() (*ConfigurationPolicyValidationNotificationRule, bool) {
	if o == nil || o.NotificationRule == nil {
		return nil, false
	}
	return o.NotificationRule, true
}

// HasNotificationRule returns a boolean if a field has been set.
func (o *ConfigurationPolicyValidationRequestAttributes) HasNotificationRule() bool {
	return o != nil && o.NotificationRule != nil
}

// SetNotificationRule gets a reference to the given ConfigurationPolicyValidationNotificationRule and assigns it to the NotificationRule field.
func (o *ConfigurationPolicyValidationRequestAttributes) SetNotificationRule(v ConfigurationPolicyValidationNotificationRule) {
	o.NotificationRule = &v
}

// GetNotificationRuleId returns the NotificationRuleId field value if set, zero value otherwise.
func (o *ConfigurationPolicyValidationRequestAttributes) GetNotificationRuleId() string {
	if o == nil || o.NotificationRuleId == nil {
		var ret string
		return ret
	}
	return *o.NotificationRuleId
}

// GetNotificationRuleIdOk returns a tuple with the NotificationRuleId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationRequestAttributes) GetNotificationRuleIdOk() (*string, bool) {
	if o == nil || o.NotificationRuleId == nil {
		return nil, false
	}
	return o.NotificationRuleId, true
}

// HasNotificationRuleId returns a boolean if a field has been set.
func (o *ConfigurationPolicyValidationRequestAttributes) HasNotificationRuleId() bool {
	return o != nil && o.NotificationRuleId != nil
}

// SetNotificationRuleId gets a reference to the given string and assigns it to the NotificationRuleId field.
func (o *ConfigurationPolicyValidationRequestAttributes) SetNotificationRuleId(v string) {
	o.NotificationRuleId = &v
}

// GetPolicyType returns the PolicyType field value.
func (o *ConfigurationPolicyValidationRequestAttributes) GetPolicyType() ConfigurationPolicyPolicyType {
	if o == nil {
		var ret ConfigurationPolicyPolicyType
		return ret
	}
	return o.PolicyType
}

// GetPolicyTypeOk returns a tuple with the PolicyType field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyValidationRequestAttributes) GetPolicyTypeOk() (*ConfigurationPolicyPolicyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PolicyType, true
}

// SetPolicyType sets field value.
func (o *ConfigurationPolicyValidationRequestAttributes) SetPolicyType(v ConfigurationPolicyPolicyType) {
	o.PolicyType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyValidationRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.NotificationRule != nil {
		toSerialize["notification_rule"] = o.NotificationRule
	}
	if o.NotificationRuleId != nil {
		toSerialize["notification_rule_id"] = o.NotificationRuleId
	}
	toSerialize["policy_type"] = o.PolicyType

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyValidationRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		NotificationRule   *ConfigurationPolicyValidationNotificationRule `json:"notification_rule,omitempty"`
		NotificationRuleId *string                                        `json:"notification_rule_id,omitempty"`
		PolicyType         *ConfigurationPolicyPolicyType                 `json:"policy_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.PolicyType == nil {
		return fmt.Errorf("required field policy_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"notification_rule", "notification_rule_id", "policy_type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.NotificationRule != nil && all.NotificationRule.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.NotificationRule = all.NotificationRule
	o.NotificationRuleId = all.NotificationRuleId
	if !all.PolicyType.IsValid() {
		hasInvalidField = true
	} else {
		o.PolicyType = *all.PolicyType
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
