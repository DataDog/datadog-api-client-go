// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafCustomRuleOutput What the WAF custom rule produces when it matches, instead of an action. Cannot be combined with `action`.
type ApplicationSecurityWafCustomRuleOutput struct {
	// Attributes added to the trace.
	Attributes []ApplicationSecurityWafCustomRuleOutputAttribute `json:"attributes,omitempty"`
	// Indicates whether a security event is generated. Defaults to `true`.
	Event *bool `json:"event,omitempty"`
	// Indicates whether the trace is kept. Defaults to `true`.
	Keep *bool `json:"keep,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafCustomRuleOutput instantiates a new ApplicationSecurityWafCustomRuleOutput object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafCustomRuleOutput() *ApplicationSecurityWafCustomRuleOutput {
	this := ApplicationSecurityWafCustomRuleOutput{}
	return &this
}

// NewApplicationSecurityWafCustomRuleOutputWithDefaults instantiates a new ApplicationSecurityWafCustomRuleOutput object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafCustomRuleOutputWithDefaults() *ApplicationSecurityWafCustomRuleOutput {
	this := ApplicationSecurityWafCustomRuleOutput{}
	return &this
}

// GetAttributes returns the Attributes field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutput) GetAttributes() []ApplicationSecurityWafCustomRuleOutputAttribute {
	if o == nil || o.Attributes == nil {
		var ret []ApplicationSecurityWafCustomRuleOutputAttribute
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) GetAttributesOk() (*[]ApplicationSecurityWafCustomRuleOutputAttribute, bool) {
	if o == nil || o.Attributes == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// HasAttributes returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) HasAttributes() bool {
	return o != nil && o.Attributes != nil
}

// SetAttributes gets a reference to the given []ApplicationSecurityWafCustomRuleOutputAttribute and assigns it to the Attributes field.
func (o *ApplicationSecurityWafCustomRuleOutput) SetAttributes(v []ApplicationSecurityWafCustomRuleOutputAttribute) {
	o.Attributes = v
}

// GetEvent returns the Event field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutput) GetEvent() bool {
	if o == nil || o.Event == nil {
		var ret bool
		return ret
	}
	return *o.Event
}

// GetEventOk returns a tuple with the Event field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) GetEventOk() (*bool, bool) {
	if o == nil || o.Event == nil {
		return nil, false
	}
	return o.Event, true
}

// HasEvent returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) HasEvent() bool {
	return o != nil && o.Event != nil
}

// SetEvent gets a reference to the given bool and assigns it to the Event field.
func (o *ApplicationSecurityWafCustomRuleOutput) SetEvent(v bool) {
	o.Event = &v
}

// GetKeep returns the Keep field value if set, zero value otherwise.
func (o *ApplicationSecurityWafCustomRuleOutput) GetKeep() bool {
	if o == nil || o.Keep == nil {
		var ret bool
		return ret
	}
	return *o.Keep
}

// GetKeepOk returns a tuple with the Keep field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) GetKeepOk() (*bool, bool) {
	if o == nil || o.Keep == nil {
		return nil, false
	}
	return o.Keep, true
}

// HasKeep returns a boolean if a field has been set.
func (o *ApplicationSecurityWafCustomRuleOutput) HasKeep() bool {
	return o != nil && o.Keep != nil
}

// SetKeep gets a reference to the given bool and assigns it to the Keep field.
func (o *ApplicationSecurityWafCustomRuleOutput) SetKeep(v bool) {
	o.Keep = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafCustomRuleOutput) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Attributes != nil {
		toSerialize["attributes"] = o.Attributes
	}
	if o.Event != nil {
		toSerialize["event"] = o.Event
	}
	if o.Keep != nil {
		toSerialize["keep"] = o.Keep
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafCustomRuleOutput) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes []ApplicationSecurityWafCustomRuleOutputAttribute `json:"attributes,omitempty"`
		Event      *bool                                             `json:"event,omitempty"`
		Keep       *bool                                             `json:"keep,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "event", "keep"})
	} else {
		return err
	}
	o.Attributes = all.Attributes
	o.Event = all.Event
	o.Keep = all.Keep

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
