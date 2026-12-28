// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusPatchDataAttributesRequest Attributes for updating an incident status. Omitted attributes are left unchanged. A status's name and category cannot be changed.
type IncidentStatusPatchDataAttributesRequest struct {
	// The color used to display the status.
	Color *IncidentStatusColor `json:"color,omitempty"`
	// A description of the status.
	Description datadog.NullableString `json:"description,omitempty"`
	// Whether the status can be selected for incidents. The default status must stay enabled.
	Enabled *bool `json:"enabled,omitempty"`
	// Set to `true` to make this the default status for its incident type. The previous default status becomes non-default. The default status cannot be unset directly.
	IsDefault *bool `json:"is_default,omitempty"`
	// A decimal number, as a string, that sets the position of the status within its category. To move a status between two others, use a value between their ordinals.
	Ordinal *string `json:"ordinal,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentStatusPatchDataAttributesRequest instantiates a new IncidentStatusPatchDataAttributesRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentStatusPatchDataAttributesRequest() *IncidentStatusPatchDataAttributesRequest {
	this := IncidentStatusPatchDataAttributesRequest{}
	return &this
}

// NewIncidentStatusPatchDataAttributesRequestWithDefaults instantiates a new IncidentStatusPatchDataAttributesRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentStatusPatchDataAttributesRequestWithDefaults() *IncidentStatusPatchDataAttributesRequest {
	this := IncidentStatusPatchDataAttributesRequest{}
	return &this
}

// GetColor returns the Color field value if set, zero value otherwise.
func (o *IncidentStatusPatchDataAttributesRequest) GetColor() IncidentStatusColor {
	if o == nil || o.Color == nil {
		var ret IncidentStatusColor
		return ret
	}
	return *o.Color
}

// GetColorOk returns a tuple with the Color field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusPatchDataAttributesRequest) GetColorOk() (*IncidentStatusColor, bool) {
	if o == nil || o.Color == nil {
		return nil, false
	}
	return o.Color, true
}

// HasColor returns a boolean if a field has been set.
func (o *IncidentStatusPatchDataAttributesRequest) HasColor() bool {
	return o != nil && o.Color != nil
}

// SetColor gets a reference to the given IncidentStatusColor and assigns it to the Color field.
func (o *IncidentStatusPatchDataAttributesRequest) SetColor(v IncidentStatusColor) {
	o.Color = &v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *IncidentStatusPatchDataAttributesRequest) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *IncidentStatusPatchDataAttributesRequest) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *IncidentStatusPatchDataAttributesRequest) HasDescription() bool {
	return o != nil && o.Description.IsSet()
}

// SetDescription gets a reference to the given datadog.NullableString and assigns it to the Description field.
func (o *IncidentStatusPatchDataAttributesRequest) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil.
func (o *IncidentStatusPatchDataAttributesRequest) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil.
func (o *IncidentStatusPatchDataAttributesRequest) UnsetDescription() {
	o.Description.Unset()
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *IncidentStatusPatchDataAttributesRequest) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusPatchDataAttributesRequest) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *IncidentStatusPatchDataAttributesRequest) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *IncidentStatusPatchDataAttributesRequest) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetIsDefault returns the IsDefault field value if set, zero value otherwise.
func (o *IncidentStatusPatchDataAttributesRequest) GetIsDefault() bool {
	if o == nil || o.IsDefault == nil {
		var ret bool
		return ret
	}
	return *o.IsDefault
}

// GetIsDefaultOk returns a tuple with the IsDefault field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusPatchDataAttributesRequest) GetIsDefaultOk() (*bool, bool) {
	if o == nil || o.IsDefault == nil {
		return nil, false
	}
	return o.IsDefault, true
}

// HasIsDefault returns a boolean if a field has been set.
func (o *IncidentStatusPatchDataAttributesRequest) HasIsDefault() bool {
	return o != nil && o.IsDefault != nil
}

// SetIsDefault gets a reference to the given bool and assigns it to the IsDefault field.
func (o *IncidentStatusPatchDataAttributesRequest) SetIsDefault(v bool) {
	o.IsDefault = &v
}

// GetOrdinal returns the Ordinal field value if set, zero value otherwise.
func (o *IncidentStatusPatchDataAttributesRequest) GetOrdinal() string {
	if o == nil || o.Ordinal == nil {
		var ret string
		return ret
	}
	return *o.Ordinal
}

// GetOrdinalOk returns a tuple with the Ordinal field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusPatchDataAttributesRequest) GetOrdinalOk() (*string, bool) {
	if o == nil || o.Ordinal == nil {
		return nil, false
	}
	return o.Ordinal, true
}

// HasOrdinal returns a boolean if a field has been set.
func (o *IncidentStatusPatchDataAttributesRequest) HasOrdinal() bool {
	return o != nil && o.Ordinal != nil
}

// SetOrdinal gets a reference to the given string and assigns it to the Ordinal field.
func (o *IncidentStatusPatchDataAttributesRequest) SetOrdinal(v string) {
	o.Ordinal = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentStatusPatchDataAttributesRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Color != nil {
		toSerialize["color"] = o.Color
	}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.IsDefault != nil {
		toSerialize["is_default"] = o.IsDefault
	}
	if o.Ordinal != nil {
		toSerialize["ordinal"] = o.Ordinal
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentStatusPatchDataAttributesRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Color       *IncidentStatusColor   `json:"color,omitempty"`
		Description datadog.NullableString `json:"description,omitempty"`
		Enabled     *bool                  `json:"enabled,omitempty"`
		IsDefault   *bool                  `json:"is_default,omitempty"`
		Ordinal     *string                `json:"ordinal,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"color", "description", "enabled", "is_default", "ordinal"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Color != nil && !all.Color.IsValid() {
		hasInvalidField = true
	} else {
		o.Color = all.Color
	}
	o.Description = all.Description
	o.Enabled = all.Enabled
	o.IsDefault = all.IsDefault
	o.Ordinal = all.Ordinal

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
