// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformCreateSavedActionRequestAttributes Request attributes.
type ActionPlatformCreateSavedActionRequestAttributes struct {
	// Action display name.
	ActionDisplayName string `json:"actionDisplayName"`
	// Fully qualified action name.
	ActionFqn string `json:"actionFqn"`
	// Saved action description.
	Description *string `json:"description,omitempty"`
	// Saved action name.
	Name string `json:"name"`
	// Saved action configuration supplied on write. The integration is computed by the server.
	SnippetData ActionPlatformSavedActionRequestSnippet `json:"snippetData"`
	// Saved action visibility.
	Visibility ActionPlatformSavedActionAttributesVisibility `json:"visibility"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformCreateSavedActionRequestAttributes instantiates a new ActionPlatformCreateSavedActionRequestAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformCreateSavedActionRequestAttributes(actionDisplayName string, actionFqn string, name string, snippetData ActionPlatformSavedActionRequestSnippet, visibility ActionPlatformSavedActionAttributesVisibility) *ActionPlatformCreateSavedActionRequestAttributes {
	this := ActionPlatformCreateSavedActionRequestAttributes{}
	this.ActionDisplayName = actionDisplayName
	this.ActionFqn = actionFqn
	this.Name = name
	this.SnippetData = snippetData
	this.Visibility = visibility
	return &this
}

// NewActionPlatformCreateSavedActionRequestAttributesWithDefaults instantiates a new ActionPlatformCreateSavedActionRequestAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformCreateSavedActionRequestAttributesWithDefaults() *ActionPlatformCreateSavedActionRequestAttributes {
	this := ActionPlatformCreateSavedActionRequestAttributes{}
	return &this
}

// GetActionDisplayName returns the ActionDisplayName field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetActionDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ActionDisplayName
}

// GetActionDisplayNameOk returns a tuple with the ActionDisplayName field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetActionDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ActionDisplayName, true
}

// SetActionDisplayName sets field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetActionDisplayName(v string) {
	o.ActionDisplayName = v
}

// GetActionFqn returns the ActionFqn field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetActionFqn() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ActionFqn
}

// GetActionFqnOk returns a tuple with the ActionFqn field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetActionFqnOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ActionFqn, true
}

// SetActionFqn sets field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetActionFqn(v string) {
	o.ActionFqn = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetName(v string) {
	o.Name = v
}

// GetSnippetData returns the SnippetData field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetSnippetData() ActionPlatformSavedActionRequestSnippet {
	if o == nil {
		var ret ActionPlatformSavedActionRequestSnippet
		return ret
	}
	return o.SnippetData
}

// GetSnippetDataOk returns a tuple with the SnippetData field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetSnippetDataOk() (*ActionPlatformSavedActionRequestSnippet, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SnippetData, true
}

// SetSnippetData sets field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetSnippetData(v ActionPlatformSavedActionRequestSnippet) {
	o.SnippetData = v
}

// GetVisibility returns the Visibility field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetVisibility() ActionPlatformSavedActionAttributesVisibility {
	if o == nil {
		var ret ActionPlatformSavedActionAttributesVisibility
		return ret
	}
	return o.Visibility
}

// GetVisibilityOk returns a tuple with the Visibility field value
// and a boolean to check if the value has been set.
func (o *ActionPlatformCreateSavedActionRequestAttributes) GetVisibilityOk() (*ActionPlatformSavedActionAttributesVisibility, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Visibility, true
}

// SetVisibility sets field value.
func (o *ActionPlatformCreateSavedActionRequestAttributes) SetVisibility(v ActionPlatformSavedActionAttributesVisibility) {
	o.Visibility = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformCreateSavedActionRequestAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["actionDisplayName"] = o.ActionDisplayName
	toSerialize["actionFqn"] = o.ActionFqn
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	toSerialize["name"] = o.Name
	toSerialize["snippetData"] = o.SnippetData
	toSerialize["visibility"] = o.Visibility

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformCreateSavedActionRequestAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionDisplayName *string                                        `json:"actionDisplayName"`
		ActionFqn         *string                                        `json:"actionFqn"`
		Description       *string                                        `json:"description,omitempty"`
		Name              *string                                        `json:"name"`
		SnippetData       *ActionPlatformSavedActionRequestSnippet       `json:"snippetData"`
		Visibility        *ActionPlatformSavedActionAttributesVisibility `json:"visibility"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ActionDisplayName == nil {
		return fmt.Errorf("required field actionDisplayName missing")
	}
	if all.ActionFqn == nil {
		return fmt.Errorf("required field actionFqn missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.SnippetData == nil {
		return fmt.Errorf("required field snippetData missing")
	}
	if all.Visibility == nil {
		return fmt.Errorf("required field visibility missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actionDisplayName", "actionFqn", "description", "name", "snippetData", "visibility"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActionDisplayName = *all.ActionDisplayName
	o.ActionFqn = *all.ActionFqn
	o.Description = all.Description
	o.Name = *all.Name
	if all.SnippetData.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.SnippetData = *all.SnippetData
	if !all.Visibility.IsValid() {
		hasInvalidField = true
	} else {
		o.Visibility = *all.Visibility
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
