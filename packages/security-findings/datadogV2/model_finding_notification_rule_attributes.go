// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleAttributes The attributes of the notification rule.
type FindingNotificationRuleAttributes struct {
	// How the rule groups notifications. When the window is not `0`, all new findings within the window are sent as one notification.
	Aggregation FindingNotificationRuleAggregation `json:"aggregation"`
	// The Unix timestamp in milliseconds (UTC) when the notification rule was created.
	CreatedAt int64 `json:"created_at"`
	// The user who created or last modified the notification rule.
	CreatedBy FindingNotificationRuleUser `json:"created_by"`
	// Whether the notification rule is enabled. When `false`, the rule doesn't generate notifications.
	Enabled bool `json:"enabled"`
	// The Unix timestamp in milliseconds (UTC) when the notification rule was last modified.
	ModifiedAt int64 `json:"modified_at"`
	// The user who created or last modified the notification rule.
	ModifiedBy FindingNotificationRuleUser `json:"modified_by"`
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

// NewFindingNotificationRuleAttributes instantiates a new FindingNotificationRuleAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFindingNotificationRuleAttributes(aggregation FindingNotificationRuleAggregation, createdAt int64, createdBy FindingNotificationRuleUser, enabled bool, modifiedAt int64, modifiedBy FindingNotificationRuleUser, name string, routing FindingNotificationRuleRouting, rule FindingNotificationRuleScope) *FindingNotificationRuleAttributes {
	this := FindingNotificationRuleAttributes{}
	this.Aggregation = aggregation
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.Enabled = enabled
	this.ModifiedAt = modifiedAt
	this.ModifiedBy = modifiedBy
	this.Name = name
	this.Routing = routing
	this.Rule = rule
	return &this
}

// NewFindingNotificationRuleAttributesWithDefaults instantiates a new FindingNotificationRuleAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFindingNotificationRuleAttributesWithDefaults() *FindingNotificationRuleAttributes {
	this := FindingNotificationRuleAttributes{}
	return &this
}

// GetAggregation returns the Aggregation field value.
func (o *FindingNotificationRuleAttributes) GetAggregation() FindingNotificationRuleAggregation {
	if o == nil {
		var ret FindingNotificationRuleAggregation
		return ret
	}
	return o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetAggregationOk() (*FindingNotificationRuleAggregation, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Aggregation, true
}

// SetAggregation sets field value.
func (o *FindingNotificationRuleAttributes) SetAggregation(v FindingNotificationRuleAggregation) {
	o.Aggregation = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *FindingNotificationRuleAttributes) GetCreatedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetCreatedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *FindingNotificationRuleAttributes) SetCreatedAt(v int64) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *FindingNotificationRuleAttributes) GetCreatedBy() FindingNotificationRuleUser {
	if o == nil {
		var ret FindingNotificationRuleUser
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetCreatedByOk() (*FindingNotificationRuleUser, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *FindingNotificationRuleAttributes) SetCreatedBy(v FindingNotificationRuleUser) {
	o.CreatedBy = v
}

// GetEnabled returns the Enabled field value.
func (o *FindingNotificationRuleAttributes) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *FindingNotificationRuleAttributes) SetEnabled(v bool) {
	o.Enabled = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *FindingNotificationRuleAttributes) GetModifiedAt() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetModifiedAtOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *FindingNotificationRuleAttributes) SetModifiedAt(v int64) {
	o.ModifiedAt = v
}

// GetModifiedBy returns the ModifiedBy field value.
func (o *FindingNotificationRuleAttributes) GetModifiedBy() FindingNotificationRuleUser {
	if o == nil {
		var ret FindingNotificationRuleUser
		return ret
	}
	return o.ModifiedBy
}

// GetModifiedByOk returns a tuple with the ModifiedBy field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetModifiedByOk() (*FindingNotificationRuleUser, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedBy, true
}

// SetModifiedBy sets field value.
func (o *FindingNotificationRuleAttributes) SetModifiedBy(v FindingNotificationRuleUser) {
	o.ModifiedBy = v
}

// GetName returns the Name field value.
func (o *FindingNotificationRuleAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *FindingNotificationRuleAttributes) SetName(v string) {
	o.Name = v
}

// GetRouting returns the Routing field value.
func (o *FindingNotificationRuleAttributes) GetRouting() FindingNotificationRuleRouting {
	if o == nil {
		var ret FindingNotificationRuleRouting
		return ret
	}
	return o.Routing
}

// GetRoutingOk returns a tuple with the Routing field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetRoutingOk() (*FindingNotificationRuleRouting, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Routing, true
}

// SetRouting sets field value.
func (o *FindingNotificationRuleAttributes) SetRouting(v FindingNotificationRuleRouting) {
	o.Routing = v
}

// GetRule returns the Rule field value.
func (o *FindingNotificationRuleAttributes) GetRule() FindingNotificationRuleScope {
	if o == nil {
		var ret FindingNotificationRuleScope
		return ret
	}
	return o.Rule
}

// GetRuleOk returns a tuple with the Rule field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAttributes) GetRuleOk() (*FindingNotificationRuleScope, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Rule, true
}

// SetRule sets field value.
func (o *FindingNotificationRuleAttributes) SetRule(v FindingNotificationRuleScope) {
	o.Rule = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FindingNotificationRuleAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["aggregation"] = o.Aggregation
	toSerialize["created_at"] = o.CreatedAt
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["enabled"] = o.Enabled
	toSerialize["modified_at"] = o.ModifiedAt
	toSerialize["modified_by"] = o.ModifiedBy
	toSerialize["name"] = o.Name
	toSerialize["routing"] = o.Routing
	toSerialize["rule"] = o.Rule

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FindingNotificationRuleAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *FindingNotificationRuleAggregation `json:"aggregation"`
		CreatedAt   *int64                              `json:"created_at"`
		CreatedBy   *FindingNotificationRuleUser        `json:"created_by"`
		Enabled     *bool                               `json:"enabled"`
		ModifiedAt  *int64                              `json:"modified_at"`
		ModifiedBy  *FindingNotificationRuleUser        `json:"modified_by"`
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
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.ModifiedBy == nil {
		return fmt.Errorf("required field modified_by missing")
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
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregation", "created_at", "created_by", "enabled", "modified_at", "modified_by", "name", "routing", "rule"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Aggregation.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Aggregation = *all.Aggregation
	o.CreatedAt = *all.CreatedAt
	if all.CreatedBy.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.CreatedBy = *all.CreatedBy
	o.Enabled = *all.Enabled
	o.ModifiedAt = *all.ModifiedAt
	if all.ModifiedBy.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ModifiedBy = *all.ModifiedBy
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
