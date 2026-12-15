// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleDynamicRouting Dynamic routing: notifications are sent to the Slack or Microsoft Teams channel of the team attached to the finding through its `team` tag; the team's other targets are not used. When the finding has no single `team` tag, or the team has no such channel, the fallback target is notified instead. See [Dynamic routing](https://docs.datadoghq.com/security/notifications/rules/#dynamic-routing) for how teams configure their channels. The aggregation window must be `0` with dynamic routing.
type FindingNotificationRuleDynamicRouting struct {
	// The target notified when the finding cannot be routed to a team. It accepts the same target types as `targets`. Case, incident, Jira, and Linear targets are not supported. Webhook targets are not available to organizations with HIPAA security restrictions enabled: the request returns 403. Datadog can lift the restriction on request.
	Fallback string `json:"fallback"`
	// The routing mode for the notification rule: `manual` sends notifications to the configured targets, `dynamic` sends them to the team attached to the finding.
	Mode FindingNotificationRuleRoutingMode `json:"mode"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFindingNotificationRuleDynamicRouting instantiates a new FindingNotificationRuleDynamicRouting object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFindingNotificationRuleDynamicRouting(fallback string, mode FindingNotificationRuleRoutingMode) *FindingNotificationRuleDynamicRouting {
	this := FindingNotificationRuleDynamicRouting{}
	this.Fallback = fallback
	this.Mode = mode
	return &this
}

// NewFindingNotificationRuleDynamicRoutingWithDefaults instantiates a new FindingNotificationRuleDynamicRouting object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFindingNotificationRuleDynamicRoutingWithDefaults() *FindingNotificationRuleDynamicRouting {
	this := FindingNotificationRuleDynamicRouting{}
	return &this
}

// GetFallback returns the Fallback field value.
func (o *FindingNotificationRuleDynamicRouting) GetFallback() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Fallback
}

// GetFallbackOk returns a tuple with the Fallback field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleDynamicRouting) GetFallbackOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Fallback, true
}

// SetFallback sets field value.
func (o *FindingNotificationRuleDynamicRouting) SetFallback(v string) {
	o.Fallback = v
}

// GetMode returns the Mode field value.
func (o *FindingNotificationRuleDynamicRouting) GetMode() FindingNotificationRuleRoutingMode {
	if o == nil {
		var ret FindingNotificationRuleRoutingMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleDynamicRouting) GetModeOk() (*FindingNotificationRuleRoutingMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *FindingNotificationRuleDynamicRouting) SetMode(v FindingNotificationRuleRoutingMode) {
	o.Mode = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FindingNotificationRuleDynamicRouting) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["fallback"] = o.Fallback
	toSerialize["mode"] = o.Mode
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FindingNotificationRuleDynamicRouting) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Fallback *string                             `json:"fallback"`
		Mode     *FindingNotificationRuleRoutingMode `json:"mode"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Fallback == nil {
		return fmt.Errorf("required field fallback missing")
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}

	hasInvalidField := false
	o.Fallback = *all.Fallback
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
