// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleUppercaseTransformation Converts a Page title or description to uppercase.
type RoutingRuleUppercaseTransformation struct {
	// The Page text field to transform.
	Field RoutingRuleTransformationField `json:"field"`
	// Indicates that the transformation uppercases a Page text field.
	Type RoutingRuleUppercaseTransformationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRoutingRuleUppercaseTransformation instantiates a new RoutingRuleUppercaseTransformation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRoutingRuleUppercaseTransformation(field RoutingRuleTransformationField, typeVar RoutingRuleUppercaseTransformationType) *RoutingRuleUppercaseTransformation {
	this := RoutingRuleUppercaseTransformation{}
	this.Field = field
	this.Type = typeVar
	return &this
}

// NewRoutingRuleUppercaseTransformationWithDefaults instantiates a new RoutingRuleUppercaseTransformation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRoutingRuleUppercaseTransformationWithDefaults() *RoutingRuleUppercaseTransformation {
	this := RoutingRuleUppercaseTransformation{}
	var typeVar RoutingRuleUppercaseTransformationType = ROUTINGRULEUPPERCASETRANSFORMATIONTYPE_UPPERCASE
	this.Type = typeVar
	return &this
}

// GetField returns the Field field value.
func (o *RoutingRuleUppercaseTransformation) GetField() RoutingRuleTransformationField {
	if o == nil {
		var ret RoutingRuleTransformationField
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleUppercaseTransformation) GetFieldOk() (*RoutingRuleTransformationField, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *RoutingRuleUppercaseTransformation) SetField(v RoutingRuleTransformationField) {
	o.Field = v
}

// GetType returns the Type field value.
func (o *RoutingRuleUppercaseTransformation) GetType() RoutingRuleUppercaseTransformationType {
	if o == nil {
		var ret RoutingRuleUppercaseTransformationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleUppercaseTransformation) GetTypeOk() (*RoutingRuleUppercaseTransformationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RoutingRuleUppercaseTransformation) SetType(v RoutingRuleUppercaseTransformationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RoutingRuleUppercaseTransformation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["field"] = o.Field
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RoutingRuleUppercaseTransformation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field *RoutingRuleTransformationField         `json:"field"`
		Type  *RoutingRuleUppercaseTransformationType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Field == nil {
		return fmt.Errorf("required field field missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"field", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.Field.IsValid() {
		hasInvalidField = true
	} else {
		o.Field = *all.Field
	}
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
