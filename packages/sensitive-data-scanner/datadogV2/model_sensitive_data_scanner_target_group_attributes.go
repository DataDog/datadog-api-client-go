// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SensitiveDataScannerTargetGroupAttributes Attributes of a scanning group of a target.
type SensitiveDataScannerTargetGroupAttributes struct {
	// Description of the group.
	Description string `json:"description"`
	// Whether or not the group is enabled.
	IsEnabled bool `json:"is_enabled"`
	// How the rules of the scanning group are managed. A `managed` group includes every library rule
	// with one of its subscribed rule labels. A `user` group only includes the rules added to it.
	ManagementMode *SensitiveDataScannerGroupManagementMode `json:"management_mode,omitempty"`
	// Name of the group.
	Name string `json:"name"`
	// Labels of the library rules included in a managed group. Empty for a user group.
	SubscribedRuleLabels []string `json:"subscribed_rule_labels,omitempty"`
	// Targets the scanning group applies to. A scanning group has a single target for now.
	Targets []SensitiveDataScannerGroupTarget `json:"targets"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSensitiveDataScannerTargetGroupAttributes instantiates a new SensitiveDataScannerTargetGroupAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSensitiveDataScannerTargetGroupAttributes(description string, isEnabled bool, name string, targets []SensitiveDataScannerGroupTarget) *SensitiveDataScannerTargetGroupAttributes {
	this := SensitiveDataScannerTargetGroupAttributes{}
	this.Description = description
	this.IsEnabled = isEnabled
	this.Name = name
	this.Targets = targets
	return &this
}

// NewSensitiveDataScannerTargetGroupAttributesWithDefaults instantiates a new SensitiveDataScannerTargetGroupAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSensitiveDataScannerTargetGroupAttributesWithDefaults() *SensitiveDataScannerTargetGroupAttributes {
	this := SensitiveDataScannerTargetGroupAttributes{}
	return &this
}

// GetDescription returns the Description field value.
func (o *SensitiveDataScannerTargetGroupAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *SensitiveDataScannerTargetGroupAttributes) SetDescription(v string) {
	o.Description = v
}

// GetIsEnabled returns the IsEnabled field value.
func (o *SensitiveDataScannerTargetGroupAttributes) GetIsEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetIsEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsEnabled, true
}

// SetIsEnabled sets field value.
func (o *SensitiveDataScannerTargetGroupAttributes) SetIsEnabled(v bool) {
	o.IsEnabled = v
}

// GetManagementMode returns the ManagementMode field value if set, zero value otherwise.
func (o *SensitiveDataScannerTargetGroupAttributes) GetManagementMode() SensitiveDataScannerGroupManagementMode {
	if o == nil || o.ManagementMode == nil {
		var ret SensitiveDataScannerGroupManagementMode
		return ret
	}
	return *o.ManagementMode
}

// GetManagementModeOk returns a tuple with the ManagementMode field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetManagementModeOk() (*SensitiveDataScannerGroupManagementMode, bool) {
	if o == nil || o.ManagementMode == nil {
		return nil, false
	}
	return o.ManagementMode, true
}

// HasManagementMode returns a boolean if a field has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) HasManagementMode() bool {
	return o != nil && o.ManagementMode != nil
}

// SetManagementMode gets a reference to the given SensitiveDataScannerGroupManagementMode and assigns it to the ManagementMode field.
func (o *SensitiveDataScannerTargetGroupAttributes) SetManagementMode(v SensitiveDataScannerGroupManagementMode) {
	o.ManagementMode = &v
}

// GetName returns the Name field value.
func (o *SensitiveDataScannerTargetGroupAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SensitiveDataScannerTargetGroupAttributes) SetName(v string) {
	o.Name = v
}

// GetSubscribedRuleLabels returns the SubscribedRuleLabels field value if set, zero value otherwise.
func (o *SensitiveDataScannerTargetGroupAttributes) GetSubscribedRuleLabels() []string {
	if o == nil || o.SubscribedRuleLabels == nil {
		var ret []string
		return ret
	}
	return o.SubscribedRuleLabels
}

// GetSubscribedRuleLabelsOk returns a tuple with the SubscribedRuleLabels field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetSubscribedRuleLabelsOk() (*[]string, bool) {
	if o == nil || o.SubscribedRuleLabels == nil {
		return nil, false
	}
	return &o.SubscribedRuleLabels, true
}

// HasSubscribedRuleLabels returns a boolean if a field has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) HasSubscribedRuleLabels() bool {
	return o != nil && o.SubscribedRuleLabels != nil
}

// SetSubscribedRuleLabels gets a reference to the given []string and assigns it to the SubscribedRuleLabels field.
func (o *SensitiveDataScannerTargetGroupAttributes) SetSubscribedRuleLabels(v []string) {
	o.SubscribedRuleLabels = v
}

// GetTargets returns the Targets field value.
func (o *SensitiveDataScannerTargetGroupAttributes) GetTargets() []SensitiveDataScannerGroupTarget {
	if o == nil {
		var ret []SensitiveDataScannerGroupTarget
		return ret
	}
	return o.Targets
}

// GetTargetsOk returns a tuple with the Targets field value
// and a boolean to check if the value has been set.
func (o *SensitiveDataScannerTargetGroupAttributes) GetTargetsOk() (*[]SensitiveDataScannerGroupTarget, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Targets, true
}

// SetTargets sets field value.
func (o *SensitiveDataScannerTargetGroupAttributes) SetTargets(v []SensitiveDataScannerGroupTarget) {
	o.Targets = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SensitiveDataScannerTargetGroupAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["description"] = o.Description
	toSerialize["is_enabled"] = o.IsEnabled
	if o.ManagementMode != nil {
		toSerialize["management_mode"] = o.ManagementMode
	}
	toSerialize["name"] = o.Name
	if o.SubscribedRuleLabels != nil {
		toSerialize["subscribed_rule_labels"] = o.SubscribedRuleLabels
	}
	toSerialize["targets"] = o.Targets

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SensitiveDataScannerTargetGroupAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description          *string                                  `json:"description"`
		IsEnabled            *bool                                    `json:"is_enabled"`
		ManagementMode       *SensitiveDataScannerGroupManagementMode `json:"management_mode,omitempty"`
		Name                 *string                                  `json:"name"`
		SubscribedRuleLabels []string                                 `json:"subscribed_rule_labels,omitempty"`
		Targets              *[]SensitiveDataScannerGroupTarget       `json:"targets"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.IsEnabled == nil {
		return fmt.Errorf("required field is_enabled missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Targets == nil {
		return fmt.Errorf("required field targets missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "is_enabled", "management_mode", "name", "subscribed_rule_labels", "targets"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = *all.Description
	o.IsEnabled = *all.IsEnabled
	if all.ManagementMode != nil && !all.ManagementMode.IsValid() {
		hasInvalidField = true
	} else {
		o.ManagementMode = all.ManagementMode
	}
	o.Name = *all.Name
	o.SubscribedRuleLabels = all.SubscribedRuleLabels
	o.Targets = *all.Targets

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
