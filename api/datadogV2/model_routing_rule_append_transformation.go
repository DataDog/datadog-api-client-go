// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleAppendTransformation Appends text to a Page title or description.
type RoutingRuleAppendTransformation struct {
	// The Page text field to transform.
	Field RoutingRuleTransformationField `json:"field"`
	// The non-empty text to append, up to 250 characters.
	String string `json:"string"`
	// Indicates that the transformation appends text to a Page field.
	Type RoutingRuleAppendTransformationType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRoutingRuleAppendTransformation instantiates a new RoutingRuleAppendTransformation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRoutingRuleAppendTransformation(field RoutingRuleTransformationField, string string, typeVar RoutingRuleAppendTransformationType) *RoutingRuleAppendTransformation {
	this := RoutingRuleAppendTransformation{}
	this.Field = field
	this.String = string
	this.Type = typeVar
	return &this
}

// NewRoutingRuleAppendTransformationWithDefaults instantiates a new RoutingRuleAppendTransformation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRoutingRuleAppendTransformationWithDefaults() *RoutingRuleAppendTransformation {
	this := RoutingRuleAppendTransformation{}
	var typeVar RoutingRuleAppendTransformationType = ROUTINGRULEAPPENDTRANSFORMATIONTYPE_APPEND
	this.Type = typeVar
	return &this
}

// GetField returns the Field field value.
func (o *RoutingRuleAppendTransformation) GetField() RoutingRuleTransformationField {
	if o == nil {
		var ret RoutingRuleTransformationField
		return ret
	}
	return o.Field
}

// GetFieldOk returns a tuple with the Field field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleAppendTransformation) GetFieldOk() (*RoutingRuleTransformationField, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Field, true
}

// SetField sets field value.
func (o *RoutingRuleAppendTransformation) SetField(v RoutingRuleTransformationField) {
	o.Field = v
}

// GetString returns the String field value.
func (o *RoutingRuleAppendTransformation) GetString() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.String
}

// GetStringOk returns a tuple with the String field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleAppendTransformation) GetStringOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.String, true
}

// SetString sets field value.
func (o *RoutingRuleAppendTransformation) SetString(v string) {
	o.String = v
}

// GetType returns the Type field value.
func (o *RoutingRuleAppendTransformation) GetType() RoutingRuleAppendTransformationType {
	if o == nil {
		var ret RoutingRuleAppendTransformationType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *RoutingRuleAppendTransformation) GetTypeOk() (*RoutingRuleAppendTransformationType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *RoutingRuleAppendTransformation) SetType(v RoutingRuleAppendTransformationType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o RoutingRuleAppendTransformation) MarshalJSON() ([]byte, error) {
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
func (o *RoutingRuleAppendTransformation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Field  *RoutingRuleTransformationField      `json:"field"`
		String *string                              `json:"string"`
		Type   *RoutingRuleAppendTransformationType `json:"type"`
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
