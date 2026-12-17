// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ApplicationSecurityDataScannerAttributes The attributes of an API data scanner.
type ApplicationSecurityDataScannerAttributes struct {
	// The description of the API data scanner.
	Description *string `json:"description,omitempty"`
	// Whether the scanner is a Datadog default scanner. `true` means a Datadog default scanner,
	// `false` means a custom scanner created by the organization. Read-only.
	IsDefault bool `json:"is_default"`
	// Whether the scanner runs. `true` means the scanner runs, `false` means it does not.
	IsEnabled bool `json:"is_enabled"`
	// A condition matched by an API data scanner.
	Key *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
	// Who added and last modified the API data scanner, and when. Read-only.
	Metadata *ApplicationSecurityDataScannerMetadata `json:"metadata,omitempty"`
	// The name of the API data scanner.
	Name string `json:"name"`
	// The tags of the API data scanner. `category` and `type` are required; other tags are kept as given.
	Tags *ApplicationSecurityDataScannerTags `json:"tags,omitempty"`
	// A condition matched by an API data scanner.
	Value *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewApplicationSecurityDataScannerAttributes instantiates a new ApplicationSecurityDataScannerAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewApplicationSecurityDataScannerAttributes(isDefault bool, isEnabled bool, name string) *ApplicationSecurityDataScannerAttributes {
	this := ApplicationSecurityDataScannerAttributes{}
	this.IsDefault = isDefault
	this.IsEnabled = isEnabled
	this.Name = name
	return &this
}

// NewApplicationSecurityDataScannerAttributesWithDefaults instantiates a new ApplicationSecurityDataScannerAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewApplicationSecurityDataScannerAttributesWithDefaults() *ApplicationSecurityDataScannerAttributes {
	this := ApplicationSecurityDataScannerAttributes{}
	return &this
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ApplicationSecurityDataScannerAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetIsDefault returns the IsDefault field value.
func (o *ApplicationSecurityDataScannerAttributes) GetIsDefault() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsDefault
}

// GetIsDefaultOk returns a tuple with the IsDefault field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetIsDefaultOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsDefault, true
}

// SetIsDefault sets field value.
func (o *ApplicationSecurityDataScannerAttributes) SetIsDefault(v bool) {
	o.IsDefault = v
}

// GetIsEnabled returns the IsEnabled field value.
func (o *ApplicationSecurityDataScannerAttributes) GetIsEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsEnabled
}

// GetIsEnabledOk returns a tuple with the IsEnabled field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetIsEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsEnabled, true
}

// SetIsEnabled sets field value.
func (o *ApplicationSecurityDataScannerAttributes) SetIsEnabled(v bool) {
	o.IsEnabled = v
}

// GetKey returns the Key field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerAttributes) GetKey() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Key == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Key
}

// GetKeyOk returns a tuple with the Key field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetKeyOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Key == nil {
		return nil, false
	}
	return o.Key, true
}

// HasKey returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerAttributes) HasKey() bool {
	return o != nil && o.Key != nil
}

// SetKey gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Key field.
func (o *ApplicationSecurityDataScannerAttributes) SetKey(v ApplicationSecurityDataScannerCondition) {
	o.Key = &v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerAttributes) GetMetadata() ApplicationSecurityDataScannerMetadata {
	if o == nil || o.Metadata == nil {
		var ret ApplicationSecurityDataScannerMetadata
		return ret
	}
	return *o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetMetadataOk() (*ApplicationSecurityDataScannerMetadata, bool) {
	if o == nil || o.Metadata == nil {
		return nil, false
	}
	return o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerAttributes) HasMetadata() bool {
	return o != nil && o.Metadata != nil
}

// SetMetadata gets a reference to the given ApplicationSecurityDataScannerMetadata and assigns it to the Metadata field.
func (o *ApplicationSecurityDataScannerAttributes) SetMetadata(v ApplicationSecurityDataScannerMetadata) {
	o.Metadata = &v
}

// GetName returns the Name field value.
func (o *ApplicationSecurityDataScannerAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ApplicationSecurityDataScannerAttributes) SetName(v string) {
	o.Name = v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerAttributes) GetTags() ApplicationSecurityDataScannerTags {
	if o == nil || o.Tags == nil {
		var ret ApplicationSecurityDataScannerTags
		return ret
	}
	return *o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetTagsOk() (*ApplicationSecurityDataScannerTags, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerAttributes) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given ApplicationSecurityDataScannerTags and assigns it to the Tags field.
func (o *ApplicationSecurityDataScannerAttributes) SetTags(v ApplicationSecurityDataScannerTags) {
	o.Tags = &v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *ApplicationSecurityDataScannerAttributes) GetValue() ApplicationSecurityDataScannerCondition {
	if o == nil || o.Value == nil {
		var ret ApplicationSecurityDataScannerCondition
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ApplicationSecurityDataScannerAttributes) GetValueOk() (*ApplicationSecurityDataScannerCondition, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *ApplicationSecurityDataScannerAttributes) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given ApplicationSecurityDataScannerCondition and assigns it to the Value field.
func (o *ApplicationSecurityDataScannerAttributes) SetValue(v ApplicationSecurityDataScannerCondition) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ApplicationSecurityDataScannerAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["is_default"] = o.IsDefault
	toSerialize["is_enabled"] = o.IsEnabled
	if o.Key != nil {
		toSerialize["key"] = o.Key
	}
	if o.Metadata != nil {
		toSerialize["metadata"] = o.Metadata
	}
	toSerialize["name"] = o.Name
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
func (o *ApplicationSecurityDataScannerAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Description *string                                  `json:"description,omitempty"`
		IsDefault   *bool                                    `json:"is_default"`
		IsEnabled   *bool                                    `json:"is_enabled"`
		Key         *ApplicationSecurityDataScannerCondition `json:"key,omitempty"`
		Metadata    *ApplicationSecurityDataScannerMetadata  `json:"metadata,omitempty"`
		Name        *string                                  `json:"name"`
		Tags        *ApplicationSecurityDataScannerTags      `json:"tags,omitempty"`
		Value       *ApplicationSecurityDataScannerCondition `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.IsDefault == nil {
		return fmt.Errorf("required field is_default missing")
	}
	if all.IsEnabled == nil {
		return fmt.Errorf("required field is_enabled missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"description", "is_default", "is_enabled", "key", "metadata", "name", "tags", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Description = all.Description
	o.IsDefault = *all.IsDefault
	o.IsEnabled = *all.IsEnabled
	if all.Key != nil && all.Key.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Key = all.Key
	if all.Metadata != nil && all.Metadata.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Metadata = all.Metadata
	o.Name = *all.Name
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
