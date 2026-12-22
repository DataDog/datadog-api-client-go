// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyCreateAttributes The attributes of a user-defined strategy to create. `definition` is read-only, and sending it returns a 400 `invalid_field` error.
type SignalGroupingStrategyCreateAttributes struct {
	// A description of how the strategy groups related security signals. Leading and trailing spaces are removed.
	Description *string `json:"description,omitempty"`
	// The strategy name. Leading and trailing spaces are removed.
	Name string `json:"name"`
	// The definition of a user-defined strategy, as written by the user.
	Spec SignalGroupingStrategySpec `json:"spec"`
	// The strategy type. Only `user_defined` is accepted.
	StrategyType *SignalGroupingUserDefinedStrategyType `json:"strategy_type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyCreateAttributes instantiates a new SignalGroupingStrategyCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyCreateAttributes(name string, spec SignalGroupingStrategySpec) *SignalGroupingStrategyCreateAttributes {
	this := SignalGroupingStrategyCreateAttributes{}
	this.Name = name
	this.Spec = spec
	return &this
}

// NewSignalGroupingStrategyCreateAttributesWithDefaults instantiates a new SignalGroupingStrategyCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyCreateAttributesWithDefaults() *SignalGroupingStrategyCreateAttributes {
	this := SignalGroupingStrategyCreateAttributes{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SignalGroupingStrategyCreateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyCreateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SignalGroupingStrategyCreateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SignalGroupingStrategyCreateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value.
func (o *SignalGroupingStrategyCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SignalGroupingStrategyCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetSpec returns the Spec field value.
func (o *SignalGroupingStrategyCreateAttributes) GetSpec() SignalGroupingStrategySpec {
	if o == nil {
		var ret SignalGroupingStrategySpec
		return ret
	}
	return o.Spec
}

// GetSpecOk returns a tuple with the Spec field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyCreateAttributes) GetSpecOk() (*SignalGroupingStrategySpec, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Spec, true
}

// SetSpec sets field value.
func (o *SignalGroupingStrategyCreateAttributes) SetSpec(v SignalGroupingStrategySpec) {
	o.Spec = v
}

// GetStrategyType returns the StrategyType field value if set, zero value otherwise.
func (o *SignalGroupingStrategyCreateAttributes) GetStrategyType() SignalGroupingUserDefinedStrategyType {
	if o == nil || o.StrategyType == nil {
		var ret SignalGroupingUserDefinedStrategyType
		return ret
	}
	return *o.StrategyType
}

// GetStrategyTypeOk returns a tuple with the StrategyType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyCreateAttributes) GetStrategyTypeOk() (*SignalGroupingUserDefinedStrategyType, bool) {
	if o == nil || o.StrategyType == nil {
		return nil, false
	}
	return o.StrategyType, true
}

// HasStrategyType returns a boolean if a field has been set.
func (o *SignalGroupingStrategyCreateAttributes) HasStrategyType() bool {
	return o != nil && o.StrategyType != nil
}

// SetStrategyType gets a reference to the given SignalGroupingUserDefinedStrategyType and assigns it to the StrategyType field.
func (o *SignalGroupingStrategyCreateAttributes) SetStrategyType(v SignalGroupingUserDefinedStrategyType) {
	o.StrategyType = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["name"] = o.Name
	toSerialize["spec"] = o.Spec
	if o.StrategyType != nil {
		toSerialize["strategy_type"] = o.StrategyType
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description  *string                                `json:"description,omitempty"`
		Name         *string                                `json:"name"`
		Spec         *SignalGroupingStrategySpec            `json:"spec"`
		StrategyType *SignalGroupingUserDefinedStrategyType `json:"strategy_type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Spec == nil {
		return fmt.Errorf("required field spec missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "name", "spec", "strategy_type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	o.Name = *all.Name
	if all.Spec.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Spec = *all.Spec
	if all.StrategyType != nil && !all.StrategyType.IsValid() {
		hasInvalidField = true
	} else {
		o.StrategyType = all.StrategyType
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
