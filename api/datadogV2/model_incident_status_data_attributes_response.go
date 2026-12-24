// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusDataAttributesResponse Attributes of an incident status.
type IncidentStatusDataAttributesResponse struct {
	// Timestamp when the status was deleted. Only set on deleted statuses.
	ArchivedAt datadog.NullableTime `json:"archived_at,omitempty"`
	// The lifecycle category of the status. Incidents in a `live` status are ongoing; incidents in a `resolved` or `completed` status are no longer ongoing.
	Category IncidentStatusCategory `json:"category"`
	// The color used to display the status.
	Color IncidentStatusColor `json:"color"`
	// Timestamp when the status was created.
	CreatedAt time.Time `json:"created_at"`
	// A description of the status.
	Description datadog.NullableString `json:"description,omitempty"`
	// The display name of the status, derived from the name.
	DisplayName string `json:"display_name"`
	// Whether the status can be selected for incidents.
	Enabled bool `json:"enabled"`
	// Whether new incidents of this incident type start in this status.
	IsDefault bool `json:"is_default"`
	// Timestamp when the status was last modified.
	ModifiedAt time.Time `json:"modified_at"`
	// The name of the status. Unique within an incident type.
	Name string `json:"name"`
	// A decimal number, as a string, that sets the position of the status within its category. Statuses are sorted by ascending ordinal.
	Ordinal *string `json:"ordinal,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentStatusDataAttributesResponse instantiates a new IncidentStatusDataAttributesResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentStatusDataAttributesResponse(category IncidentStatusCategory, color IncidentStatusColor, createdAt time.Time, displayName string, enabled bool, isDefault bool, modifiedAt time.Time, name string) *IncidentStatusDataAttributesResponse {
	this := IncidentStatusDataAttributesResponse{}
	this.Category = category
	this.Color = color
	this.CreatedAt = createdAt
	this.DisplayName = displayName
	this.Enabled = enabled
	this.IsDefault = isDefault
	this.ModifiedAt = modifiedAt
	this.Name = name
	return &this
}

// NewIncidentStatusDataAttributesResponseWithDefaults instantiates a new IncidentStatusDataAttributesResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentStatusDataAttributesResponseWithDefaults() *IncidentStatusDataAttributesResponse {
	this := IncidentStatusDataAttributesResponse{}
	return &this
}

// GetArchivedAt returns the ArchivedAt field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *IncidentStatusDataAttributesResponse) GetArchivedAt() time.Time {
	if o == nil || o.ArchivedAt.Get() == nil {
		var ret time.Time
		return ret
	}
	return *o.ArchivedAt.Get()
}

// GetArchivedAtOk returns a tuple with the ArchivedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *IncidentStatusDataAttributesResponse) GetArchivedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return o.ArchivedAt.Get(), o.ArchivedAt.IsSet()
}

// HasArchivedAt returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesResponse) HasArchivedAt() bool {
	return o != nil && o.ArchivedAt.IsSet()
}

// SetArchivedAt gets a reference to the given datadog.NullableTime and assigns it to the ArchivedAt field.
func (o *IncidentStatusDataAttributesResponse) SetArchivedAt(v time.Time) {
	o.ArchivedAt.Set(&v)
}

// SetArchivedAtNil sets the value for ArchivedAt to be an explicit nil.
func (o *IncidentStatusDataAttributesResponse) SetArchivedAtNil() {
	o.ArchivedAt.Set(nil)
}

// UnsetArchivedAt ensures that no value is present for ArchivedAt, not even an explicit nil.
func (o *IncidentStatusDataAttributesResponse) UnsetArchivedAt() {
	o.ArchivedAt.Unset()
}

// GetCategory returns the Category field value.
func (o *IncidentStatusDataAttributesResponse) GetCategory() IncidentStatusCategory {
	if o == nil {
		var ret IncidentStatusCategory
		return ret
	}
	return o.Category
}

// GetCategoryOk returns a tuple with the Category field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetCategoryOk() (*IncidentStatusCategory, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Category, true
}

// SetCategory sets field value.
func (o *IncidentStatusDataAttributesResponse) SetCategory(v IncidentStatusCategory) {
	o.Category = v
}

// GetColor returns the Color field value.
func (o *IncidentStatusDataAttributesResponse) GetColor() IncidentStatusColor {
	if o == nil {
		var ret IncidentStatusColor
		return ret
	}
	return o.Color
}

// GetColorOk returns a tuple with the Color field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetColorOk() (*IncidentStatusColor, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Color, true
}

// SetColor sets field value.
func (o *IncidentStatusDataAttributesResponse) SetColor(v IncidentStatusColor) {
	o.Color = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *IncidentStatusDataAttributesResponse) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *IncidentStatusDataAttributesResponse) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *IncidentStatusDataAttributesResponse) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *IncidentStatusDataAttributesResponse) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesResponse) HasDescription() bool {
	return o != nil && o.Description.IsSet()
}

// SetDescription gets a reference to the given datadog.NullableString and assigns it to the Description field.
func (o *IncidentStatusDataAttributesResponse) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil.
func (o *IncidentStatusDataAttributesResponse) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil.
func (o *IncidentStatusDataAttributesResponse) UnsetDescription() {
	o.Description.Unset()
}

// GetDisplayName returns the DisplayName field value.
func (o *IncidentStatusDataAttributesResponse) GetDisplayName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DisplayName
}

// GetDisplayNameOk returns a tuple with the DisplayName field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetDisplayNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DisplayName, true
}

// SetDisplayName sets field value.
func (o *IncidentStatusDataAttributesResponse) SetDisplayName(v string) {
	o.DisplayName = v
}

// GetEnabled returns the Enabled field value.
func (o *IncidentStatusDataAttributesResponse) GetEnabled() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetEnabledOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Enabled, true
}

// SetEnabled sets field value.
func (o *IncidentStatusDataAttributesResponse) SetEnabled(v bool) {
	o.Enabled = v
}

// GetIsDefault returns the IsDefault field value.
func (o *IncidentStatusDataAttributesResponse) GetIsDefault() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.IsDefault
}

// GetIsDefaultOk returns a tuple with the IsDefault field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetIsDefaultOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IsDefault, true
}

// SetIsDefault sets field value.
func (o *IncidentStatusDataAttributesResponse) SetIsDefault(v bool) {
	o.IsDefault = v
}

// GetModifiedAt returns the ModifiedAt field value.
func (o *IncidentStatusDataAttributesResponse) GetModifiedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.ModifiedAt
}

// GetModifiedAtOk returns a tuple with the ModifiedAt field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetModifiedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModifiedAt, true
}

// SetModifiedAt sets field value.
func (o *IncidentStatusDataAttributesResponse) SetModifiedAt(v time.Time) {
	o.ModifiedAt = v
}

// GetName returns the Name field value.
func (o *IncidentStatusDataAttributesResponse) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *IncidentStatusDataAttributesResponse) SetName(v string) {
	o.Name = v
}

// GetOrdinal returns the Ordinal field value if set, zero value otherwise.
func (o *IncidentStatusDataAttributesResponse) GetOrdinal() string {
	if o == nil || o.Ordinal == nil {
		var ret string
		return ret
	}
	return *o.Ordinal
}

// GetOrdinalOk returns a tuple with the Ordinal field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataAttributesResponse) GetOrdinalOk() (*string, bool) {
	if o == nil || o.Ordinal == nil {
		return nil, false
	}
	return o.Ordinal, true
}

// HasOrdinal returns a boolean if a field has been set.
func (o *IncidentStatusDataAttributesResponse) HasOrdinal() bool {
	return o != nil && o.Ordinal != nil
}

// SetOrdinal gets a reference to the given string and assigns it to the Ordinal field.
func (o *IncidentStatusDataAttributesResponse) SetOrdinal(v string) {
	o.Ordinal = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentStatusDataAttributesResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ArchivedAt.IsSet() {
		toSerialize["archived_at"] = o.ArchivedAt.Get()
	}
	toSerialize["category"] = o.Category
	toSerialize["color"] = o.Color
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	toSerialize["display_name"] = o.DisplayName
	toSerialize["enabled"] = o.Enabled
	toSerialize["is_default"] = o.IsDefault
	if o.ModifiedAt.Nanosecond() == 0 {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified_at"] = o.ModifiedAt.Format("2006-01-02T15:04:05.000Z07:00")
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
func (o *IncidentStatusDataAttributesResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ArchivedAt  datadog.NullableTime    `json:"archived_at,omitempty"`
		Category    *IncidentStatusCategory `json:"category"`
		Color       *IncidentStatusColor    `json:"color"`
		CreatedAt   *time.Time              `json:"created_at"`
		Description datadog.NullableString  `json:"description,omitempty"`
		DisplayName *string                 `json:"display_name"`
		Enabled     *bool                   `json:"enabled"`
		IsDefault   *bool                   `json:"is_default"`
		ModifiedAt  *time.Time              `json:"modified_at"`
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
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.DisplayName == nil {
		return fmt.Errorf("required field display_name missing")
	}
	if all.Enabled == nil {
		return fmt.Errorf("required field enabled missing")
	}
	if all.IsDefault == nil {
		return fmt.Errorf("required field is_default missing")
	}
	if all.ModifiedAt == nil {
		return fmt.Errorf("required field modified_at missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"archived_at", "category", "color", "created_at", "description", "display_name", "enabled", "is_default", "modified_at", "name", "ordinal"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ArchivedAt = all.ArchivedAt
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
	o.CreatedAt = *all.CreatedAt
	o.Description = all.Description
	o.DisplayName = *all.DisplayName
	o.Enabled = *all.Enabled
	o.IsDefault = *all.IsDefault
	o.ModifiedAt = *all.ModifiedAt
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
