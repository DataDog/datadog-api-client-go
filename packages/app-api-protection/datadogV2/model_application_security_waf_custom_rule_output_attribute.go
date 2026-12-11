// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRuleOutputAttribute An attribute added to the trace, set either to a literal `value` or to the request data at `address`.
type ApplicationSecurityWafCustomRuleOutputAttribute struct {
	// Input from the request on which the condition should apply.
	Address *ApplicationSecurityWafCustomRuleConditionInputAddress `json:"address,omitempty"`
	// The path to a specific value inside the request data.
	KeyPath []string `json:"key_path,omitempty"`
	// The attribute path in the trace, in dot notation.
	Path string `json:"path"`
	// The transformers applied to the request data. At most 10.
	Transformers []ApplicationSecurityWafCustomRuleTransformer `json:"transformers,omitempty"`
	// A literal value, string or number.
	Value *ApplicationSecurityWafCustomRuleOutputAttributeValue `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafCustomRuleOutputAttribute instantiates a new ApplicationSecurityWafCustomRuleOutputAttribute object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafCustomRuleOutputAttribute(path string) *ApplicationSecurityWafCustomRuleOutputAttribute {
	this := ApplicationSecurityWafCustomRuleOutputAttribute{}
	this.Path = path
	return &this
}

// NewApplicationSecurityWafCustomRuleOutputAttributeWithDefaults instantiates a new ApplicationSecurityWafCustomRuleOutputAttribute object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafCustomRuleOutputAttributeWithDefaults() *ApplicationSecurityWafCustomRuleOutputAttribute {
	this := ApplicationSecurityWafCustomRuleOutputAttribute{}
	return &this
}

// GetAddress returns the Address field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetAddress() ApplicationSecurityWafCustomRuleConditionInputAddress {
	if o == nil || o.Address == nil {
		var ret ApplicationSecurityWafCustomRuleConditionInputAddress
		return ret
	}
	return *o.Address
}

// GetAddressOk returns a tuple with the Address field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetAddressOk() (*ApplicationSecurityWafCustomRuleConditionInputAddress, bool) {
	if o == nil || o.Address == nil {
		return nil, false
	}
	return o.Address, true
}

// HasAddress returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) HasAddress() bool {
	return o != nil && o.Address != nil
}

// SetAddress gets a reference to the given ApplicationSecurityWafCustomRuleConditionInputAddress and assigns it to the Address field.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) SetAddress(v ApplicationSecurityWafCustomRuleConditionInputAddress) {
	o.Address = &v
}

// GetKeyPath returns the KeyPath field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetKeyPath() []string {
	if o == nil || o.KeyPath == nil {
		var ret []string
		return ret
	}
	return o.KeyPath
}

// GetKeyPathOk returns a tuple with the KeyPath field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetKeyPathOk() (*[]string, bool) {
	if o == nil || o.KeyPath == nil {
		return nil, false
	}
	return &o.KeyPath, true
}

// HasKeyPath returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) HasKeyPath() bool {
	return o != nil && o.KeyPath != nil
}

// SetKeyPath gets a reference to the given []string and assigns it to the KeyPath field.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) SetKeyPath(v []string) {
	o.KeyPath = v
}

// GetPath returns the Path field value.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetPath() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Path
}

// GetPathOk returns a tuple with the Path field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetPathOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Path, true
}

// SetPath sets field value.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) SetPath(v string) {
	o.Path = v
}

// GetTransformers returns the Transformers field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetTransformers() []ApplicationSecurityWafCustomRuleTransformer {
	if o == nil || o.Transformers == nil {
		var ret []ApplicationSecurityWafCustomRuleTransformer
		return ret
	}
	return o.Transformers
}

// GetTransformersOk returns a tuple with the Transformers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetTransformersOk() (*[]ApplicationSecurityWafCustomRuleTransformer, bool) {
	if o == nil || o.Transformers == nil {
		return nil, false
	}
	return &o.Transformers, true
}

// HasTransformers returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) HasTransformers() bool {
	return o != nil && o.Transformers != nil
}

// SetTransformers gets a reference to the given []ApplicationSecurityWafCustomRuleTransformer and assigns it to the Transformers field.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) SetTransformers(v []ApplicationSecurityWafCustomRuleTransformer) {
	o.Transformers = v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetValue() ApplicationSecurityWafCustomRuleOutputAttributeValue {
	if o == nil || o.Value == nil {
		var ret ApplicationSecurityWafCustomRuleOutputAttributeValue
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) GetValueOk() (*ApplicationSecurityWafCustomRuleOutputAttributeValue, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given ApplicationSecurityWafCustomRuleOutputAttributeValue and assigns it to the Value field.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) SetValue(v ApplicationSecurityWafCustomRuleOutputAttributeValue) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafCustomRuleOutputAttribute) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Address != nil {
		toSerialize["address"] = o.Address
	}
	if o.KeyPath != nil {
		toSerialize["key_path"] = o.KeyPath
	}
	toSerialize["path"] = o.Path
	if o.Transformers != nil {
		toSerialize["transformers"] = o.Transformers
	}
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafCustomRuleOutputAttribute) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Address      *ApplicationSecurityWafCustomRuleConditionInputAddress `json:"address,omitempty"`
		KeyPath      []string                                               `json:"key_path,omitempty"`
		Path         *string                                                `json:"path"`
		Transformers []ApplicationSecurityWafCustomRuleTransformer          `json:"transformers,omitempty"`
		Value        *ApplicationSecurityWafCustomRuleOutputAttributeValue  `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Path == nil {
		return fmt.Errorf("required field path missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"address", "key_path", "path", "transformers", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Address != nil && !all.Address.IsValid() {
		hasInvalidField = true
	} else {
		o.Address = all.Address
	}
	o.KeyPath = all.KeyPath
	o.Path = *all.Path
	o.Transformers = all.Transformers
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
