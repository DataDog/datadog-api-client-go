// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyAttributes The attributes of an effective signal grouping strategy.
type SignalGroupingStrategyAttributes struct {
	// The effective configuration applied to a strategy.
	Configuration *SignalGroupingStrategyConfiguration `json:"configuration,omitempty"`
	// An object in a strategy configuration or configuration schema.
	ConfigurationSchema map[string]interface{} `json:"configuration_schema,omitempty"`
	// When the strategy was created.
	CreatedAt time.Time `json:"created_at"`
	// The user who created the user-defined strategy.
	CreatedBy *string `json:"created_by,omitempty"`
	// The resolved strategy definition.
	Definition SignalGroupingStrategyDefinition `json:"definition"`
	// A description of how the strategy groups related security signals.
	Description string `json:"description"`
	// A detailed description of how the strategy groups related security signals. May be empty when the short description is enough.
	LongDescription string `json:"long_description"`
	// The strategy name.
	Name string `json:"name"`
	// The definition of a user-defined strategy, as written by the user.
	Spec *SignalGroupingStrategySpec `json:"spec,omitempty"`
	// The source of a signal grouping strategy.
	StrategyType SignalGroupingStrategyType `json:"strategy_type"`
	// When the strategy was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// The user who last updated the user-defined strategy.
	UpdatedBy *string `json:"updated_by,omitempty"`
	// The stored strategy version, when the strategy is user-defined.
	Version *int64 `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyAttributes instantiates a new SignalGroupingStrategyAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyAttributes(createdAt time.Time, definition SignalGroupingStrategyDefinition, description string, longDescription string, name string, strategyType SignalGroupingStrategyType, updatedAt time.Time) *SignalGroupingStrategyAttributes {
	this := SignalGroupingStrategyAttributes{}
	this.CreatedAt = createdAt
	this.Definition = definition
	this.Description = description
	this.LongDescription = longDescription
	this.Name = name
	this.StrategyType = strategyType
	this.UpdatedAt = updatedAt
	return &this
}

// NewSignalGroupingStrategyAttributesWithDefaults instantiates a new SignalGroupingStrategyAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyAttributesWithDefaults() *SignalGroupingStrategyAttributes {
	this := SignalGroupingStrategyAttributes{}
	return &this
}

// GetConfiguration returns the Configuration field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetConfiguration() SignalGroupingStrategyConfiguration {
	if o == nil || o.Configuration == nil {
		var ret SignalGroupingStrategyConfiguration
		return ret
	}
	return *o.Configuration
}

// GetConfigurationOk returns a tuple with the Configuration field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetConfigurationOk() (*SignalGroupingStrategyConfiguration, bool) {
	if o == nil || o.Configuration == nil {
		return nil, false
	}
	return o.Configuration, true
}

// HasConfiguration returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasConfiguration() bool {
	return o != nil && o.Configuration != nil
}

// SetConfiguration gets a reference to the given SignalGroupingStrategyConfiguration and assigns it to the Configuration field.
func (o *SignalGroupingStrategyAttributes) SetConfiguration(v SignalGroupingStrategyConfiguration) {
	o.Configuration = &v
}

// GetConfigurationSchema returns the ConfigurationSchema field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetConfigurationSchema() map[string]interface{} {
	if o == nil || o.ConfigurationSchema == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.ConfigurationSchema
}

// GetConfigurationSchemaOk returns a tuple with the ConfigurationSchema field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetConfigurationSchemaOk() (*map[string]interface{}, bool) {
	if o == nil || o.ConfigurationSchema == nil {
		return nil, false
	}
	return &o.ConfigurationSchema, true
}

// HasConfigurationSchema returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasConfigurationSchema() bool {
	return o != nil && o.ConfigurationSchema != nil
}

// SetConfigurationSchema gets a reference to the given map[string]interface{} and assigns it to the ConfigurationSchema field.
func (o *SignalGroupingStrategyAttributes) SetConfigurationSchema(v map[string]interface{}) {
	o.ConfigurationSchema = v
}

// GetCreatedAt returns the CreatedAt field value.
func (o *SignalGroupingStrategyAttributes) GetCreatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.CreatedAt, true
}

// SetCreatedAt sets field value.
func (o *SignalGroupingStrategyAttributes) SetCreatedAt(v time.Time) {
	o.CreatedAt = v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetCreatedBy() string {
	if o == nil || o.CreatedBy == nil {
		var ret string
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetCreatedByOk() (*string, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given string and assigns it to the CreatedBy field.
func (o *SignalGroupingStrategyAttributes) SetCreatedBy(v string) {
	o.CreatedBy = &v
}

// GetDefinition returns the Definition field value.
func (o *SignalGroupingStrategyAttributes) GetDefinition() SignalGroupingStrategyDefinition {
	if o == nil {
		var ret SignalGroupingStrategyDefinition
		return ret
	}
	return o.Definition
}

// GetDefinitionOk returns a tuple with the Definition field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetDefinitionOk() (*SignalGroupingStrategyDefinition, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Definition, true
}

// SetDefinition sets field value.
func (o *SignalGroupingStrategyAttributes) SetDefinition(v SignalGroupingStrategyDefinition) {
	o.Definition = v
}

// GetDescription returns the Description field value.
func (o *SignalGroupingStrategyAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *SignalGroupingStrategyAttributes) SetDescription(v string) {
	o.Description = v
}

// GetLongDescription returns the LongDescription field value.
func (o *SignalGroupingStrategyAttributes) GetLongDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.LongDescription
}

// GetLongDescriptionOk returns a tuple with the LongDescription field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetLongDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LongDescription, true
}

// SetLongDescription sets field value.
func (o *SignalGroupingStrategyAttributes) SetLongDescription(v string) {
	o.LongDescription = v
}

// GetName returns the Name field value.
func (o *SignalGroupingStrategyAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *SignalGroupingStrategyAttributes) SetName(v string) {
	o.Name = v
}

// GetSpec returns the Spec field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetSpec() SignalGroupingStrategySpec {
	if o == nil || o.Spec == nil {
		var ret SignalGroupingStrategySpec
		return ret
	}
	return *o.Spec
}

// GetSpecOk returns a tuple with the Spec field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetSpecOk() (*SignalGroupingStrategySpec, bool) {
	if o == nil || o.Spec == nil {
		return nil, false
	}
	return o.Spec, true
}

// HasSpec returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasSpec() bool {
	return o != nil && o.Spec != nil
}

// SetSpec gets a reference to the given SignalGroupingStrategySpec and assigns it to the Spec field.
func (o *SignalGroupingStrategyAttributes) SetSpec(v SignalGroupingStrategySpec) {
	o.Spec = &v
}

// GetStrategyType returns the StrategyType field value.
func (o *SignalGroupingStrategyAttributes) GetStrategyType() SignalGroupingStrategyType {
	if o == nil {
		var ret SignalGroupingStrategyType
		return ret
	}
	return o.StrategyType
}

// GetStrategyTypeOk returns a tuple with the StrategyType field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetStrategyTypeOk() (*SignalGroupingStrategyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StrategyType, true
}

// SetStrategyType sets field value.
func (o *SignalGroupingStrategyAttributes) SetStrategyType(v SignalGroupingStrategyType) {
	o.StrategyType = v
}

// GetUpdatedAt returns the UpdatedAt field value.
func (o *SignalGroupingStrategyAttributes) GetUpdatedAt() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.UpdatedAt, true
}

// SetUpdatedAt sets field value.
func (o *SignalGroupingStrategyAttributes) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetUpdatedBy() string {
	if o == nil || o.UpdatedBy == nil {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetUpdatedByOk() (*string, bool) {
	if o == nil || o.UpdatedBy == nil {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasUpdatedBy() bool {
	return o != nil && o.UpdatedBy != nil
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *SignalGroupingStrategyAttributes) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *SignalGroupingStrategyAttributes) GetVersion() int64 {
	if o == nil || o.Version == nil {
		var ret int64
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyAttributes) GetVersionOk() (*int64, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *SignalGroupingStrategyAttributes) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given int64 and assigns it to the Version field.
func (o *SignalGroupingStrategyAttributes) SetVersion(v int64) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Configuration != nil {
		toSerialize["configuration"] = o.Configuration
	}
	if o.ConfigurationSchema != nil {
		toSerialize["configuration_schema"] = o.ConfigurationSchema
	}
	if o.CreatedAt.Nanosecond() == 0 {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	toSerialize["definition"] = o.Definition
	toSerialize["description"] = o.Description
	toSerialize["long_description"] = o.LongDescription
	toSerialize["name"] = o.Name
	if o.Spec != nil {
		toSerialize["spec"] = o.Spec
	}
	toSerialize["strategy_type"] = o.StrategyType
	if o.UpdatedAt.Nanosecond() == 0 {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
	}
	if o.UpdatedBy != nil {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Configuration       *SignalGroupingStrategyConfiguration `json:"configuration,omitempty"`
		ConfigurationSchema map[string]interface{}               `json:"configuration_schema,omitempty"`
		CreatedAt           *time.Time                           `json:"created_at"`
		CreatedBy           *string                              `json:"created_by,omitempty"`
		Definition          *SignalGroupingStrategyDefinition    `json:"definition"`
		Description         *string                              `json:"description"`
		LongDescription     *string                              `json:"long_description"`
		Name                *string                              `json:"name"`
		Spec                *SignalGroupingStrategySpec          `json:"spec,omitempty"`
		StrategyType        *SignalGroupingStrategyType          `json:"strategy_type"`
		UpdatedAt           *time.Time                           `json:"updated_at"`
		UpdatedBy           *string                              `json:"updated_by,omitempty"`
		Version             *int64                               `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.CreatedAt == nil {
		return fmt.Errorf("required field created_at missing")
	}
	if all.Definition == nil {
		return fmt.Errorf("required field definition missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.LongDescription == nil {
		return fmt.Errorf("required field long_description missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.StrategyType == nil {
		return fmt.Errorf("required field strategy_type missing")
	}
	if all.UpdatedAt == nil {
		return fmt.Errorf("required field updated_at missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"configuration", "configuration_schema", "created_at", "created_by", "definition", "description", "long_description", "name", "spec", "strategy_type", "updated_at", "updated_by", "version"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Configuration != nil && all.Configuration.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Configuration = all.Configuration
	o.ConfigurationSchema = all.ConfigurationSchema
	o.CreatedAt = *all.CreatedAt
	o.CreatedBy = all.CreatedBy
	if all.Definition.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Definition = *all.Definition
	o.Description = *all.Description
	o.LongDescription = *all.LongDescription
	o.Name = *all.Name
	if all.Spec != nil && all.Spec.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Spec = all.Spec
	if !all.StrategyType.IsValid() {
		hasInvalidField = true
	} else {
		o.StrategyType = *all.StrategyType
	}
	o.UpdatedAt = *all.UpdatedAt
	o.UpdatedBy = all.UpdatedBy
	o.Version = all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
