// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyConfiguration The effective configuration applied to a strategy.
type SignalGroupingStrategyConfiguration struct {
	// When the stored configuration was created.
	CreatedAt *time.Time `json:"created_at,omitempty"`
	// The user who created the stored configuration.
	CreatedBy *string `json:"created_by,omitempty"`
	// Whether the strategy uses its default configuration values.
	Default bool `json:"default"`
	// When the stored configuration was last updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty"`
	// The user who last updated the stored configuration.
	UpdatedBy *string `json:"updated_by,omitempty"`
	// An object in a strategy configuration or configuration schema.
	Values map[string]interface{} `json:"values"`
	// The stored configuration version, when an organization has customized the strategy.
	Version *int64 `json:"version,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyConfiguration instantiates a new SignalGroupingStrategyConfiguration object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyConfiguration(defaultVar bool, values map[string]interface{}) *SignalGroupingStrategyConfiguration {
	this := SignalGroupingStrategyConfiguration{}
	this.Default = defaultVar
	this.Values = values
	return &this
}

// NewSignalGroupingStrategyConfigurationWithDefaults instantiates a new SignalGroupingStrategyConfiguration object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyConfigurationWithDefaults() *SignalGroupingStrategyConfiguration {
	this := SignalGroupingStrategyConfiguration{}
	return &this
}

// GetCreatedAt returns the CreatedAt field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfiguration) GetCreatedAt() time.Time {
	if o == nil || o.CreatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.CreatedAt
}

// GetCreatedAtOk returns a tuple with the CreatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetCreatedAtOk() (*time.Time, bool) {
	if o == nil || o.CreatedAt == nil {
		return nil, false
	}
	return o.CreatedAt, true
}

// HasCreatedAt returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfiguration) HasCreatedAt() bool {
	return o != nil && o.CreatedAt != nil
}

// SetCreatedAt gets a reference to the given time.Time and assigns it to the CreatedAt field.
func (o *SignalGroupingStrategyConfiguration) SetCreatedAt(v time.Time) {
	o.CreatedAt = &v
}

// GetCreatedBy returns the CreatedBy field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfiguration) GetCreatedBy() string {
	if o == nil || o.CreatedBy == nil {
		var ret string
		return ret
	}
	return *o.CreatedBy
}

// GetCreatedByOk returns a tuple with the CreatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetCreatedByOk() (*string, bool) {
	if o == nil || o.CreatedBy == nil {
		return nil, false
	}
	return o.CreatedBy, true
}

// HasCreatedBy returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfiguration) HasCreatedBy() bool {
	return o != nil && o.CreatedBy != nil
}

// SetCreatedBy gets a reference to the given string and assigns it to the CreatedBy field.
func (o *SignalGroupingStrategyConfiguration) SetCreatedBy(v string) {
	o.CreatedBy = &v
}

// GetDefault returns the Default field value.
func (o *SignalGroupingStrategyConfiguration) GetDefault() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Default
}

// GetDefaultOk returns a tuple with the Default field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetDefaultOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Default, true
}

// SetDefault sets field value.
func (o *SignalGroupingStrategyConfiguration) SetDefault(v bool) {
	o.Default = v
}

// GetUpdatedAt returns the UpdatedAt field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfiguration) GetUpdatedAt() time.Time {
	if o == nil || o.UpdatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.UpdatedAt
}

// GetUpdatedAtOk returns a tuple with the UpdatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetUpdatedAtOk() (*time.Time, bool) {
	if o == nil || o.UpdatedAt == nil {
		return nil, false
	}
	return o.UpdatedAt, true
}

// HasUpdatedAt returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfiguration) HasUpdatedAt() bool {
	return o != nil && o.UpdatedAt != nil
}

// SetUpdatedAt gets a reference to the given time.Time and assigns it to the UpdatedAt field.
func (o *SignalGroupingStrategyConfiguration) SetUpdatedAt(v time.Time) {
	o.UpdatedAt = &v
}

// GetUpdatedBy returns the UpdatedBy field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfiguration) GetUpdatedBy() string {
	if o == nil || o.UpdatedBy == nil {
		var ret string
		return ret
	}
	return *o.UpdatedBy
}

// GetUpdatedByOk returns a tuple with the UpdatedBy field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetUpdatedByOk() (*string, bool) {
	if o == nil || o.UpdatedBy == nil {
		return nil, false
	}
	return o.UpdatedBy, true
}

// HasUpdatedBy returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfiguration) HasUpdatedBy() bool {
	return o != nil && o.UpdatedBy != nil
}

// SetUpdatedBy gets a reference to the given string and assigns it to the UpdatedBy field.
func (o *SignalGroupingStrategyConfiguration) SetUpdatedBy(v string) {
	o.UpdatedBy = &v
}

// GetValues returns the Values field value.
func (o *SignalGroupingStrategyConfiguration) GetValues() map[string]interface{} {
	if o == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Values
}

// GetValuesOk returns a tuple with the Values field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetValuesOk() (*map[string]interface{}, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Values, true
}

// SetValues sets field value.
func (o *SignalGroupingStrategyConfiguration) SetValues(v map[string]interface{}) {
	o.Values = v
}

// GetVersion returns the Version field value if set, zero value otherwise.
func (o *SignalGroupingStrategyConfiguration) GetVersion() int64 {
	if o == nil || o.Version == nil {
		var ret int64
		return ret
	}
	return *o.Version
}

// GetVersionOk returns a tuple with the Version field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyConfiguration) GetVersionOk() (*int64, bool) {
	if o == nil || o.Version == nil {
		return nil, false
	}
	return o.Version, true
}

// HasVersion returns a boolean if a field has been set.
func (o *SignalGroupingStrategyConfiguration) HasVersion() bool {
	return o != nil && o.Version != nil
}

// SetVersion gets a reference to the given int64 and assigns it to the Version field.
func (o *SignalGroupingStrategyConfiguration) SetVersion(v int64) {
	o.Version = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyConfiguration) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CreatedAt != nil {
		if o.CreatedAt.Nanosecond() == 0 {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["created_at"] = o.CreatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.CreatedBy != nil {
		toSerialize["created_by"] = o.CreatedBy
	}
	toSerialize["default"] = o.Default
	if o.UpdatedAt != nil {
		if o.UpdatedAt.Nanosecond() == 0 {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["updated_at"] = o.UpdatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	if o.UpdatedBy != nil {
		toSerialize["updated_by"] = o.UpdatedBy
	}
	toSerialize["values"] = o.Values
	if o.Version != nil {
		toSerialize["version"] = o.Version
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyConfiguration) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CreatedAt *time.Time              `json:"created_at,omitempty"`
		CreatedBy *string                 `json:"created_by,omitempty"`
		Default   *bool                   `json:"default"`
		UpdatedAt *time.Time              `json:"updated_at,omitempty"`
		UpdatedBy *string                 `json:"updated_by,omitempty"`
		Values    *map[string]interface{} `json:"values"`
		Version   *int64                  `json:"version,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Default == nil {
		return fmt.Errorf("required field default missing")
	}
	if all.Values == nil {
		return fmt.Errorf("required field values missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created_at", "created_by", "default", "updated_at", "updated_by", "values", "version"})
	} else {
		return err
	}
	o.CreatedAt = all.CreatedAt
	o.CreatedBy = all.CreatedBy
	o.Default = *all.Default
	o.UpdatedAt = all.UpdatedAt
	o.UpdatedBy = all.UpdatedBy
	o.Values = *all.Values
	o.Version = all.Version

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
