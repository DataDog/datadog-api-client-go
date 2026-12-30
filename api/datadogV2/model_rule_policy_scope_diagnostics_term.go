// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RulePolicyScopeDiagnosticsTerm A term of a scope query.
type RulePolicyScopeDiagnosticsTerm struct {
	// The key of the term.
	Key string `json:"key"`
	// The value of the term.
	Value string `json:"value"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRulePolicyScopeDiagnosticsTerm instantiates a new RulePolicyScopeDiagnosticsTerm object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRulePolicyScopeDiagnosticsTerm(key string, value string) *RulePolicyScopeDiagnosticsTerm {
	this := RulePolicyScopeDiagnosticsTerm{}
	this.Key = key
	this.Value = value
	return &this
}

// NewRulePolicyScopeDiagnosticsTermWithDefaults instantiates a new RulePolicyScopeDiagnosticsTerm object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRulePolicyScopeDiagnosticsTermWithDefaults() *RulePolicyScopeDiagnosticsTerm {
	this := RulePolicyScopeDiagnosticsTerm{}
	return &this
}

// GetKey returns the Key field value.
func (o *RulePolicyScopeDiagnosticsTerm) GetKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Key
}

// GetKeyOk returns a tuple with the Key field value
// and a boolean to check if the value has been set.
func (o *RulePolicyScopeDiagnosticsTerm) GetKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Key, true
}

// SetKey sets field value.
func (o *RulePolicyScopeDiagnosticsTerm) SetKey(v string) {
	o.Key = v
}

// GetValue returns the Value field value.
func (o *RulePolicyScopeDiagnosticsTerm) GetValue() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value
// and a boolean to check if the value has been set.
func (o *RulePolicyScopeDiagnosticsTerm) GetValueOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Value, true
}

// SetValue sets field value.
func (o *RulePolicyScopeDiagnosticsTerm) SetValue(v string) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RulePolicyScopeDiagnosticsTerm) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["key"] = o.Key
	toSerialize["value"] = o.Value

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RulePolicyScopeDiagnosticsTerm) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Key   *string `json:"key"`
		Value *string `json:"value"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Key == nil {
		return fmt.Errorf("required field key missing")
	}
	if all.Value == nil {
		return fmt.Errorf("required field value missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"key", "value"})
	} else {
		return err
	}
	o.Key = *all.Key
	o.Value = *all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
