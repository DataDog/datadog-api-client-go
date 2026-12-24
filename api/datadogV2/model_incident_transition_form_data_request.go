// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormDataRequest Data for creating an incident transition form.
type IncidentTransitionFormDataRequest struct {
	// Attributes for creating an incident transition form.
	Attributes IncidentTransitionFormDataAttributesRequest `json:"attributes"`
	// Relationships for creating an incident transition form.
	Relationships IncidentTransitionFormRelationshipsRequest `json:"relationships"`
	// Incident transition form resource type.
	Type IncidentTransitionFormType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormDataRequest instantiates a new IncidentTransitionFormDataRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormDataRequest(attributes IncidentTransitionFormDataAttributesRequest, relationships IncidentTransitionFormRelationshipsRequest, typeVar IncidentTransitionFormType) *IncidentTransitionFormDataRequest {
	this := IncidentTransitionFormDataRequest{}
	this.Attributes = attributes
	this.Relationships = relationships
	this.Type = typeVar
	return &this
}

// NewIncidentTransitionFormDataRequestWithDefaults instantiates a new IncidentTransitionFormDataRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormDataRequestWithDefaults() *IncidentTransitionFormDataRequest {
	this := IncidentTransitionFormDataRequest{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *IncidentTransitionFormDataRequest) GetAttributes() IncidentTransitionFormDataAttributesRequest {
	if o == nil {
		var ret IncidentTransitionFormDataAttributesRequest
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataRequest) GetAttributesOk() (*IncidentTransitionFormDataAttributesRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *IncidentTransitionFormDataRequest) SetAttributes(v IncidentTransitionFormDataAttributesRequest) {
	o.Attributes = v
}

// GetRelationships returns the Relationships field value.
func (o *IncidentTransitionFormDataRequest) GetRelationships() IncidentTransitionFormRelationshipsRequest {
	if o == nil {
		var ret IncidentTransitionFormRelationshipsRequest
		return ret
	}
	return o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataRequest) GetRelationshipsOk() (*IncidentTransitionFormRelationshipsRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Relationships, true
}

// SetRelationships sets field value.
func (o *IncidentTransitionFormDataRequest) SetRelationships(v IncidentTransitionFormRelationshipsRequest) {
	o.Relationships = v
}

// GetType returns the Type field value.
func (o *IncidentTransitionFormDataRequest) GetType() IncidentTransitionFormType {
	if o == nil {
		var ret IncidentTransitionFormType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataRequest) GetTypeOk() (*IncidentTransitionFormType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *IncidentTransitionFormDataRequest) SetType(v IncidentTransitionFormType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormDataRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["relationships"] = o.Relationships
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormDataRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *IncidentTransitionFormDataAttributesRequest `json:"attributes"`
		Relationships *IncidentTransitionFormRelationshipsRequest  `json:"relationships"`
		Type          *IncidentTransitionFormType                  `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Relationships == nil {
		return fmt.Errorf("required field relationships missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "relationships", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	if all.Relationships.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Relationships = *all.Relationships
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
