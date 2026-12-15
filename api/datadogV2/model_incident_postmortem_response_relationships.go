// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentPostmortemResponseRelationships Relationships of an incident postmortem.
type IncidentPostmortemResponseRelationships struct {
	// Relationship to incident.
	Incident RelationshipToIncident `json:"incident"`
	// Relationship to user.
	LastModifiedByUser RelationshipToUser `json:"last_modified_by_user"`
	// Relationship to the incident responder who owns the postmortem.
	PostmortemOwnerResponder IncidentPostmortemOwnerResponderRelationship `json:"postmortem_owner_responder"`
	// Relationship to user.
	PostmortemOwnerUser NullableNullableRelationshipToUser `json:"postmortem_owner_user"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentPostmortemResponseRelationships instantiates a new IncidentPostmortemResponseRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentPostmortemResponseRelationships(incident RelationshipToIncident, lastModifiedByUser RelationshipToUser, postmortemOwnerResponder IncidentPostmortemOwnerResponderRelationship, postmortemOwnerUser NullableNullableRelationshipToUser) *IncidentPostmortemResponseRelationships {
	this := IncidentPostmortemResponseRelationships{}
	this.Incident = incident
	this.LastModifiedByUser = lastModifiedByUser
	this.PostmortemOwnerResponder = postmortemOwnerResponder
	this.PostmortemOwnerUser = postmortemOwnerUser
	return &this
}

// NewIncidentPostmortemResponseRelationshipsWithDefaults instantiates a new IncidentPostmortemResponseRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentPostmortemResponseRelationshipsWithDefaults() *IncidentPostmortemResponseRelationships {
	this := IncidentPostmortemResponseRelationships{}
	return &this
}

// GetIncident returns the Incident field value.
func (o *IncidentPostmortemResponseRelationships) GetIncident() RelationshipToIncident {
	if o == nil {
		var ret RelationshipToIncident
		return ret
	}
	return o.Incident
}

// GetIncidentOk returns a tuple with the Incident field value
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemResponseRelationships) GetIncidentOk() (*RelationshipToIncident, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Incident, true
}

// SetIncident sets field value.
func (o *IncidentPostmortemResponseRelationships) SetIncident(v RelationshipToIncident) {
	o.Incident = v
}

// GetLastModifiedByUser returns the LastModifiedByUser field value.
func (o *IncidentPostmortemResponseRelationships) GetLastModifiedByUser() RelationshipToUser {
	if o == nil {
		var ret RelationshipToUser
		return ret
	}
	return o.LastModifiedByUser
}

// GetLastModifiedByUserOk returns a tuple with the LastModifiedByUser field value
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemResponseRelationships) GetLastModifiedByUserOk() (*RelationshipToUser, bool) {
	if o == nil {
		return nil, false
	}
	return &o.LastModifiedByUser, true
}

// SetLastModifiedByUser sets field value.
func (o *IncidentPostmortemResponseRelationships) SetLastModifiedByUser(v RelationshipToUser) {
	o.LastModifiedByUser = v
}

// GetPostmortemOwnerResponder returns the PostmortemOwnerResponder field value.
func (o *IncidentPostmortemResponseRelationships) GetPostmortemOwnerResponder() IncidentPostmortemOwnerResponderRelationship {
	if o == nil {
		var ret IncidentPostmortemOwnerResponderRelationship
		return ret
	}
	return o.PostmortemOwnerResponder
}

// GetPostmortemOwnerResponderOk returns a tuple with the PostmortemOwnerResponder field value
// and a boolean to check if the value has been set.
func (o *IncidentPostmortemResponseRelationships) GetPostmortemOwnerResponderOk() (*IncidentPostmortemOwnerResponderRelationship, bool) {
	if o == nil {
		return nil, false
	}
	return &o.PostmortemOwnerResponder, true
}

// SetPostmortemOwnerResponder sets field value.
func (o *IncidentPostmortemResponseRelationships) SetPostmortemOwnerResponder(v IncidentPostmortemOwnerResponderRelationship) {
	o.PostmortemOwnerResponder = v
}

// GetPostmortemOwnerUser returns the PostmortemOwnerUser field value.
// If the value is explicit nil, the zero value for NullableRelationshipToUser will be returned.
func (o *IncidentPostmortemResponseRelationships) GetPostmortemOwnerUser() NullableRelationshipToUser {
	if o == nil || o.PostmortemOwnerUser.Get() == nil {
		var ret NullableRelationshipToUser
		return ret
	}
	return *o.PostmortemOwnerUser.Get()
}

// GetPostmortemOwnerUserOk returns a tuple with the PostmortemOwnerUser field value
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *IncidentPostmortemResponseRelationships) GetPostmortemOwnerUserOk() (*NullableRelationshipToUser, bool) {
	if o == nil {
		return nil, false
	}
	return o.PostmortemOwnerUser.Get(), o.PostmortemOwnerUser.IsSet()
}

// SetPostmortemOwnerUser sets field value.
func (o *IncidentPostmortemResponseRelationships) SetPostmortemOwnerUser(v NullableRelationshipToUser) {
	o.PostmortemOwnerUser.Set(&v)
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentPostmortemResponseRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["incident"] = o.Incident
	toSerialize["last_modified_by_user"] = o.LastModifiedByUser
	toSerialize["postmortem_owner_responder"] = o.PostmortemOwnerResponder
	toSerialize["postmortem_owner_user"] = o.PostmortemOwnerUser.Get()

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentPostmortemResponseRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Incident                 *RelationshipToIncident                       `json:"incident"`
		LastModifiedByUser       *RelationshipToUser                           `json:"last_modified_by_user"`
		PostmortemOwnerResponder *IncidentPostmortemOwnerResponderRelationship `json:"postmortem_owner_responder"`
		PostmortemOwnerUser      NullableNullableRelationshipToUser            `json:"postmortem_owner_user"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Incident == nil {
		return fmt.Errorf("required field incident missing")
	}
	if all.LastModifiedByUser == nil {
		return fmt.Errorf("required field last_modified_by_user missing")
	}
	if all.PostmortemOwnerResponder == nil {
		return fmt.Errorf("required field postmortem_owner_responder missing")
	}
	if !all.PostmortemOwnerUser.IsSet() {
		return fmt.Errorf("required field postmortem_owner_user missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"incident", "last_modified_by_user", "postmortem_owner_responder", "postmortem_owner_user"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Incident.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Incident = *all.Incident
	if all.LastModifiedByUser.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.LastModifiedByUser = *all.LastModifiedByUser
	if all.PostmortemOwnerResponder.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.PostmortemOwnerResponder = *all.PostmortemOwnerResponder
	o.PostmortemOwnerUser = all.PostmortemOwnerUser

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
