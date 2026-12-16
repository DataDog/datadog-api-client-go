// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRulePrependTransformation Prepends text to a Page title or description.
type RoutingRulePrependTransformation struct {
	// The Page text field to transform.
	Field RoutingRuleTransformationField `json:"field"`
	// The non-empty text to prepend, up to 250 characters.
	String string `json:"string"`
	// Indicates that the transformation prepends text to a Page field.
	Type RoutingRulePrependTransformationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRoutingRulePrependTransformation instantiates a new RoutingRulePrependTransformation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRoutingRulePrependTransformation(field RoutingRuleTransformationField, string string, typeVar RoutingRulePrependTransformationType) *RoutingRulePrependTransformation {
	this := RoutingRulePrependTransformation{}
	this.Field = field
	this.String = string
	this.Type = typeVar
	return &this
}

// NewRoutingRulePrependTransformationWithDefaults instantiates a new RoutingRulePrependTransformation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRoutingRulePrependTransformationWithDefaults() *RoutingRulePrependTransformation {
	this := RoutingRulePrependTransformation{}
	var typeVar RoutingRulePrependTransformationType = ROUTINGRULEPREPENDTRANSFORMATIONTYPE_PREPEND
	this.Type = typeVar
	return &this
}

// GetField returns the Field field value.
func (o *RoutingRulePrependTransformation) GetField() RoutingRuleTransformationField {
	if o == nil {
		var ret RoutingRuleTransformationField
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *RoutingRulePrependTransformation) GetFieldOk() (*RoutingRuleTransformationField, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *RoutingRulePrependTransformation) SetField(v RoutingRuleTransformationField) {
	o.Field = v
}

// GetString returns the String field value.
func (o *RoutingRulePrependTransformation) GetString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.String
}

// GetStringOk returns a tuple with the String field value
// and a boolean to check if the value has been set.
func (o *RoutingRulePrependTransformation) GetStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.String, true
}

// SetString sets field value.
func (o *RoutingRulePrependTransformation) SetString(v string) {
	o.String = v
}

// GetType returns the Type field value.
func (o *RoutingRulePrependTransformation) GetType() RoutingRulePrependTransformationType {
	if o == nil {
		var ret RoutingRulePrependTransformationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RoutingRulePrependTransformation) GetTypeOk() (*RoutingRulePrependTransformationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RoutingRulePrependTransformation) SetType(v RoutingRulePrependTransformationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RoutingRulePrependTransformation) MarshalJSON() ([]byte, error) {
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
func (o *RoutingRulePrependTransformation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field  *RoutingRuleTransformationField       `json:"field"`
		String *string                               `json:"string"`
		Type   *RoutingRulePrependTransformationType `json:"type"`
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
