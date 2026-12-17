// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConfigurationPolicyUpdateRequestData Data for replacing a configuration policy.
type ConfigurationPolicyUpdateRequestData struct {
	// Attributes for creating or replacing a configuration policy. Every attribute is required; `false` and `0` are valid values.
	Attributes ConfigurationPolicyRequestAttributes `json:"attributes"`
	// The configuration policy's unique identifier. When set, it must match `policy_id` in the path.
	Id *string `json:"id,omitempty"`
	// Teams the configuration policy applies to. When omitted or empty, the policy applies to every team with routing rules.
	Relationships *ConfigurationPolicyRequestRelationships `json:"relationships,omitempty"`
	// Indicates that the resource is of type `configuration_policies`.
	Type ConfigurationPolicyType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewConfigurationPolicyUpdateRequestData instantiates a new ConfigurationPolicyUpdateRequestData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewConfigurationPolicyUpdateRequestData(attributes ConfigurationPolicyRequestAttributes, typeVar ConfigurationPolicyType) *ConfigurationPolicyUpdateRequestData {
	this := ConfigurationPolicyUpdateRequestData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewConfigurationPolicyUpdateRequestDataWithDefaults instantiates a new ConfigurationPolicyUpdateRequestData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewConfigurationPolicyUpdateRequestDataWithDefaults() *ConfigurationPolicyUpdateRequestData {
	this := ConfigurationPolicyUpdateRequestData{}
	var typeVar ConfigurationPolicyType = CONFIGURATIONPOLICYTYPE_CONFIGURATION_POLICIES
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *ConfigurationPolicyUpdateRequestData) GetAttributes() ConfigurationPolicyRequestAttributes {
	if o == nil {
		var ret ConfigurationPolicyRequestAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyUpdateRequestData) GetAttributesOk() (*ConfigurationPolicyRequestAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *ConfigurationPolicyUpdateRequestData) SetAttributes(v ConfigurationPolicyRequestAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *ConfigurationPolicyUpdateRequestData) GetId() string {
	if o == nil || o.Id == nil {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyUpdateRequestData) GetIdOk() (*string, bool) {
	if o == nil || o.Id == nil {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *ConfigurationPolicyUpdateRequestData) HasId() bool {
	return o != nil && o.Id != nil
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *ConfigurationPolicyUpdateRequestData) SetId(v string) {
	o.Id = &v
}

// GetRelationships returns the Relationships field value if set, zero value otherwise.
func (o *ConfigurationPolicyUpdateRequestData) GetRelationships() ConfigurationPolicyRequestRelationships {
	if o == nil || o.Relationships == nil {
		var ret ConfigurationPolicyRequestRelationships
		return ret
	}
	return *o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyUpdateRequestData) GetRelationshipsOk() (*ConfigurationPolicyRequestRelationships, bool) {
	if o == nil || o.Relationships == nil {
		return nil, false
	}
	return o.Relationships, true
}

// HasRelationships returns a boolean if a field has been set.
func (o *ConfigurationPolicyUpdateRequestData) HasRelationships() bool {
	return o != nil && o.Relationships != nil
}

// SetRelationships gets a reference to the given ConfigurationPolicyRequestRelationships and assigns it to the Relationships field.
func (o *ConfigurationPolicyUpdateRequestData) SetRelationships(v ConfigurationPolicyRequestRelationships) {
	o.Relationships = &v
}

// GetType returns the Type field value.
func (o *ConfigurationPolicyUpdateRequestData) GetType() ConfigurationPolicyType {
	if o == nil {
		var ret ConfigurationPolicyType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *ConfigurationPolicyUpdateRequestData) GetTypeOk() (*ConfigurationPolicyType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *ConfigurationPolicyUpdateRequestData) SetType(v ConfigurationPolicyType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o ConfigurationPolicyUpdateRequestData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	if o.Id != nil {
		toSerialize["id"] = o.Id
	}
	if o.Relationships != nil {
		toSerialize["relationships"] = o.Relationships
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *ConfigurationPolicyUpdateRequestData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *ConfigurationPolicyRequestAttributes    `json:"attributes"`
		Id            *string                                  `json:"id,omitempty"`
		Relationships *ConfigurationPolicyRequestRelationships `json:"relationships,omitempty"`
		Type          *ConfigurationPolicyType                 `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "relationships", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = all.Id
	if all.Relationships != nil && all.Relationships.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Relationships = all.Relationships
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
