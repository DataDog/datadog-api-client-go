// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// SavedFilterSummaryAttributes Saved filter details in a list response, including how many feature flags reference the filter. Targeting rules are included only when the request sets `include_rules` to true.
type SavedFilterSummaryAttributes struct {
	// The number of feature flags that are not archived and reference this saved filter in any environment, whether the flag is enabled there or not. Counts flags, not flag environments.
	ActiveFlagCount int32 `json:"active_flag_count"`
	// The time the saved filter was archived. Omitted when the filter is not archived.
	ArchivedAt *time.Time `json:"archived_at,omitempty"`
	// The time the saved filter was created.
	CreatedAt time.Time `json:"created_at"`
	// The ID of the user who created the saved filter.
	CreatedBy string `json:"created_by"`
	// How the saved filter was authored. RULES indicates rule-based authoring and LIST indicates list import. Both types return targeting rules and conditions.
	CreationType SavedFilterCreationType `json:"creation_type"`
	// A description of the saved filter. Omitted when no description is set.
	Description *string `json:"description,omitempty"`
	// Optional JSON metadata supplied by migration tools for tracking the source of a saved filter. The serialized value must not exceed 4096 bytes.
	MigrationMetadata map[string]interface{} `json:"migration_metadata,omitempty"`
	// The name of the saved filter.
	Name string `json:"name"`
	// The number of active flags that reference this saved filter in at least one enabled environment marked as production.
	ProductionFlagCount int32 `json:"production_flag_count"`
	// Targeting rules combined with OR. Included only when the request sets `include_rules` to true.
	TargetingRules []SavedFilterTargetingRule `json:"targeting_rules,omitempty"`
	// The time the saved filter was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSavedFilterSummaryAttributes instantiates a new SavedFilterSummaryAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSavedFilterSummaryAttributes(activeFlagCount int32, createdAt time.Time, createdBy string, creationType SavedFilterCreationType, name string, productionFlagCount int32, updatedAt time.Time) *SavedFilterSummaryAttributes {
	this := SavedFilterSummaryAttributes{}
	this.ActiveFlagCount = activeFlagCount
	this.CreatedAt = createdAt
	this.CreatedBy = createdBy
	this.CreationType = creationType
	this.Name = name
	this.ProductionFlagCount = productionFlagCount
	this.UpdatedAt = updatedAt
	return &this
}

// NewSavedFilterSummaryAttributesWithDefaults instantiates a new SavedFilterSummaryAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSavedFilterSummaryAttributesWithDefaults() *SavedFilterSummaryAttributes {
	this := SavedFilterSummaryAttributes{}
	return &this
}

// GetActiveFlagCount returns the ActiveFlagCount field value.
func (o *SavedFilterSummaryAttributes) GetActiveFlagCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.ActiveFlagCount
}

// GetActiveFlagCountOk returns a tuple with the ActiveFlagCount field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetActiveFlagCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ActiveFlagCount, true
}

// SetActiveFlagCount sets field value.
func (o *SavedFilterSummaryAttributes) SetActiveFlagCount(v int32) {
	o.ActiveFlagCount = v
}

// GetArchivedAt returns the ArchivedAt field value if set, zero value otherwise.
func (o *SavedFilterSummaryAttributes) GetArchivedAt() time.Time {
	if o == nil || o.ArchivedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.ArchivedAt
}

// GetArchivedAtOk returns a tuple with the ArchivedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetArchivedAtOk() (*time.Time, bool) {
	if o == nil || o.ArchivedAt == nil {
		return nil, false
	}
	return o.ArchivedAt, true
}

// HasArchivedAt returns a boolean if a field has been set.
func (o *SavedFilterSummaryAttributes) HasArchivedAt() bool {
	return o != nil && o.ArchivedAt != nil
}

// SetArchivedAt gets a reference to the given time.Time and assigns it to the ArchivedAt field.
func (o *SavedFilterSummaryAttributes) SetArchivedAt(v time.Time) {
	o.ArchivedAt = &v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SavedFilterSummaryAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SavedFilterSummaryAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value.
func (o *SavedFilterSummaryAttributes) GetCreatedBy() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedBy, true
}

// SetCreatedBy sets field value.
func (o *SavedFilterSummaryAttributes) SetCreatedBy(v string) {
	o.CreatedBy = v
}

// GetCreationType returns the CreationType field value.
func (o *SavedFilterSummaryAttributes) GetCreationType() SavedFilterCreationType {
	if o == nil {
		var ret SavedFilterCreationType
		return ret
	}
	return o.CreationType
}

// GetCreationTypeOk returns a tuple with the CreationType field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetCreationTypeOk() (*SavedFilterCreationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreationType, true
}

// SetCreationType sets field value.
func (o *SavedFilterSummaryAttributes) SetCreationType(v SavedFilterCreationType) {
	o.CreationType = v
}

// GetDescription returns the Description field value if set, zero value otherwise.
func (o *SavedFilterSummaryAttributes) GetDescription() string {
	if o == nil || o.Description == nil {
		var ret string
		return ret
	}
	return *o.Description
}

// GetDescriptionOk returns a tuple with the Description field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil || o.Description == nil {
		return nil, false
	}
	return o.Description, true
}

// HasDescription returns a boolean if a field has been set.
func (o *SavedFilterSummaryAttributes) HasDescription() bool {
	return o != nil && o.Description != nil
}

// SetDescription gets a reference to the given string and assigns it to the Description field.
func (o *SavedFilterSummaryAttributes) SetDescription(v string) {
	o.Description = &v
}

