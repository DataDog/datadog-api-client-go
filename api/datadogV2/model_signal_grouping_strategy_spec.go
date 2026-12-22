// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategySpec The definition of a user-defined strategy, as written by the user.
type SignalGroupingStrategySpec struct {
	// The key parts that related security signals must share with the triggering security signal, written as key part names joined with `AND` and `OR`, such as `(user OR host) AND domain`. Operators are uppercase, and a space between two names means `AND`. `AND` takes precedence over `OR`. Parentheses nest up to 3 levels, with up to 20 terms in total. The condition must use every key part defined in `key_parts`, and no others. Use up to 1000 characters.
	Condition string `json:"condition"`
	// Values extracted from security signals to group them. Each key part name must be unique.
	KeyParts []SignalGroupingStrategySpecKeyPart `json:"key_parts"`
	// The security signals that can join a group.
	Related SignalGroupingRelatedSignals `json:"related"`
	// The security signals that can start a group.
	Triggering SignalGroupingSignalSelection `json:"triggering"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategySpec instantiates a new SignalGroupingStrategySpec object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategySpec(condition string, keyParts []SignalGroupingStrategySpecKeyPart, related SignalGroupingRelatedSignals, triggering SignalGroupingSignalSelection) *SignalGroupingStrategySpec {
	this := SignalGroupingStrategySpec{}
	this.Condition = condition
	this.KeyParts = keyParts
	this.Related = related
	this.Triggering = triggering
	return &this
}

// NewSignalGroupingStrategySpecWithDefaults instantiates a new SignalGroupingStrategySpec object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategySpecWithDefaults() *SignalGroupingStrategySpec {
	this := SignalGroupingStrategySpec{}
	return &this
}

// GetCondition returns the Condition field value.
func (o *SignalGroupingStrategySpec) GetCondition() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Condition
}

// GetConditionOk returns a tuple with the Condition field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpec) GetConditionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Condition, true
}

// SetCondition sets field value.
func (o *SignalGroupingStrategySpec) SetCondition(v string) {
	o.Condition = v
}

// GetKeyParts returns the KeyParts field value.
func (o *SignalGroupingStrategySpec) GetKeyParts() []SignalGroupingStrategySpecKeyPart {
	if o == nil {
		var ret []SignalGroupingStrategySpecKeyPart
		return ret
	}
	return o.KeyParts
}

// GetKeyPartsOk returns a tuple with the KeyParts field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpec) GetKeyPartsOk() (*[]SignalGroupingStrategySpecKeyPart, bool) {
	if o == nil {
		return nil, false
	}
	return &o.KeyParts, true
}

// SetKeyParts sets field value.
func (o *SignalGroupingStrategySpec) SetKeyParts(v []SignalGroupingStrategySpecKeyPart) {
	o.KeyParts = v
}

// GetRelated returns the Related field value.
func (o *SignalGroupingStrategySpec) GetRelated() SignalGroupingRelatedSignals {
	if o == nil {
		var ret SignalGroupingRelatedSignals
		return ret
	}
	return o.Related
}

// GetRelatedOk returns a tuple with the Related field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpec) GetRelatedOk() (*SignalGroupingRelatedSignals, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Related, true
}

// SetRelated sets field value.
func (o *SignalGroupingStrategySpec) SetRelated(v SignalGroupingRelatedSignals) {
	o.Related = v
}

// GetTriggering returns the Triggering field value.
func (o *SignalGroupingStrategySpec) GetTriggering() SignalGroupingSignalSelection {
	if o == nil {
		var ret SignalGroupingSignalSelection
		return ret
	}
	return o.Triggering
}

// GetTriggeringOk returns a tuple with the Triggering field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategySpec) GetTriggeringOk() (*SignalGroupingSignalSelection, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Triggering, true
}

// SetTriggering sets field value.
func (o *SignalGroupingStrategySpec) SetTriggering(v SignalGroupingSignalSelection) {
	o.Triggering = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategySpec) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["condition"] = o.Condition
	toSerialize["key_parts"] = o.KeyParts
	toSerialize["related"] = o.Related
	toSerialize["triggering"] = o.Triggering

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategySpec) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Condition  *string                              `json:"condition"`
		KeyParts   *[]SignalGroupingStrategySpecKeyPart `json:"key_parts"`
		Related    *SignalGroupingRelatedSignals        `json:"related"`
		Triggering *SignalGroupingSignalSelection       `json:"triggering"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Condition == nil {
		return fmt.Errorf("required field condition missing")
	}
	if all.KeyParts == nil {
		return fmt.Errorf("required field key_parts missing")
	}
	if all.Related == nil {
		return fmt.Errorf("required field related missing")
	}
	if all.Triggering == nil {
		return fmt.Errorf("required field triggering missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"condition", "key_parts", "related", "triggering"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Condition = *all.Condition
	o.KeyParts = *all.KeyParts
	if all.Related.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Related = *all.Related
	if all.Triggering.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Triggering = *all.Triggering

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
