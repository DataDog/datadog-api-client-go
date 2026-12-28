// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusDataResponse Data for an incident status.
type IncidentStatusDataResponse struct {
	// Attributes of an incident status.
	Attributes IncidentStatusDataAttributesResponse `json:"attributes"`
	// The ID of the status.
	Id uuid.UUID `json:"id"`
	// Relationships of an incident status.
	Relationships *IncidentStatusRelationshipsResponse `json:"relationships,omitempty"`
	// Incident status resource type.
	Type IncidentStatusType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentStatusDataResponse instantiates a new IncidentStatusDataResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentStatusDataResponse(attributes IncidentStatusDataAttributesResponse, id uuid.UUID, typeVar IncidentStatusType) *IncidentStatusDataResponse {
	this := IncidentStatusDataResponse{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewIncidentStatusDataResponseWithDefaults instantiates a new IncidentStatusDataResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentStatusDataResponseWithDefaults() *IncidentStatusDataResponse {
	this := IncidentStatusDataResponse{}
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *IncidentStatusDataResponse) GetAttributes() IncidentStatusDataAttributesResponse {
	if o == nil {
		var ret IncidentStatusDataAttributesResponse
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataResponse) GetAttributesOk() (*IncidentStatusDataAttributesResponse, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *IncidentStatusDataResponse) SetAttributes(v IncidentStatusDataAttributesResponse) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *IncidentStatusDataResponse) GetId() uuid.UUID {
	if o == nil {
		var ret uuid.UUID
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataResponse) GetIdOk() (*uuid.UUID, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *IncidentStatusDataResponse) SetId(v uuid.UUID) {
	o.Id = v
}

// GetRelationships returns the Relationships field value if set, zero value otherwise.
func (o *IncidentStatusDataResponse) GetRelationships() IncidentStatusRelationshipsResponse {
	if o == nil || o.Relationships == nil {
		var ret IncidentStatusRelationshipsResponse
		return ret
	}
	return *o.Relationships
}

// GetRelationshipsOk returns a tuple with the Relationships field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataResponse) GetRelationshipsOk() (*IncidentStatusRelationshipsResponse, bool) {
	if o == nil || o.Relationships == nil {
		return nil, false
	}
	return o.Relationships, true
}

// HasRelationships returns a boolean if a field has been set.
func (o *IncidentStatusDataResponse) HasRelationships() bool {
	return o != nil && o.Relationships != nil
}

// SetRelationships gets a reference to the given IncidentStatusRelationshipsResponse and assigns it to the Relationships field.
func (o *IncidentStatusDataResponse) SetRelationships(v IncidentStatusRelationshipsResponse) {
	o.Relationships = &v
}

// GetType returns the Type field value.
func (o *IncidentStatusDataResponse) GetType() IncidentStatusType {
	if o == nil {
		var ret IncidentStatusType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *IncidentStatusDataResponse) GetTypeOk() (*IncidentStatusType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *IncidentStatusDataResponse) SetType(v IncidentStatusType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentStatusDataResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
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
func (o *IncidentStatusDataResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes    *IncidentStatusDataAttributesResponse `json:"attributes"`
		Id            *uuid.UUID                            `json:"id"`
		Relationships *IncidentStatusRelationshipsResponse  `json:"relationships,omitempty"`
		Type          *IncidentStatusType                   `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Attributes == nil {
		return fmt.Errorf("required field attributes missing")
	}
	if all.Id == nil {
		return fmt.Errorf("required field id missing")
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
	o.Id = *all.Id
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