// GetMigrationMetadata returns the MigrationMetadata field value if set, zero value otherwise.
func (o *SavedFilterSummaryAttributes) GetMigrationMetadata() map[string]interface{} {
	if o == nil || o.MigrationMetadata == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.MigrationMetadata
}

// GetMigrationMetadataOk returns a tuple with the MigrationMetadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetMigrationMetadataOk() (*map[string]interface{}, bool) {
	if o == nil || o.MigrationMetadata == nil {
		return nil, false
	}
	return &o.MigrationMetadata, true
}

// HasMigrationMetadata returns a boolean if a field has been set.
func (o *SavedFilterSummaryAttributes) HasMigrationMetadata() bool {
	return o != nil && o.MigrationMetadata != nil
}

// SetMigrationMetadata gets a reference to the given map[string]interface{} and assigns it to the MigrationMetadata field.
func (o *SavedFilterSummaryAttributes) SetMigrationMetadata(v map[string]interface{}) {
	o.MigrationMetadata = v
}

// GetName returns the Name field value.
func (o *SavedFilterSummaryAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SavedFilterSummaryAttributes) SetName(v string) {
	o.Name = v
}

// GetProductionFlagCount returns the ProductionFlagCount field value.
func (o *SavedFilterSummaryAttributes) GetProductionFlagCount() int32 {
	if o == nil {
		var ret int32
		return ret
	}
	return o.ProductionFlagCount
}

// GetProductionFlagCountOk returns a tuple with the ProductionFlagCount field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetProductionFlagCountOk() (*int32, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ProductionFlagCount, true
}

// SetProductionFlagCount sets field value.
func (o *SavedFilterSummaryAttributes) SetProductionFlagCount(v int32) {
	o.ProductionFlagCount = v
}

// GetTargetingRules returns the TargetingRules field value if set, zero value otherwise.
func (o *SavedFilterSummaryAttributes) GetTargetingRules() []SavedFilterTargetingRule {
	if o == nil || o.TargetingRules == nil {
		var ret []SavedFilterTargetingRule
		return ret
	}
	return o.TargetingRules
}

// GetTargetingRulesOk returns a tuple with the TargetingRules field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetTargetingRulesOk() (*[]SavedFilterTargetingRule, bool) {
	if o == nil || o.TargetingRules == nil {
		return nil, false
	}
	return &o.TargetingRules, true
}

// HasTargetingRules returns a boolean if a field has been set.
func (o *SavedFilterSummaryAttributes) HasTargetingRules() bool {
	return o != nil && o.TargetingRules != nil
}

// SetTargetingRules gets a reference to the given []SavedFilterTargetingRule and assigns it to the TargetingRules field.
func (o *SavedFilterSummaryAttributes) SetTargetingRules(v []SavedFilterTargetingRule) {
	o.TargetingRules = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *SavedFilterSummaryAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *SavedFilterSummaryAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *SavedFilterSummaryAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SavedFilterSummaryAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["active_flag_count"] = o.ActiveFlagCount
	if o.ArchivedAt != nil {
		if o.ArchivedAt.Nanosecond() == 0 {
			toSerialize["archived_at"] = o.ArchivedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["archived_at"] = o.ArchivedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["created_by"] = o.CreatedBy
	toSerialize["creation_type"] = o.CreationType
	if o.Description != nil {
		toSerialize["description"] = o.Description
	}
	if o.MigrationMetadata != nil {
		toSerialize["migration_metadata"] = o.MigrationMetadata
	}
	toSerialize["name"] = o.Name
	toSerialize["production_flag_count"] = o.ProductionFlagCount
	if o.TargetingRules != nil {
		toSerialize["targeting_rules"] = o.TargetingRules
	}
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SavedFilterSummaryAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ActiveFlagCount     *int32                     `json:"active_flag_count"`
		ArchivedAt          *time.Time                 `json:"archived_at,omitempty"`
		CreatedAt           *time.Time                 `json:"created_at"`
		CreatedBy           *string                    `json:"created_by"`
		CreationType        *SavedFilterCreationType   `json:"creation_type"`
		Description         *string                    `json:"description,omitempty"`
		MigrationMetadata   map[string]interface{}     `json:"migration_metadata,omitempty"`
		Name                *string                    `json:"name"`
		ProductionFlagCount *int32                     `json:"production_flag_count"`
		TargetingRules      []SavedFilterTargetingRule `json:"targeting_rules,omitempty"`
		UpdatedAt           *time.Time                 `json:"updated_at"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ActiveFlagCount == nil {
		return fmt.Errorf("required field active_flag_count missing")
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.CreatedBy == nil {
		return fmt.Errorf("required field created_by missing")
	}
	if all.CreationType == nil {
		return fmt.Errorf("required field creation_type missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.ProductionFlagCount == nil {
		return fmt.Errorf("required field production_flag_count missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"active_flag_count", "archived_at", "created_at", "created_by", "creation_type", "description", "migration_metadata", "name", "production_flag_count", "targeting_rules", "updated_at"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ActiveFlagCount = *all.ActiveFlagCount
	o.ArchivedAt = all.ArchivedAt
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = *all.CreatedBy
	if !all.CreationType.IsValid() {
		hasInvalidField = true
	} else {
		o.CreationType = *all.CreationType
	}
	o.Description = all.Description
	o.MigrationMetadata = all.MigrationMetadata
	o.Name = *all.Name
	o.ProductionFlagCount = *all.ProductionFlagCount
	o.TargetingRules = all.TargetingRules
	o.UpdatedAt = *all.UpdatedAt

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
