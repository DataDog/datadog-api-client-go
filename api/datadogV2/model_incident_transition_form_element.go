// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormElement An input that responders are prompted to fill in when the form is shown.
type IncidentTransitionFormElement struct {
	// The kind of input the form element asks for. `user_defined_field` asks for the value of an incident field; `responder_role` asks for a responder to fill a role.
	ElementType IncidentTransitionFormElementType `json:"element_type"`
	// The ID of the object the element refers to: the ID of a user-defined field of the same incident type for `user_defined_field` elements, or the ID of a user-defined or reserved role for `responder_role` elements. Reserved fields such as `state` cannot be used.
	ObjectId string `json:"object_id"`
	// Whether responders must fill in the element before changing the incident status.
	Required bool `json:"required"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormElement instantiates a new IncidentTransitionFormElement object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormElement(elementType IncidentTransitionFormElementType, objectId string, required bool) *IncidentTransitionFormElement {
	this := IncidentTransitionFormElement{}
	this.ElementType = elementType
	this.ObjectId = objectId
	this.Required = required
	return &this
}

// NewIncidentTransitionFormElementWithDefaults instantiates a new IncidentTransitionFormElement object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormElementWithDefaults() *IncidentTransitionFormElement {
	this := IncidentTransitionFormElement{}
	return &this
}

// GetElementType returns the ElementType field value.
func (o *IncidentTransitionFormElement) GetElementType() IncidentTransitionFormElementType {
	if o == nil {
		var ret IncidentTransitionFormElementType
		return ret
	}
	return o.ElementType
}

// GetElementTypeOk returns a tuple with the ElementType field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormElement) GetElementTypeOk() (*IncidentTransitionFormElementType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ElementType, true
}

// SetElementType sets field value.
func (o *IncidentTransitionFormElement) SetElementType(v IncidentTransitionFormElementType) {
	o.ElementType = v
}

// GetObjectId returns the ObjectId field value.
func (o *IncidentTransitionFormElement) GetObjectId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ObjectId
}

// GetObjectIdOk returns a tuple with the ObjectId field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormElement) GetObjectIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ObjectId, true
}

// SetObjectId sets field value.
func (o *IncidentTransitionFormElement) SetObjectId(v string) {
	o.ObjectId = v
}

// GetRequired returns the Required field value.
func (o *IncidentTransitionFormElement) GetRequired() bool {
	if o == nil {
		var ret bool
		return ret
	}
	return o.Required
}

// GetRequiredOk returns a tuple with the Required field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormElement) GetRequiredOk() (*bool, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Required, true
}

// SetRequired sets field value.
func (o *IncidentTransitionFormElement) SetRequired(v bool) {
	o.Required = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormElement) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["element_type"] = o.ElementType
	toSerialize["object_id"] = o.ObjectId
	toSerialize["required"] = o.Required

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormElement) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ElementType *IncidentTransitionFormElementType `json:"element_type"`
		ObjectId    *string                            `json:"object_id"`
		Required    *bool                              `json:"required"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ElementType == nil {
		return fmt.Errorf("required field element_type missing")
	}
	if all.ObjectId == nil {
		return fmt.Errorf("required field object_id missing")
	}
	if all.Required == nil {
		return fmt.Errorf("required field required missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"element_type", "object_id", "required"})
	} else {
		return err
	}

	hasInvalidField := false
	if !all.ElementType.IsValid() {
		hasInvalidField = true
	} else {
		o.ElementType = *all.ElementType
	}
	o.ObjectId = *all.ObjectId
	o.Required = *all.Required

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
