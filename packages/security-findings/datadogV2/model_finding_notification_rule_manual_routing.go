// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleManualRouting Manual routing: notifications are sent to the configured targets.
type FindingNotificationRuleManualRouting struct {
	// The routing mode for the notification rule: `manual` sends notifications to the configured targets, `dynamic` sends them to the team attached to the finding.
	Mode FindingNotificationRuleRoutingMode `json:"mode"`
	// The targets to notify when the routing mode is `manual`. Target types include email addresses, Slack channels, and PagerDuty services. Targets that rely on an integration only receive notifications when it is set up. Case, incident, Jira, and Linear targets are not supported; to create tickets automatically, use `CreateSecurityFindingsAutomationTicketCreationRule`. Workflow targets are not allowed when the aggregation window is not `0`. Webhook targets are not available to organizations with HIPAA security restrictions enabled: the request returns 403. Datadog can lift the restriction on request. Required when the mode is `manual`, not allowed when the mode is `dynamic`.
	Targets []string `json:"targets"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewFindingNotificationRuleManualRouting instantiates a new FindingNotificationRuleManualRouting object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFindingNotificationRuleManualRouting(mode FindingNotificationRuleRoutingMode, targets []string) *FindingNotificationRuleManualRouting {
	this := FindingNotificationRuleManualRouting{}
	this.Mode = mode
	this.Targets = targets
	return &this
}

// NewFindingNotificationRuleManualRoutingWithDefaults instantiates a new FindingNotificationRuleManualRouting object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFindingNotificationRuleManualRoutingWithDefaults() *FindingNotificationRuleManualRouting {
	this := FindingNotificationRuleManualRouting{}
	return &this
}

// GetMode returns the Mode field value.
func (o *FindingNotificationRuleManualRouting) GetMode() FindingNotificationRuleRoutingMode {
	if o == nil {
		var ret FindingNotificationRuleRoutingMode
		return ret
	}
	return o.Mode
}

// GetModeOk returns a tuple with the Mode field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleManualRouting) GetModeOk() (*FindingNotificationRuleRoutingMode, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Mode, true
}

// SetMode sets field value.
func (o *FindingNotificationRuleManualRouting) SetMode(v FindingNotificationRuleRoutingMode) {
	o.Mode = v
}

// GetTargets returns the Targets field value.
func (o *FindingNotificationRuleManualRouting) GetTargets() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleManualRouting) GetTargetsOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Targets, true
}

// SetTargets sets field value.
func (o *FindingNotificationRuleManualRouting) SetTargets(v []string) {
	o.Targets = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FindingNotificationRuleManualRouting) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["mode"] = o.Mode
	toSerialize["targets"] = o.Targets
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FindingNotificationRuleManualRouting) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Mode    *FindingNotificationRuleRoutingMode `json:"mode"`
		Targets *[]string                           `json:"targets"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Mode == nil {
		return fmt.Errorf("required field mode missing")
	}
	if all.Targets == nil {
		return fmt.Errorf("required field targets missing")
	}

	hasInvalidField := false
	if !all.Mode.IsValid() {
		hasInvalidField = true
	} else {
		o.Mode = *all.Mode
	}
	o.Targets = *all.Targets

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
