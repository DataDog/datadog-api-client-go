// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// UpdateFindingNotificationRuleAttributes The attributes of the notification rule update request. The update replaces all the attributes of the rule, so all of them are required.
type UpdateFindingNotificationRuleAttributes struct {
	// How the rule groups notifications. When the window is not `0`, all new findings within the window are sent as one notification.
	Aggregation FindingNotificationRuleAggregation `json:"aggregation"`
	// Whether the notification rule is enabled. When `false`, the rule doesn't generate notifications.
	Enabled bool `json:"enabled"`
	// The name of the notification rule.
	Name string `json:"name"`
	// The routing configuration for the notification rule: either manual routing with the targets to notify, or dynamic routing with a fallback target.
	Routing FindingNotificationRuleRouting `json:"routing"`
	// The findings the rule sends notifications for, by finding types and an optional search query.
	Rule FindingNotificationRuleScope `json:"rule"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewUpdateFindingNotificationRuleAttributes instantiates a new UpdateFindingNotificationRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUpdateFindingNotificationRuleAttributes(aggregation FindingNotificationRuleAggregation, enabled bool, name string, routing FindingNotificationRuleRouting, rule FindingNotificationRuleScope) *UpdateFindingNotificationRuleAttributes {
	this := UpdateFindingNotificationRuleAttributes{}
	this.Aggregation = aggregation
	this.Enabled = enabled
	this.Name = name
	this.Routing = routing
	this.Rule = rule
	return &this
}

// NewUpdateFindingNotificationRuleAttributesWithDefaults instantiates a new UpdateFindingNotificationRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUpdateFindingNotificationRuleAttributesWithDefaults() *UpdateFindingNotificationRuleAttributes {
	this := UpdateFindingNotificationRuleAttributes{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *UpdateFindingNotificationRuleAttributes) GetAggregation() FindingNotificationRuleAggregation {
	if o == nil {
		var ret FindingNotificationRuleAggregation
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *UpdateFindingNotificationRuleAttributes) GetAggregationOk() (*FindingNotificationRuleAggregation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *UpdateFindingNotificationRuleAttributes) SetAggregation(v FindingNotificationRuleAggregation) {
	o.Aggregation = v
}

// GetEnabled returns the Enabled field value.
func (o *UpdateFindingNotificationRuleAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *UpdateFindingNotificationRuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *UpdateFindingNotificationRuleAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetName returns the Name field value.
func (o *UpdateFindingNotificationRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *UpdateFindingNotificationRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *UpdateFindingNotificationRuleAttributes) SetName(v string) {
	o.Name = v
}

// GetRouting returns the Routing field value.
func (o *UpdateFindingNotificationRuleAttributes) GetRouting() FindingNotificationRuleRouting {
	if o == nil {
		var ret FindingNotificationRuleRouting
		return ret
	}
	return o.Routing
}

// GetRoutingOk returns a tuple with the Routing field value
// and a boolean to check if the value has been set.
func (o *UpdateFindingNotificationRuleAttributes) GetRoutingOk() (*FindingNotificationRuleRouting, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Routing, true
}

// SetRouting sets field value.
func (o *UpdateFindingNotificationRuleAttributes) SetRouting(v FindingNotificationRuleRouting) {
	o.Routing = v
}

// GetRule returns the Rule field value.
func (o *UpdateFindingNotificationRuleAttributes) GetRule() FindingNotificationRuleScope {
	if o == nil {
		var ret FindingNotificationRuleScope
		return ret
	}
	return o.Rule
}

// GetRuleOk returns a tuple with the Rule field value
// and a boolean to check if the value has been set.
func (o *UpdateFindingNotificationRuleAttributes) GetRuleOk() (*FindingNotificationRuleScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rule, true
}

// SetRule sets field value.
func (o *UpdateFindingNotificationRuleAttributes) SetRule(v FindingNotificationRuleScope) {
	o.Rule = v
}

// MarshalJSON serializes the struct using spec logic.
func (o UpdateFindingNotificationRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	toSerialize["enabled"] = o.Enabled
	toSerialize["name"] = o.Name
	toSerialize["routing"] = o.Routing
	toSerialize["rule"] = o.Rule

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UpdateFindingNotificationRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *FindingNotificationRuleAggregation `json:"aggregation"`
		Enabled     *bool                               `json:"enabled"`
		Name        *string                             `json:"name"`
		Routing     *FindingNotificationRuleRouting     `json:"routing"`
		Rule        *FindingNotificationRuleScope       `json:"rule"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Aggregation == nil {
		return fmt.Errorf("required field aggregation missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Routing == nil {
		return fmt.Errorf("required field routing missing")
	}
	if all.Rule == nil {
		return fmt.Errorf("required field rule missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregation", "enabled", "name", "routing", "rule"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Aggregation.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Aggregation = *all.Aggregation
	o.Enabled = *all.Enabled
	o.Name = *all.Name
	o.Routing = *all.Routing
	if all.Rule.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Rule = *all.Rule

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
