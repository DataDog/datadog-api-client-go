// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerUpdateAttributes The attributes of the API data scanner, replacing the current ones. For a custom scanner, every attribute is
// replaced: `name`, `tags` and at least one of `key` or `value` are required. For a Datadog default scanner, only
// `is_enabled` is applied and the other attributes are ignored.
type ApplicationSecurityDataScannerUpdateAttributes struct {
	// The description of the API data scanner.
	Description *string `json:"description,omitempty"`
	// Whether the scanner runs. `true` means the scanner runs, `false` means it does not.
	IsEnabled bool `json:"is_enabled"`
	// A condition matched by an API data scanner.
	Key *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
	// The name of the API data scanner. Required for a custom scanner.
	Name *string `json:"name,omitempty"`
	// The tags of the API data scanner. `category` and `type` are required; other tags are kept as given.
	Tags *ApplicationSecurityDataScannerTags `json:"tags,omitempty"`
	// A condition matched by an API data scanner.
	Value *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerUpdateAttributes instantiates a new ApplicationSecurityDataScannerUpdateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerUpdateAttributes(isEnabled bool) *ApplicationSecurityDataScannerUpdateAttributes {
	this := ApplicationSecurityDataScannerUpdateAttributes{}
	this.IsEnabled = isEnabled
	return &this
}

// NewApplicationSecurityDataScannerUpdateAttributesWithDefaults instantiates a new ApplicationSecurityDataScannerUpdateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerUpdateAttributesWithDefaults() *ApplicationSecurityDataScannerUpdateAttributes {
	this := ApplicationSecurityDataScannerUpdateAttributes{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetIsEnabled returns the IsEnabled field value.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetIsEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetIsEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsEnabled, true
}

// SetIsEnabled sets field value.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetIsEnabled(v bool) {
	o.IsEnabled = v
}

// GetKey returns the Key field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetKey() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Key == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Key
}

// GetKeyOk returns a tuple with the Key field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetKeyOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Key == nil {
		return nil, false
	}
	return o.Key, true
}

// HasKey returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) HasKey() bool {
	return o != nil && o.Key != nil
}

// SetKey gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Key field.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetKey(v ApplicationSecurityDataScannerCondition) {
	o.Key = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetName(v string) {
	o.Name = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetTags() ApplicationSecurityDataScannerTags {
	if o == nil || o.Tags == nil {
		var ret ApplicationSecurityDataScannerTags
		return ret
	}
	return *o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetTagsOk() (*ApplicationSecurityDataScannerTags, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given ApplicationSecurityDataScannerTags and assigns it to the Tags field.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetTags(v ApplicationSecurityDataScannerTags) {
	o.Tags = &v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetValue() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Value == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) GetValueOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerUpdateAttributes) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Value field.
func (o *ApplicationSecurityDataScannerUpdateAttributes) SetValue(v ApplicationSecurityDataScannerCondition) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerUpdateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["is_enabled"] = o.IsEnabled
	if o.Key != nil {
		toSerialize["key"] = o.Key
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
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
func (o *ApplicationSecurityDataScannerUpdateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                                  `json:"description,omitempty"`
		IsEnabled   *bool                                    `json:"is_enabled"`
		Key         *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
		Name        *string                                  `json:"name,omitempty"`
		Tags        *ApplicationSecurityDataScannerTags      `json:"tags,omitempty"`
		Value       *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsEnabled == nil {
		return fmt.Errorf("required field is_enabled missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "is_enabled", "key", "name", "tags", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	o.IsEnabled = *all.IsEnabled
	if all.Key != nil && all.Key.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Key = all.Key
	o.Name = all.Name
	if all.Tags != nil && all.Tags.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Tags = all.Tags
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
