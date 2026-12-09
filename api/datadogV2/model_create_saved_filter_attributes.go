// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateSavedFilterAttributes Attributes for creating a saved filter.
type CreateSavedFilterAttributes struct {
	// How the saved filter was authored. RULES indicates rule-based authoring and LIST indicates list import. Omitted, null, and empty values default to RULES.
	CreationType NullableCreateSavedFilterCreationType `json:"creation_type,omitempty"`
	// A description to store with the saved filter. Omit or send null to leave the description unset. An empty string is stored as an empty description.
	Description datadog.NullableString `json:"description,omitempty"`
	// Optional JSON metadata for client-side migration tracking. The decoded JSON representation must not exceed 4096 bytes. This metadata does not make create requests idempotent.
	MigrationMetadata interface{} `json:"migration_metadata,omitempty"`
	// The name of the saved filter. Must be nonempty and unique among non-deleted saved filters in the organization. Archived saved filters still reserve their names.
	Name string `json:"name"`
	// Targeting rules combined with OR. Conditions within each rule are combined with AND. Both LIST and RULES use this structure. Saved filters cannot reference other saved filters.
	TargetingRules []SavedFilterTargetingRuleRequest `json:"targeting_rules"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCreateSavedFilterAttributes instantiates a new CreateSavedFilterAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateSavedFilterAttributes(name string, targetingRules []SavedFilterTargetingRuleRequest) *CreateSavedFilterAttributes {
	this := CreateSavedFilterAttributes{}
	this.Name = name
	this.TargetingRules = targetingRules
	return &this
}

// NewCreateSavedFilterAttributesWithDefaults instantiates a new CreateSavedFilterAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateSavedFilterAttributesWithDefaults() *CreateSavedFilterAttributes {
	this := CreateSavedFilterAttributes{}
	return &this
}

// GetCreationType returns the CreationType field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CreateSavedFilterAttributes) GetCreationType() CreateSavedFilterCreationType {
	if o == nil || o.CreationType.Get() == nil {
		var ret CreateSavedFilterCreationType
		return ret
	}
	return *o.CreationType.Get()
}

// GetCreationTypeOk returns a tuple with the CreationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CreateSavedFilterAttributes) GetCreationTypeOk() (*CreateSavedFilterCreationType, bool) {
	if o == nil {
		return nil, false
	}
	return o.CreationType.Get(), o.CreationType.IsSet()
}

// HasCreationType returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasCreationType() bool {
	return o != nil && o.CreationType.IsSet()
}

// SetCreationType gets a reference to the given NullableCreateSavedFilterCreationType and assigns it to the CreationType field.
func (o *CreateSavedFilterAttributes) SetCreationType(v CreateSavedFilterCreationType) {
	o.CreationType.Set(&v)
}

// SetCreationTypeNil sets the value for CreationType to be an explicit nil.
func (o *CreateSavedFilterAttributes) SetCreationTypeNil() {
	o.CreationType.Set(nil)
}

// UnsetCreationType ensures that no value is present for CreationType, not even an explicit nil.
func (o *CreateSavedFilterAttributes) UnsetCreationType() {
	o.CreationType.Unset()
}

// GetDescription returns the Description field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *CreateSavedFilterAttributes) GetDescription() string {
	if o == nil || o.Description.Get() == nil {
		var ret string
		return ret
	}
	return *o.Description.Get()
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *CreateSavedFilterAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Description.Get(), o.Description.IsSet()
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasDescription() bool {
	return o != nil && o.Description.IsSet()
}

// SetDescription gets a reference to the given datadog.NullableString and assigns it to the Description field.
func (o *CreateSavedFilterAttributes) SetDescription(v string) {
	o.Description.Set(&v)
}

// SetDescriptionNil sets the value for Description to be an explicit nil.
func (o *CreateSavedFilterAttributes) SetDescriptionNil() {
	o.Description.Set(nil)
}

// UnsetDescription ensures that no value is present for Description, not even an explicit nil.
func (o *CreateSavedFilterAttributes) UnsetDescription() {
	o.Description.Unset()
}

// GetMigrationMetadata returns the MigrationMetadata field value if set, zero value otherwise.
func (o *CreateSavedFilterAttributes) GetMigrationMetadata() interface{} {
	if o == nil || o.MigrationMetadata == nil {
		var ret interface{}
		return ret
	}
	return o.MigrationMetadata
}

// GetMigrationMetadataOk returns a tuple with the MigrationMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetMigrationMetadataOk() (*interface{}, bool) {
	if o == nil || o.MigrationMetadata == nil {
		return nil, false
	}
	return &o.MigrationMetadata, true
}

// HasMigrationMetadata returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasMigrationMetadata() bool {
	return o != nil && o.MigrationMetadata != nil
}

// SetMigrationMetadata gets a reference to the given interface{} and assigns it to the MigrationMetadata field.
func (o *CreateSavedFilterAttributes) SetMigrationMetadata(v interface{}) {
	o.MigrationMetadata = v
}

// GetName returns the Name field value.
func (o *CreateSavedFilterAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *CreateSavedFilterAttributes) SetName(v string) {
	o.Name = v
}

// GetTargetingRules returns the TargetingRules field value.
func (o *CreateSavedFilterAttributes) GetTargetingRules() []SavedFilterTargetingRuleRequest {
	if o == nil {
		var ret []SavedFilterTargetingRuleRequest
		return ret
	}
	return o.TargetingRules
}

// GetTargetingRulesOk returns a tuple with the TargetingRules field value
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetTargetingRulesOk() (*[]SavedFilterTargetingRuleRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.TargetingRules, true
}

// SetTargetingRules sets field value.
func (o *CreateSavedFilterAttributes) SetTargetingRules(v []SavedFilterTargetingRuleRequest) {
	o.TargetingRules = v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateSavedFilterAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreationType.IsSet() {
		toSerialize["creation_type"] = o.CreationType.Get()
	}
	if o.Description.IsSet() {
		toSerialize["description"] = o.Description.Get()
	}
	if o.MigrationMetadata != nil {
		toSerialize["migration_metadata"] = o.MigrationMetadata
	}
	toSerialize["name"] = o.Name
	toSerialize["targeting_rules"] = o.TargetingRules

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateSavedFilterAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreationType      NullableCreateSavedFilterCreationType `json:"creation_type,omitempty"`
		Description       datadog.NullableString                `json:"description,omitempty"`
		MigrationMetadata interface{}                           `json:"migration_metadata,omitempty"`
		Name              *string                               `json:"name"`
		TargetingRules    *[]SavedFilterTargetingRuleRequest    `json:"targeting_rules"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.TargetingRules == nil {
		return fmt.Errorf("required field targeting_rules missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"creation_type", "description", "migration_metadata", "name", "targeting_rules"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.CreationType.Get() != nil && !all.CreationType.Get().IsValid() {
		hasInvalidField = true
	} else {
		o.CreationType = all.CreationType
	}
	o.Description = all.Description
	o.MigrationMetadata = all.MigrationMetadata
	o.Name = *all.Name
	o.TargetingRules = *all.TargetingRules

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
