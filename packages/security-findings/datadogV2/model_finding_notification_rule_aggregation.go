// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleAggregation How the rule groups notifications. When the window is not `0`, all new findings within the window are sent as one notification.
type FindingNotificationRuleAggregation struct {
	// The time window in milliseconds during which new findings are grouped into one notification. `0` sends one notification per new finding. Any other value must be between `1800000` (30 minutes) and `1209600000` (14 days), both bounds included; values between `1` and `1799999` are not supported. Must be `0` when the routing mode is `dynamic`.
	Window int64 `json:"window"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewFindingNotificationRuleAggregation instantiates a new FindingNotificationRuleAggregation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewFindingNotificationRuleAggregation(window int64) *FindingNotificationRuleAggregation {
	this := FindingNotificationRuleAggregation{}
	this.Window = window
	return &this
}

// NewFindingNotificationRuleAggregationWithDefaults instantiates a new FindingNotificationRuleAggregation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewFindingNotificationRuleAggregationWithDefaults() *FindingNotificationRuleAggregation {
	this := FindingNotificationRuleAggregation{}
	return &this
}

// GetWindow returns the Window field value.
func (o *FindingNotificationRuleAggregation) GetWindow() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Window
}

// GetWindowOk returns a tuple with the Window field value
// and a boolean to check if the value has been set.
func (o *FindingNotificationRuleAggregation) GetWindowOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Window, true
}

// SetWindow sets field value.
func (o *FindingNotificationRuleAggregation) SetWindow(v int64) {
	o.Window = v
}

// MarshalJSON serializes the struct using spec logic.
func (o FindingNotificationRuleAggregation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["window"] = o.Window

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *FindingNotificationRuleAggregation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Window *int64 `json:"window"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Window == nil {
		return fmt.Errorf("required field window missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"window"})
	} else {
		return err
	}
	o.Window = *all.Window

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
