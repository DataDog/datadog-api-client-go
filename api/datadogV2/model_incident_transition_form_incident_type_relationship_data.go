// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormIncidentTypeRelationshipData Data for the incident type relationship of a transition form.
type IncidentTransitionFormIncidentTypeRelationshipData struct {
	// The ID of the incident type.
	Id uuid.UUID `json:"id"`
	// Incident type resource type.
	Type IncidentTypeType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormIncidentTypeRelationshipData instantiates a new IncidentTransitionFormIncidentTypeRelationshipData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormIncidentTypeRelationshipData(id uuid.UUID, typeVar IncidentTypeType) *IncidentTransitionFormIncidentTypeRelationshipData {
	this := IncidentTransitionFormIncidentTypeRelationshipData{}
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewIncidentTransitionFormIncidentTypeRelationshipDataWithDefaults instantiates a new IncidentTransitionFormIncidentTypeRelationshipData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormIncidentTypeRelationshipDataWithDefaults() *IncidentTransitionFormIncidentTypeRelationshipData {
	this := IncidentTransitionFormIncidentTypeRelationshipData{}
	var typeVar IncidentTypeType = INCIDENTTYPETYPE_INCIDENT_TYPES
	this.Type = typeVar
	return &this
}

// GetId returns the Id field value.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) SetId(v uuid.UUID) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) GetType() IncidentTypeType {
	if o == nil {
		var ret IncidentTypeType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) GetTypeOk() (*IncidentTypeType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) SetType(v IncidentTypeType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormIncidentTypeRelationshipData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormIncidentTypeRelationshipData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Id   *uuid.UUID        `json:"id"`
		Type *IncidentTypeType `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Id = *all.Id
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
