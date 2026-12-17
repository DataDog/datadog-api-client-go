// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyViolationGroupAttributes A group of violations of a configuration policy.
type ConfigurationPolicyViolationGroupAttributes struct {
	// When the violations in this group were last evaluated.
	EvaluatedAt *time.Time `json:"evaluated_at,omitempty"`
	// The user ID or team ID the group is keyed by, depending on `group_by`.
	GroupKey string `json:"group_key"`
	// The team IDs (when grouped by user) or user IDs (when grouped by team) in violation.
	GroupValues []string `json:"group_values"`
	// The kind of resource in violation.
	ResourceType string `json:"resource_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyViolationGroupAttributes instantiates a new ConfigurationPolicyViolationGroupAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyViolationGroupAttributes(groupKey string, groupValues []string, resourceType string) *ConfigurationPolicyViolationGroupAttributes {
	this := ConfigurationPolicyViolationGroupAttributes{}
	this.GroupKey = groupKey
	this.GroupValues = groupValues
	this.ResourceType = resourceType
	return &this
}

// NewConfigurationPolicyViolationGroupAttributesWithDefaults instantiates a new ConfigurationPolicyViolationGroupAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyViolationGroupAttributesWithDefaults() *ConfigurationPolicyViolationGroupAttributes {
	this := ConfigurationPolicyViolationGroupAttributes{}
	return &this
}

// GetEvaluatedAt returns the EvaluatedAt field value if set, zero value otherwise.
func (o *ConfigurationPolicyViolationGroupAttributes) GetEvaluatedAt() time.Time {
	if o == nil || o.EvaluatedAt == nil {
		var ret time.Time
		return ret
	}
	return *o.EvaluatedAt
}

// GetEvaluatedAtOk returns a tuple with the EvaluatedAt field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyViolationGroupAttributes) GetEvaluatedAtOk() (*time.Time, bool) {
	if o == nil || o.EvaluatedAt == nil {
		return nil, false
	}
	return o.EvaluatedAt, true
}

// HasEvaluatedAt returns a boolean if a field has been set.
func (o *ConfigurationPolicyViolationGroupAttributes) HasEvaluatedAt() bool {
	return o != nil && o.EvaluatedAt != nil
}

// SetEvaluatedAt gets a reference to the given time.Time and assigns it to the EvaluatedAt field.
func (o *ConfigurationPolicyViolationGroupAttributes) SetEvaluatedAt(v time.Time) {
	o.EvaluatedAt = &v
}

// GetGroupKey returns the GroupKey field value.
func (o *ConfigurationPolicyViolationGroupAttributes) GetGroupKey() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.GroupKey
}

// GetGroupKeyOk returns a tuple with the GroupKey field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyViolationGroupAttributes) GetGroupKeyOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupKey, true
}

// SetGroupKey sets field value.
func (o *ConfigurationPolicyViolationGroupAttributes) SetGroupKey(v string) {
	o.GroupKey = v
}

// GetGroupValues returns the GroupValues field value.
func (o *ConfigurationPolicyViolationGroupAttributes) GetGroupValues() []string {
	if o == nil {
		var ret []string
		return ret
	}
	return o.GroupValues
}

// GetGroupValuesOk returns a tuple with the GroupValues field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyViolationGroupAttributes) GetGroupValuesOk() (*[]string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.GroupValues, true
}

// SetGroupValues sets field value.
func (o *ConfigurationPolicyViolationGroupAttributes) SetGroupValues(v []string) {
	o.GroupValues = v
}

// GetResourceType returns the ResourceType field value.
func (o *ConfigurationPolicyViolationGroupAttributes) GetResourceType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ResourceType
}

// GetResourceTypeOk returns a tuple with the ResourceType field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyViolationGroupAttributes) GetResourceTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceType, true
}

// SetResourceType sets field value.
func (o *ConfigurationPolicyViolationGroupAttributes) SetResourceType(v string) {
	o.ResourceType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyViolationGroupAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.EvaluatedAt != nil {
		if o.EvaluatedAt.Nanosecond() == 0 {
			toSerialize["evaluated_at"] = o.EvaluatedAt.Format("2006-01-02T15:04:05Z07:00")
		} else {
			toSerialize["evaluated_at"] = o.EvaluatedAt.Format("2006-01-02T15:04:05.000Z07:00")
		}
	}
	toSerialize["group_key"] = o.GroupKey
	toSerialize["group_values"] = o.GroupValues
	toSerialize["resource_type"] = o.ResourceType

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyViolationGroupAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		EvaluatedAt  *time.Time `json:"evaluated_at,omitempty"`
		GroupKey     *string    `json:"group_key"`
		GroupValues  *[]string  `json:"group_values"`
		ResourceType *string    `json:"resource_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.GroupKey == nil {
		return fmt.Errorf("required field group_key missing")
	}
	if all.GroupValues == nil {
		return fmt.Errorf("required field group_values missing")
	}
	if all.ResourceType == nil {
		return fmt.Errorf("required field resource_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"evaluated_at", "group_key", "group_values", "resource_type"})
	} else {
		return err
	}
	o.EvaluatedAt = all.EvaluatedAt
	o.GroupKey = *all.GroupKey
	o.GroupValues = *all.GroupValues
	o.ResourceType = *all.ResourceType

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
