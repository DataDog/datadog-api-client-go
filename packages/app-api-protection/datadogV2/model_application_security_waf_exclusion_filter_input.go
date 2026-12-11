// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// ApplicationSecurityWafExclusionFilterInput A request input, identified by its WAF address and an optional key path.
type ApplicationSecurityWafExclusionFilterInput struct {
	// The WAF address of the request input.
	Address string `json:"address"`
	// The path to a specific value inside the input.
	KeyPath []string `json:"key_path,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityWafExclusionFilterInput instantiates a new ApplicationSecurityWafExclusionFilterInput object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityWafExclusionFilterInput(address string) *ApplicationSecurityWafExclusionFilterInput {
	this := ApplicationSecurityWafExclusionFilterInput{}
	this.Address = address
	return &this
}

// NewApplicationSecurityWafExclusionFilterInputWithDefaults instantiates a new ApplicationSecurityWafExclusionFilterInput object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityWafExclusionFilterInputWithDefaults() *ApplicationSecurityWafExclusionFilterInput {
	this := ApplicationSecurityWafExclusionFilterInput{}
	return &this
}

// GetAddress returns the Address field value.
func (o *ApplicationSecurityWafExclusionFilterInput) GetAddress() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Address
}

// GetAddressOk returns a tuple with the Address field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterInput) GetAddressOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Address, true
}

// SetAddress sets field value.
func (o *ApplicationSecurityWafExclusionFilterInput) SetAddress(v string) {
	o.Address = v
}

// GetKeyPath returns the KeyPath field value if set, zero value otherwise.
func (o *ApplicationSecurityWafExclusionFilterInput) GetKeyPath() []string {
	if o == nil || o.KeyPath == nil {
		var ret []string
		return ret
	}
	return o.KeyPath
}

// GetKeyPathOk returns a tuple with the KeyPath field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityWafExclusionFilterInput) GetKeyPathOk() (*[]string, bool) {
	if o == nil || o.KeyPath == nil {
		return nil, false
	}
	return &o.KeyPath, true
}

// HasKeyPath returns a boolean if a field has been set.
func (o *ApplicationSecurityWafExclusionFilterInput) HasKeyPath() bool {
	return o != nil && o.KeyPath != nil
}

// SetKeyPath gets a reference to the given []string and assigns it to the KeyPath field.
func (o *ApplicationSecurityWafExclusionFilterInput) SetKeyPath(v []string) {
	o.KeyPath = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityWafExclusionFilterInput) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["address"] = o.Address
	if o.KeyPath != nil {
		toSerialize["key_path"] = o.KeyPath
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityWafExclusionFilterInput) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Address *string  `json:"address"`
		KeyPath []string `json:"key_path,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Address == nil {
		return fmt.Errorf("required field address missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"address", "key_path"})
	} else {
		return err
	}
	o.Address = *all.Address
	o.KeyPath = all.KeyPath

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
