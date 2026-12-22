// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyUpdateAttributes The attributes of a user-defined strategy to update. At least one of `name`, `description` or `spec` is required. `spec` replaces the stored spec as a whole. The API rejects explicit `null` values for `strategy_type`, `name`, `description`, `spec`, `spec.related` and `spec.related.lookback`. `definition` is read-only, and sending it returns a 400 `invalid_field` error.
type SignalGroupingStrategyUpdateAttributes struct {
	// A description of how the strategy groups related security signals. Leading and trailing spaces are removed.
	Description *string `json:"description,omitempty"`
	// The strategy name. Leading and trailing spaces are removed.
	Name *string `json:"name,omitempty"`
	// The definition of a user-defined strategy, as written by the user.
	Spec *SignalGroupingStrategySpec `json:"spec,omitempty"`
	// The strategy type. Only `user_defined` is accepted.
	StrategyType *SignalGroupingUserDefinedStrategyType `json:"strategy_type,omitempty"`
	// The current stored strategy version.
	Version int64 `json:"version"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyUpdateAttributes instantiates a new SignalGroupingStrategyUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyUpdateAttributes(version int64) *SignalGroupingStrategyUpdateAttributes {
	this := SignalGroupingStrategyUpdateAttributes{}
	this.Version = version
	return &this
}

// NewSignalGroupingStrategyUpdateAttributesWithDefaults instantiates a new SignalGroupingStrategyUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyUpdateAttributesWithDefaults() *SignalGroupingStrategyUpdateAttributes {
	this := SignalGroupingStrategyUpdateAttributes{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SignalGroupingStrategyUpdateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SignalGroupingStrategyUpdateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SignalGroupingStrategyUpdateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *SignalGroupingStrategyUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *SignalGroupingStrategyUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *SignalGroupingStrategyUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetSpec returns the Spec field value if set, zero value otherwise.
func (o *SignalGroupingStrategyUpdateAttributes) GetSpec() SignalGroupingStrategySpec {
	if o == nil || o.Spec == nil {
		var ret SignalGroupingStrategySpec
		return ret
	}
	return *o.Spec
}

// GetSpecOk returns a tuple with the Spec field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateAttributes) GetSpecOk() (*SignalGroupingStrategySpec, bool) {
	if o == nil || o.Spec == nil {
		return nil, false
	}
	return o.Spec, true
}

// HasSpec returns a boolean if a field has been set.
func (o *SignalGroupingStrategyUpdateAttributes) HasSpec() bool {
	return o != nil && o.Spec != nil
}

// SetSpec gets a reference to the given SignalGroupingStrategySpec and assigns it to the Spec field.
func (o *SignalGroupingStrategyUpdateAttributes) SetSpec(v SignalGroupingStrategySpec) {
	o.Spec = &v
}

// GetStrategyType returns the StrategyType field value if set, zero value otherwise.
func (o *SignalGroupingStrategyUpdateAttributes) GetStrategyType() SignalGroupingUserDefinedStrategyType {
	if o == nil || o.StrategyType == nil {
		var ret SignalGroupingUserDefinedStrategyType
		return ret
	}
	return *o.StrategyType
}

// GetStrategyTypeOk returns a tuple with the StrategyType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateAttributes) GetStrategyTypeOk() (*SignalGroupingUserDefinedStrategyType, bool) {
	if o == nil || o.StrategyType == nil {
		return nil, false
	}
	return o.StrategyType, true
}

// HasStrategyType returns a boolean if a field has been set.
func (o *SignalGroupingStrategyUpdateAttributes) HasStrategyType() bool {
	return o != nil && o.StrategyType != nil
}

// SetStrategyType gets a reference to the given SignalGroupingUserDefinedStrategyType and assigns it to the StrategyType field.
func (o *SignalGroupingStrategyUpdateAttributes) SetStrategyType(v SignalGroupingUserDefinedStrategyType) {
	o.StrategyType = &v
}

// GetVersion returns the Version field value.
func (o *SignalGroupingStrategyUpdateAttributes) GetVersion() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Version
}

// GetVersionOk returns a tuple with the Version field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyUpdateAttributes) GetVersionOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Version, true
}

// SetVersion sets field value.
func (o *SignalGroupingStrategyUpdateAttributes) SetVersion(v int64) {
	o.Version = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Spec != nil {
		toSerialize["spec"] = o.Spec
	}
	if o.StrategyType != nil {
		toSerialize["strategy_type"] = o.StrategyType
	}
	toSerialize["version"] = o.Version

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description  *string                                `json:"description,omitempty"`
		Name         *string                                `json:"name,omitempty"`
		Spec         *SignalGroupingStrategySpec            `json:"spec,omitempty"`
		StrategyType *SignalGroupingUserDefinedStrategyType `json:"strategy_type,omitempty"`
		Version      *int64                                 `json:"version"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Version == nil {
		return fmt.Errorf("required field version missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "name", "spec", "strategy_type", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	o.Name = all.Name
	if all.Spec != nil && all.Spec.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Spec = all.Spec
	if all.StrategyType != nil && !all.StrategyType.IsValid() {
		hasInvalidField = true
	} else {
		o.StrategyType = all.StrategyType
	}
	o.Version = *all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
