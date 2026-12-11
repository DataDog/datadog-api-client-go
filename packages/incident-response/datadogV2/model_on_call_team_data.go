// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OnCallTeamData A team that has On-Call configured.
type OnCallTeamData struct {
	// Attributes of a team that has On-Call configured.
	Attributes OnCallTeamAttributes `json:"attributes"`
	// The team's unique identifier.
	Id string `json:"id"`
	// On-Call team resource type.
	Type OnCallTeamDataType `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOnCallTeamData instantiates a new OnCallTeamData object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOnCallTeamData(attributes OnCallTeamAttributes, id string, typeVar OnCallTeamDataType) *OnCallTeamData {
	this := OnCallTeamData{}
	this.Attributes = attributes
	this.Id = id
	this.Type = typeVar
	return &this
}

// NewOnCallTeamDataWithDefaults instantiates a new OnCallTeamData object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOnCallTeamDataWithDefaults() *OnCallTeamData {
	this := OnCallTeamData{}
	var typeVar OnCallTeamDataType = ONCALLTEAMDATATYPE_TEAMS
	this.Type = typeVar
	return &this
}

// GetAttributes returns the Attributes field value.
func (o *OnCallTeamData) GetAttributes() OnCallTeamAttributes {
	if o == nil {
		var ret OnCallTeamAttributes
		return ret
	}
	return o.Attributes
}

// GetAttributesOk returns a tuple with the Attributes field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamData) GetAttributesOk() (*OnCallTeamAttributes, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Attributes, true
}

// SetAttributes sets field value.
func (o *OnCallTeamData) SetAttributes(v OnCallTeamAttributes) {
	o.Attributes = v
}

// GetId returns the Id field value.
func (o *OnCallTeamData) GetId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Id
}

// GetIdOk returns a tuple with the Id field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamData) GetIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Id, true
}

// SetId sets field value.
func (o *OnCallTeamData) SetId(v string) {
	o.Id = v
}

// GetType returns the Type field value.
func (o *OnCallTeamData) GetType() OnCallTeamDataType {
	if o == nil {
		var ret OnCallTeamDataType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamData) GetTypeOk() (*OnCallTeamDataType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *OnCallTeamData) SetType(v OnCallTeamDataType) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OnCallTeamData) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["attributes"] = o.Attributes
	toSerialize["id"] = o.Id
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OnCallTeamData) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Attributes *OnCallTeamAttributes `json:"attributes"`
		Id         *string               `json:"id"`
		Type       *OnCallTeamDataType   `json:"type"`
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
		datadog.DeleteKeys(additionalProperties, &[]string{"attributes", "id", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Attributes.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Attributes = *all.Attributes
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
