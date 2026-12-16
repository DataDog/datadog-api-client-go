// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentPostmortemUpdateData Incident postmortem data for an update request.
type IncidentPostmortemUpdateData struct {
	// Attributes for updating an incident postmortem.
	Attributes IncidentPostmortemUpdateAttributes `json:"attributes"`
	// The ID of the postmortem. Optional; the postmortem is identified by the incident in the path.
	Id *string `json:"id,omitempty"`
	// Incident postmortem resource type.
	Type IncidentPostmortemType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentPostmortemUpdateData instantiates a new IncidentPostmortemUpdateData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentPostmortemUpdateData(attributes IncidentPostmortemUpdateAttributes, typeVar IncidentPostmortemType) *IncidentPostmortemUpdateData {
	this := IncidentPostmortemUpdateData{}
	this.Attributes = attributes
	this.Type = typeVar
	return &this
}

// NewIncidentPostmortemUpdateDataWithDefaults instantiates a new IncidentPostmortemUpdateData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentPostmortemUpdateDataWithDefaults() *IncidentPostmortemUpdateData {
	this := IncidentPostmortemUpdateData{}
	var typeVar IncidentPostmortemType = INCIDENTPOSTMORTEMTYPE_INCIDENT_POSTMORTEMS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *IncidentPostmortemUpdateData) GetAttributes() IncidentPostmortemUpdateAttributes {
	if o == nil {
		var ret IncidentPostmortemUpdateAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemUpdateData) GetAttributesOk() (*IncidentPostmortemUpdateAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *IncidentPostmortemUpdateData) SetAttributes(v IncidentPostmortemUpdateAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value if set, zero value otherwise.
func (o *IncidentPostmortemUpdateData) GetId() string {
	if o == nil || o.Id == nil {
		var ret string
		return ret
	}
	return *o.Id
}

// GetIdOk returns a tuple with the Id field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemUpdateData) GetIdOk() (*string, bool) {
	if o == nil || o.Id == nil {
		return nil, false
	}
	return o.Id, true
}

// HasId returns a boolean if a field has been set.
func (o *IncidentPostmortemUpdateData) HasId() bool {
	return o != nil && o.Id != nil
}

// SetId gets a reference to the given string and assigns it to the Id field.
func (o *IncidentPostmortemUpdateData) SetId(v string) {
	o.Id = &v
}

// GetType returns the Type field value.
func (o *IncidentPostmortemUpdateData) GetType() IncidentPostmortemType {
	if o == nil {
		var ret IncidentPostmortemType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemUpdateData) GetTypeOk() (*IncidentPostmortemType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *IncidentPostmortemUpdateData) SetType(v IncidentPostmortemType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentPostmortemUpdateData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	if o.Id != nil {
		toSerialize["id"] = o.Id
	}
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentPostmortemUpdateData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *IncidentPostmortemUpdateAttributes `json:"attributes"`
		Id         *string                             `json:"id,omitempty"`
		Type       *IncidentPostmortemType             `json:"type"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
	o.Id = all.Id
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
