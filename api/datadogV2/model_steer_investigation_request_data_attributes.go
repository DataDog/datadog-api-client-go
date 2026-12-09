// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SteerInvestigationRequestDataAttributes Attributes for the steer investigation request.
type SteerInvestigationRequestDataAttributes struct {
	// The guidance to give the running investigation, such as a service, hypothesis, or time range to focus on, up to 4,096 characters.
	Message string `json:"message"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSteerInvestigationRequestDataAttributes instantiates a new SteerInvestigationRequestDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSteerInvestigationRequestDataAttributes(message string) *SteerInvestigationRequestDataAttributes {
	this := SteerInvestigationRequestDataAttributes{}
	this.Message = message
	return &this
}

// NewSteerInvestigationRequestDataAttributesWithDefaults instantiates a new SteerInvestigationRequestDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSteerInvestigationRequestDataAttributesWithDefaults() *SteerInvestigationRequestDataAttributes {
	this := SteerInvestigationRequestDataAttributes{}
	return &this
}

// GetMessage returns the Message field value.
func (o *SteerInvestigationRequestDataAttributes) GetMessage() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Message
}

// GetMessageOk returns a tuple with the Message field value
// and a boolean to check if the value has been set.
func (o *SteerInvestigationRequestDataAttributes) GetMessageOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Message, true
}

// SetMessage sets field value.
func (o *SteerInvestigationRequestDataAttributes) SetMessage(v string) {
	o.Message = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SteerInvestigationRequestDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["message"] = o.Message

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SteerInvestigationRequestDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Message *string `json:"message"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Message == nil {
		return fmt.Errorf("required field message missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"message"})
	} else {
		return err
	}
	o.Message = *all.Message

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
