// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// CreateSavedFilterAttributes The fields of the saved filter to create.
type CreateSavedFilterAttributes struct {
	// How the saved filter was authored. RULES indicates rule-based authoring and LIST indicates list import. Both types return targeting rules and conditions.
	CreationType *SavedFilterCreationType `json:"creation_type,omitempty"`
	// An optional description of the saved filter.
	Description *string `json:"description,omitempty"`
	// Optional JSON metadata recording where a saved filter came from. Returned by both the create and list operations, which lets a migration tool match stored filters against its source system and skip the ones it has already imported. The serialized value must not exceed 4096 bytes.
	MigrationMetadata map[string]interface{} `json:"migration_metadata,omitempty"`
	// The name of the saved filter. Must be unique within the organization. A name that is already in use returns a 409 response.
	Name string `json:"name"`
	// Targeting rules combined with OR. Conditions within each rule are combined with AND. Must contain at least one rule. Saved filters cannot reference other saved filters, so a condition that carries a saved filter reference returns a 400 response. Feature flag allocations and experiment protocol targeting rules can both reference a saved filter.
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

// GetCreationType returns the CreationType field value if set, zero value otherwise.
func (o *CreateSavedFilterAttributes) GetCreationType() SavedFilterCreationType {
	if o == nil || o.CreationType == nil {
		var ret SavedFilterCreationType
		return ret
	}
	return *o.CreationType
}

// GetCreationTypeOk returns a tuple with the CreationType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetCreationTypeOk() (*SavedFilterCreationType, bool) {
	if o == nil || o.CreationType == nil {
		return nil, false
	}
	return o.CreationType, true
}

// HasCreationType returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasCreationType() bool {
	return o != nil && o.CreationType != nil
}

// SetCreationType gets a reference to the given SavedFilterCreationType and assigns it to the CreationType field.
func (o *CreateSavedFilterAttributes) SetCreationType(v SavedFilterCreationType) {
	o.CreationType = &v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *CreateSavedFilterAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *CreateSavedFilterAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetMigrationMetadata returns the MigrationMetadata field value if set, zero value otherwise.
func (o *CreateSavedFilterAttributes) GetMigrationMetadata() map[string]interface{} {
	if o == nil || o.MigrationMetadata == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.MigrationMetadata
}

// GetMigrationMetadataOk returns a tuple with the MigrationMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateSavedFilterAttributes) GetMigrationMetadataOk() (*map[string]interface{}, bool) {
	if o == nil || o.MigrationMetadata == nil {
		return nil, false
	}
	return &o.MigrationMetadata, true
}

// HasMigrationMetadata returns a boolean if a field has been set.
func (o *CreateSavedFilterAttributes) HasMigrationMetadata() bool {
	return o != nil && o.MigrationMetadata != nil
}

// SetMigrationMetadata gets a reference to the given map[string]interface{} and assigns it to the MigrationMetadata field.
func (o *CreateSavedFilterAttributes) SetMigrationMetadata(v map[string]interface{}) {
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
	if o.CreationType != nil {
		toSerialize["creation_type"] = o.CreationType
	}
	if o.Description != nil {
		toSerialize["description"] = o.Description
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
		CreationType      *SavedFilterCreationType           `json:"creation_type,omitempty"`
		Description       *string                            `json:"description,omitempty"`
		MigrationMetadata map[string]interface{}             `json:"migration_metadata,omitempty"`
		Name              *string                            `json:"name"`
		TargetingRules    *[]SavedFilterTargetingRuleRequest `json:"targeting_rules"`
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
	if all.CreationType != nil && !all.CreationType.IsValid() {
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
