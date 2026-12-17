// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerCreateAttributes The attributes of a new custom API data scanner. At least one of `key` or `value` is required.
// New scanners start enabled.
type ApplicationSecurityDataScannerCreateAttributes struct {
	// The description of the API data scanner.
	Description *string `json:"description,omitempty"`
	// A condition matched by an API data scanner.
	Key *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
	// The name of the API data scanner.
	Name string `json:"name"`
	// The tags of the API data scanner. `category` and `type` are required; other tags are kept as given.
	Tags ApplicationSecurityDataScannerTags `json:"tags"`
	// A condition matched by an API data scanner.
	Value *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerCreateAttributes instantiates a new ApplicationSecurityDataScannerCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerCreateAttributes(name string, tags ApplicationSecurityDataScannerTags) *ApplicationSecurityDataScannerCreateAttributes {
	this := ApplicationSecurityDataScannerCreateAttributes{}
	this.Name = name
	this.Tags = tags
	return &this
}

// NewApplicationSecurityDataScannerCreateAttributesWithDefaults instantiates a new ApplicationSecurityDataScannerCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerCreateAttributesWithDefaults() *ApplicationSecurityDataScannerCreateAttributes {
	this := ApplicationSecurityDataScannerCreateAttributes{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ApplicationSecurityDataScannerCreateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetKey returns the Key field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetKey() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Key == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Key
}

// GetKeyOk returns a tuple with the Key field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetKeyOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Key == nil {
		return nil, false
	}
	return o.Key, true
}

// HasKey returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) HasKey() bool {
	return o != nil && o.Key != nil
}

// SetKey gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Key field.
func (o *ApplicationSecurityDataScannerCreateAttributes) SetKey(v ApplicationSecurityDataScannerCondition) {
	o.Key = &v
}

// GetName returns the Name field value.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ApplicationSecurityDataScannerCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetTags returns the Tags field value.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetTags() ApplicationSecurityDataScannerTags {
	if o == nil {
		var ret ApplicationSecurityDataScannerTags
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetTagsOk() (*ApplicationSecurityDataScannerTags, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Tags, true
}

// SetTags sets field value.
func (o *ApplicationSecurityDataScannerCreateAttributes) SetTags(v ApplicationSecurityDataScannerTags) {
	o.Tags = v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetValue() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Value == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) GetValueOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerCreateAttributes) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Value field.
func (o *ApplicationSecurityDataScannerCreateAttributes) SetValue(v ApplicationSecurityDataScannerCondition) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Key != nil {
		toSerialize["key"] = o.Key
	}
	toSerialize["name"] = o.Name
	toSerialize["tags"] = o.Tags
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ApplicationSecurityDataScannerCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                                  `json:"description,omitempty"`
		Key         *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
		Name        *string                                  `json:"name"`
		Tags        *ApplicationSecurityDataScannerTags      `json:"tags"`
		Value       *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Tags == nil {
		return fmt.Errorf("required field tags missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "key", "name", "tags", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	if all.Key != nil && all.Key.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Key = all.Key
	o.Name = *all.Name
	if all.Tags.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Tags = *all.Tags
	if all.Value != nil && all.Value.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
