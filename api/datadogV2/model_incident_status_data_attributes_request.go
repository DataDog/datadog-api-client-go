// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusDataAttributesRequest Attributes for creating an incident status.
type IncidentStatusDataAttributesRequest struct {
	// The lifecycle category of the status. Incidents in a `live` status are ongoing; incidents in a `resolved` or `completed` status are no longer ongoing.
	Category IncidentStatusCategory `json:"category"`
	// The color used to display the status.
	Color IncidentStatusColor `json:"color"`
	// A description of the status.
	Description datadog.NullableString `json:"description,omitempty"`
	// Whether the status can be selected for incidents. Defaults to `true`.
	Enabled *bool `json:"enabled,omitempty"`
	// Whether new incidents of this incident type start in this status. Setting this to `true` makes the previous default status non-default.
	IsDefault *bool `json:"is_default,omitempty"`
	// The name of the status. Must be unique within the incident type.
	Name string `json:"name"`
	// A decimal number, as a string, that sets the position of the status within its category. If omitted, the status is placed after the existing statuses in its category.
	Ordinal *string `json:"ordinal,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentStatusDataAttributesRequest instantiates a new IncidentStatusDataAttributesRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentStatusDataAttributesRequest(category IncidentStatusCategory, color IncidentStatusColor, name string) *IncidentStatusDataAttributesRequest {
	this := IncidentStatusDataAttributesRequest{}
	this.Category = category
	this.Color = color
	this.Name = name
	return &this
}

// NewIncidentStatusDataAttributesRequestWithDefaults instantiates a new IncidentStatusDataAttributesRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentStatusDataAttributesRequestWithDefaults() *IncidentStatusDataAttributesRequest {
	this := IncidentStatusDataAttributesRequest{}
	return &this
}

// GetCategory returns the Category field value.
func (o *IncidentStatusDataAttributesRequest) GetCategory() IncidentStatusCategory {
	if o == nil {
		var ret IncidentStatusCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetCategoryOk() (*IncidentStatusCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *IncidentStatusDataAttributesRequest) SetCategory(v IncidentStatusCategory) {
	o.Category = v
}

// GetColor returns the Color field value.
func (o *IncidentStatusDataAttributesRequest) GetColor() IncidentStatusColor {
	if o == nil {
		var ret IncidentStatusColor
		return ret
	}
	return o.Color
}

// GetColorOk returns a tuple with the Color field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetColorOk() (*IncidentStatusColor, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Color, true
}

// SetColor sets field value.
func (o *IncidentStatusDataAttributesRequest) SetColor(v IncidentStatusColor) {
	o.Color = v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *IncidentStatusDataAttributesRequest) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *IncidentStatusDataAttributesRequest) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesRequest) HasDescription() bool {
	return o != nil && o.Description.IsSet()
}

// SetDescription gets a reference to the given datadog.NullableString and assigns it to the Description field.
func (o *IncidentStatusDataAttributesRequest) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil.
func (o *IncidentStatusDataAttributesRequest) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil.
func (o *IncidentStatusDataAttributesRequest) UnsetDescription() {
	o.Description.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *IncidentStatusDataAttributesRequest) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesRequest) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *IncidentStatusDataAttributesRequest) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetIsDefault returns the IsDefault field value if set, zero value otherwise.
func (o *IncidentStatusDataAttributesRequest) GetIsDefault() bool {
	if o == nil || o.IsDefault == nil {
		var ret bool
		return ret
	}
	return *o.IsDefault
}

// GetIsDefaultOk returns a tuple with the IsDefault field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetIsDefaultOk() (*bool, bool) {
	if o == nil || o.IsDefault == nil {
		return nil, false
	}
	return o.IsDefault, true
}

// HasIsDefault returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesRequest) HasIsDefault() bool {
	return o != nil && o.IsDefault != nil
}

// SetIsDefault gets a reference to the given bool and assigns it to the IsDefault field.
func (o *IncidentStatusDataAttributesRequest) SetIsDefault(v bool) {
	o.IsDefault = &v
}

// GetName returns the Name field value.
func (o *IncidentStatusDataAttributesRequest) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *IncidentStatusDataAttributesRequest) SetName(v string) {
	o.Name = v
}

// GetOrdinal returns the Ordinal field value if set, zero value otherwise.
func (o *IncidentStatusDataAttributesRequest) GetOrdinal() string {
	if o == nil || o.Ordinal == nil {
		var ret string
		return ret
	}
	return *o.Ordinal
}

// GetOrdinalOk returns a tuple with the Ordinal field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesRequest) GetOrdinalOk() (*string, bool) {
	if o == nil || o.Ordinal == nil {
		return nil, false
	}
	return o.Ordinal, true
}

// HasOrdinal returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesRequest) HasOrdinal() bool {
	return o != nil && o.Ordinal != nil
}

// SetOrdinal gets a reference to the given string and assigns it to the Ordinal field.
func (o *IncidentStatusDataAttributesRequest) SetOrdinal(v string) {
	o.Ordinal = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentStatusDataAttributesRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["category"] = o.Category
	toSerialize["color"] = o.Color
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.IsDefault != nil {
		toSerialize["is_default"] = o.IsDefault
	}
	toSerialize["name"] = o.Name
	if o.Ordinal != nil {
		toSerialize["ordinal"] = o.Ordinal
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentStatusDataAttributesRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Category    *IncidentStatusCategory `json:"category"`
		Color       *IncidentStatusColor    `json:"color"`
		Description datadog.NullableString  `json:"description,omitempty"`
		Enabled     *bool                   `json:"enabled,omitempty"`
		IsDefault   *bool                   `json:"is_default,omitempty"`
		Name        *string                 `json:"name"`
		Ordinal     *string                 `json:"ordinal,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Category == nil {
		return fmt.Errorf("required field category missing")
	}
	if all.Color == nil {
		return fmt.Errorf("required field color missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"category", "color", "description", "enabled", "is_default", "name", "ordinal"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Category.IsValid() {
		hasInvalidField = true
	} else {
		o.Category = *all.Category
	}
	if !all.Color.IsValid() {
		hasInvalidField = true
	} else {
		o.Color = *all.Color
	}
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.IsDefault = all.IsDefault
	o.Name = *all.Name
	o.Ordinal = all.Ordinal

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
