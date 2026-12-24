// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ActionPlatformSavedActionAttributes Saved action attributes. Property names use camel case.
type ActionPlatformSavedActionAttributes struct {
	// Action display name.
	ActionDisplayName *string `json:"actionDisplayName,omitempty"`
	// Fully qualified action name.
	ActionFqn *string `json:"actionFqn,omitempty"`
	// Creation time.
	CreatedAt *time.Time `json:"createdAt,omitempty"`
	// Saved action description.
	Description *string `json:"description,omitempty"`
	// Saved action name.
	Name *string `json:"name,omitempty"`
	// Reusable action configuration.
	SnippetData *ActionPlatformSavedActionSnippet `json:"snippetData,omitempty"`
	// Last update time.
	UpdatedAt *time.Time `json:"updatedAt,omitempty"`
	// Saved action visibility.
	Visibility *ActionPlatformSavedActionAttributesVisibility `json:"visibility,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewActionPlatformSavedActionAttributes instantiates a new ActionPlatformSavedActionAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewActionPlatformSavedActionAttributes() *ActionPlatformSavedActionAttributes {
	this := ActionPlatformSavedActionAttributes{}
	return &this
}

// NewActionPlatformSavedActionAttributesWithDefaults instantiates a new ActionPlatformSavedActionAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewActionPlatformSavedActionAttributesWithDefaults() *ActionPlatformSavedActionAttributes {
	this := ActionPlatformSavedActionAttributes{}
	return &this
}

// GetActionDisplayName returns the ActionDisplayName field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetActionDisplayName() string {
	if o == nil || o.ActionDisplayName == nil {
		var ret string
		return ret
	}
	return *o.ActionDisplayName
}

// GetActionDisplayNameOk returns a tuple with the ActionDisplayName field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetActionDisplayNameOk() (*string, bool) {
	if o == nil || o.ActionDisplayName == nil {
		return nil, false
	}
	return o.ActionDisplayName, true
}

// HasActionDisplayName returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasActionDisplayName() bool {
	return o != nil && o.ActionDisplayName != nil
}

// SetActionDisplayName gets a reference to the given string and assigns it to the ActionDisplayName field.
func (o *ActionPlatformSavedActionAttributes) SetActionDisplayName(v string) {
	o.ActionDisplayName = &v
}

// GetActionFqn returns the ActionFqn field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetActionFqn() string {
	if o == nil || o.ActionFqn == nil {
		var ret string
		return ret
	}
	return *o.ActionFqn
}

// GetActionFqnOk returns a tuple with the ActionFqn field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetActionFqnOk() (*string, bool) {
	if o == nil || o.ActionFqn == nil {
		return nil, false
	}
	return o.ActionFqn, true
}

// HasActionFqn returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasActionFqn() bool {
	return o != nil && o.ActionFqn != nil
}

// SetActionFqn gets a reference to the given string and assigns it to the ActionFqn field.
func (o *ActionPlatformSavedActionAttributes) SetActionFqn(v string) {
	o.ActionFqn = &v
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *ActionPlatformSavedActionAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *ActionPlatformSavedActionAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetName returns the Name field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetName() string {
	if o == nil || o.Name == nil {
		var ret string
		return ret
	}
	return *o.Name
}

// GetNameOk returns a tuple with the Name field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetNameOk() (*string, bool) {
	if o == nil || o.Name == nil {
		return nil, false
	}
	return o.Name, true
}

// HasName returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasName() bool {
	return o != nil && o.Name != nil
}

// SetName gets a reference to the given string and assigns it to the Name field.
func (o *ActionPlatformSavedActionAttributes) SetName(v string) {
	o.Name = &v
}

// GetSnippetData returns the SnippetData field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetSnippetData() ActionPlatformSavedActionSnippet {
	if o == nil || o.SnippetData == nil {
		var ret ActionPlatformSavedActionSnippet
		return ret
	}
	return *o.SnippetData
}

// GetSnippetDataOk returns a tuple with the SnippetData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetSnippetDataOk() (*ActionPlatformSavedActionSnippet, bool) {
	if o == nil || o.SnippetData == nil {
		return nil, false
	}
	return o.SnippetData, true
}

// HasSnippetData returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasSnippetData() bool {
	return o != nil && o.SnippetData != nil
}

// SetSnippetData gets a reference to the given ActionPlatformSavedActionSnippet and assigns it to the SnippetData field.
func (o *ActionPlatformSavedActionAttributes) SetSnippetData(v ActionPlatformSavedActionSnippet) {
	o.SnippetData = &v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *ActionPlatformSavedActionAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetVisibility returns the Visibility field value if set, zero value otherwise.
func (o *ActionPlatformSavedActionAttributes) GetVisibility() ActionPlatformSavedActionAttributesVisibility {
	if o == nil || o.Visibility == nil {
		var ret ActionPlatformSavedActionAttributesVisibility
		return ret
	}
	return *o.Visibility
}

// GetVisibilityOk returns a tuple with the Visibility field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ActionPlatformSavedActionAttributes) GetVisibilityOk() (*ActionPlatformSavedActionAttributesVisibility, bool) {
	if o == nil || o.Visibility == nil {
		return nil, false
	}
	return o.Visibility, true
}

// HasVisibility returns a boolean if a field has been set.
func (o *ActionPlatformSavedActionAttributes) HasVisibility() bool {
	return o != nil && o.Visibility != nil
}

// SetVisibility gets a reference to the given ActionPlatformSavedActionAttributesVisibility and assigns it to the Visibility field.
func (o *ActionPlatformSavedActionAttributes) SetVisibility(v ActionPlatformSavedActionAttributesVisibility) {
	o.Visibility = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o ActionPlatformSavedActionAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ActionDisplayName != nil {
		toSerialize["actionDisplayName"] = o.ActionDisplayName
	}
	if o.ActionFqn != nil {
		toSerialize["actionFqn"] = o.ActionFqn
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["createdAt"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.Name != nil {
		toSerialize["name"] = o.Name
	}
	if o.SnippetData != nil {
		toSerialize["snippetData"] = o.SnippetData
	}
	if o.UpdatedAt != nil {
		if o.UpdatedAt.Nanosecond() == 0 {
			toSerialize["updatedAt"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["updatedAt"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.Visibility != nil {
		toSerialize["visibility"] = o.Visibility
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ActionPlatformSavedActionAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActionDisplayName *string                                        `json:"actionDisplayName,omitempty"`
		ActionFqn         *string                                        `json:"actionFqn,omitempty"`
		CreatedAt         *time.Time                                     `json:"createdAt,omitempty"`
		Description       *string                                        `json:"description,omitempty"`
		Name              *string                                        `json:"name,omitempty"`
		SnippetData       *ActionPlatformSavedActionSnippet              `json:"snippetData,omitempty"`
		UpdatedAt         *time.Time                                     `json:"updatedAt,omitempty"`
		Visibility        *ActionPlatformSavedActionAttributesVisibility `json:"visibility,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"actionDisplayName", "actionFqn", "createdAt", "description", "name", "snippetData", "updatedAt", "visibility"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActionDisplayName = all.ActionDisplayName
	o.ActionFqn = all.ActionFqn
	o.CreatedAt = all.CreatedAt
	o.Description = all.Description
	o.Name = all.Name
	if all.SnippetData != nil && all.SnippetData.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.SnippetData = all.SnippetData
	o.UpdatedAt = all.UpdatedAt
	if all.Visibility != nil && !all.Visibility.IsValid() {
		hasInvalidField = true
	} else {
		o.Visibility = all.Visibility
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
