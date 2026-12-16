// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleReplaceTransformation Replaces a Page title or description with the specified text.
type RoutingRuleReplaceTransformation struct {
	// The Page text field to transform.
	Field RoutingRuleTransformationField `json:"field"`
	// The non-empty replacement text, up to 250 characters.
	String string `json:"string"`
	// Indicates that the transformation replaces a Page text field.
	Type RoutingRuleReplaceTransformationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRoutingRuleReplaceTransformation instantiates a new RoutingRuleReplaceTransformation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRoutingRuleReplaceTransformation(field RoutingRuleTransformationField, string string, typeVar RoutingRuleReplaceTransformationType) *RoutingRuleReplaceTransformation {
	this := RoutingRuleReplaceTransformation{}
	this.Field = field
	this.String = string
	this.Type = typeVar
	return &this
}

// NewRoutingRuleReplaceTransformationWithDefaults instantiates a new RoutingRuleReplaceTransformation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRoutingRuleReplaceTransformationWithDefaults() *RoutingRuleReplaceTransformation {
	this := RoutingRuleReplaceTransformation{}
	var typeVar RoutingRuleReplaceTransformationType = ROUTINGRULEREPLACETRANSFORMATIONTYPE_REPLACE
	this.Type = typeVar
	return &this
}

// GetField returns the Field field value.
func (o *RoutingRuleReplaceTransformation) GetField() RoutingRuleTransformationField {
	if o == nil {
		var ret RoutingRuleTransformationField
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleReplaceTransformation) GetFieldOk() (*RoutingRuleTransformationField, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *RoutingRuleReplaceTransformation) SetField(v RoutingRuleTransformationField) {
	o.Field = v
}

// GetString returns the String field value.
func (o *RoutingRuleReplaceTransformation) GetString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.String
}

// GetStringOk returns a tuple with the String field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleReplaceTransformation) GetStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.String, true
}

// SetString sets field value.
func (o *RoutingRuleReplaceTransformation) SetString(v string) {
	o.String = v
}

// GetType returns the Type field value.
func (o *RoutingRuleReplaceTransformation) GetType() RoutingRuleReplaceTransformationType {
	if o == nil {
		var ret RoutingRuleReplaceTransformationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleReplaceTransformation) GetTypeOk() (*RoutingRuleReplaceTransformationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RoutingRuleReplaceTransformation) SetType(v RoutingRuleReplaceTransformationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RoutingRuleReplaceTransformation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["string"] = o.String
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RoutingRuleReplaceTransformation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field  *RoutingRuleTransformationField       `json:"field"`
		String *string                               `json:"string"`
		Type   *RoutingRuleReplaceTransformationType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.String == nil {
		return fmt.Errorf("required field string missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "string", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Field.IsValid() {
		hasInvalidField = true
	} else {
		o.Field = *all.Field
	}
	o.String = *all.String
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
