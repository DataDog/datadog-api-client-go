// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OnCallTeamAttributes Attributes of a team that has On-Call configured.
type OnCallTeamAttributes struct {
	// The team's avatar. Empty if the team has no avatar.
	Avatar string `json:"avatar"`
	// The team's description. Empty if the team has no description.
	Description string `json:"description"`
	// The team's handle.
	Handle string `json:"handle"`
	// The team's name.
	Name string `json:"name"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOnCallTeamAttributes instantiates a new OnCallTeamAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOnCallTeamAttributes(avatar string, description string, handle string, name string) *OnCallTeamAttributes {
	this := OnCallTeamAttributes{}
	this.Avatar = avatar
	this.Description = description
	this.Handle = handle
	this.Name = name
	return &this
}

// NewOnCallTeamAttributesWithDefaults instantiates a new OnCallTeamAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOnCallTeamAttributesWithDefaults() *OnCallTeamAttributes {
	this := OnCallTeamAttributes{}
	return &this
}

// GetAvatar returns the Avatar field value.
func (o *OnCallTeamAttributes) GetAvatar() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Avatar
}

// GetAvatarOk returns a tuple with the Avatar field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamAttributes) GetAvatarOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Avatar, true
}

// SetAvatar sets field value.
func (o *OnCallTeamAttributes) SetAvatar(v string) {
	o.Avatar = v
}

// GetDescription returns the Description field value.
func (o *OnCallTeamAttributes) GetDescription() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Description
}

// GetDescriptionOk returns a tuple with the Description field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamAttributes) GetDescriptionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Description, true
}

// SetDescription sets field value.
func (o *OnCallTeamAttributes) SetDescription(v string) {
	o.Description = v
}

// GetHandle returns the Handle field value.
func (o *OnCallTeamAttributes) GetHandle() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Handle
}

// GetHandleOk returns a tuple with the Handle field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamAttributes) GetHandleOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Handle, true
}

// SetHandle sets field value.
func (o *OnCallTeamAttributes) SetHandle(v string) {
	o.Handle = v
}

// GetName returns the Name field value.
func (o *OnCallTeamAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *OnCallTeamAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *OnCallTeamAttributes) SetName(v string) {
	o.Name = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OnCallTeamAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["avatar"] = o.Avatar
	toSerialize["description"] = o.Description
	toSerialize["handle"] = o.Handle
	toSerialize["name"] = o.Name

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OnCallTeamAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Avatar      *string `json:"avatar"`
		Description *string `json:"description"`
		Handle      *string `json:"handle"`
		Name        *string `json:"name"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Avatar == nil {
		return fmt.Errorf("required field avatar missing")
	}
	if all.Description == nil {
		return fmt.Errorf("required field description missing")
	}
	if all.Handle == nil {
		return fmt.Errorf("required field handle missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"avatar", "description", "handle", "name"})
	} else {
		return err
	}
	o.Avatar = *all.Avatar
	o.Description = *all.Description
	o.Handle = *all.Handle
	o.Name = *all.Name

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
