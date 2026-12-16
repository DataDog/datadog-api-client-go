// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// MonitorNotificationRuleDynamicRecipients Use dynamic recipients to route notifications to the owners of the team or service
// tagged on the monitor alert, instead of a fixed list of recipients.
// Cannot be used with `recipients` or `conditional_recipients`, or with an enabled `bundle_config`.
type MonitorNotificationRuleDynamicRecipients struct {
	// The notification channel types to route to. When omitted, notifications are routed to all channel types,
	// including channel types set up later, and the response lists every channel type.
	// Each channel type added to a rule must already be set up for the organization.
	ChannelTypes []MonitorNotificationRuleDynamicRecipientsChannelType `json:"channel_types,omitempty"`
	// A list of recipients to notify. Uses the same format as the monitor `message` field. Must not start with an '@'. Cannot be used with `conditional_recipients` or `dynamic_recipients`.
	FallbackRecipients []string `json:"fallback_recipients"`
	// How owners are resolved: `team` routes to the teams in the alert's `team` tag,
	// and `service` routes to the owners of the service in the alert's `service` tag.
	Type MonitorNotificationRuleDynamicRecipientsType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewMonitorNotificationRuleDynamicRecipients instantiates a new MonitorNotificationRuleDynamicRecipients object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewMonitorNotificationRuleDynamicRecipients(fallbackRecipients []string, typeVar MonitorNotificationRuleDynamicRecipientsType) *MonitorNotificationRuleDynamicRecipients {
	this := MonitorNotificationRuleDynamicRecipients{}
	this.FallbackRecipients = fallbackRecipients
	this.Type = typeVar
	return &this
}

// NewMonitorNotificationRuleDynamicRecipientsWithDefaults instantiates a new MonitorNotificationRuleDynamicRecipients object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewMonitorNotificationRuleDynamicRecipientsWithDefaults() *MonitorNotificationRuleDynamicRecipients {
	this := MonitorNotificationRuleDynamicRecipients{}
	return &this
}

// GetChannelTypes returns the ChannelTypes field value if set, zero value otherwise.
func (o *MonitorNotificationRuleDynamicRecipients) GetChannelTypes() []MonitorNotificationRuleDynamicRecipientsChannelType {
	if o == nil || o.ChannelTypes == nil {
		var ret []MonitorNotificationRuleDynamicRecipientsChannelType
		return ret
	}
	return o.ChannelTypes
}

// GetChannelTypesOk returns a tuple with the ChannelTypes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *MonitorNotificationRuleDynamicRecipients) GetChannelTypesOk() (*[]MonitorNotificationRuleDynamicRecipientsChannelType, bool) {
	if o == nil || o.ChannelTypes == nil {
		return nil, false
	}
	return &o.ChannelTypes, true
}

// HasChannelTypes returns a boolean if a field has been set.
func (o *MonitorNotificationRuleDynamicRecipients) HasChannelTypes() bool {
	return o != nil && o.ChannelTypes != nil
}

// SetChannelTypes gets a reference to the given []MonitorNotificationRuleDynamicRecipientsChannelType and assigns it to the ChannelTypes field.
func (o *MonitorNotificationRuleDynamicRecipients) SetChannelTypes(v []MonitorNotificationRuleDynamicRecipientsChannelType) {
	o.ChannelTypes = v
}

// GetFallbackRecipients returns the FallbackRecipients field value.
func (o *MonitorNotificationRuleDynamicRecipients) GetFallbackRecipients() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.FallbackRecipients
}

// GetFallbackRecipientsOk returns a tuple with the FallbackRecipients field value
// and a boolean to check if the value has been set.
func (o *MonitorNotificationRuleDynamicRecipients) GetFallbackRecipientsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.FallbackRecipients, true
}

// SetFallbackRecipients sets field value.
func (o *MonitorNotificationRuleDynamicRecipients) SetFallbackRecipients(v []string) {
	o.FallbackRecipients = v
}

// GetType returns the Type field value.
func (o *MonitorNotificationRuleDynamicRecipients) GetType() MonitorNotificationRuleDynamicRecipientsType {
	if o == nil {
		var ret MonitorNotificationRuleDynamicRecipientsType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *MonitorNotificationRuleDynamicRecipients) GetTypeOk() (*MonitorNotificationRuleDynamicRecipientsType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *MonitorNotificationRuleDynamicRecipients) SetType(v MonitorNotificationRuleDynamicRecipientsType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o MonitorNotificationRuleDynamicRecipients) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ChannelTypes != nil {
		toSerialize["channel_types"] = o.ChannelTypes
	}
	toSerialize["fallback_recipients"] = o.FallbackRecipients
	toSerialize["type"] = o.Type
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *MonitorNotificationRuleDynamicRecipients) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ChannelTypes       []MonitorNotificationRuleDynamicRecipientsChannelType `json:"channel_types,omitempty"`
		FallbackRecipients *[]string                                             `json:"fallback_recipients"`
		Type               *MonitorNotificationRuleDynamicRecipientsType         `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.FallbackRecipients == nil {
		return fmt.Errorf("required field fallback_recipients missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}

	hasInvalidField := false
	o.ChannelTypes = all.ChannelTypes
	o.FallbackRecipients = *all.FallbackRecipients
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
