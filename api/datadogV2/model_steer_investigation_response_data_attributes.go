// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SteerInvestigationResponseDataAttributes Attributes for the steer investigation response.
type SteerInvestigationResponseDataAttributes struct {
	// The processing status of the steering message when it was accepted.
	Status string `json:"status"`
	// The unique identifier of the steering message.
	SteerRequestUuid string `json:"steer_request_uuid"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSteerInvestigationResponseDataAttributes instantiates a new SteerInvestigationResponseDataAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSteerInvestigationResponseDataAttributes(status string, steerRequestUuid string) *SteerInvestigationResponseDataAttributes {
	this := SteerInvestigationResponseDataAttributes{}
	this.Status = status
	this.SteerRequestUuid = steerRequestUuid
	return &this
}

// NewSteerInvestigationResponseDataAttributesWithDefaults instantiates a new SteerInvestigationResponseDataAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSteerInvestigationResponseDataAttributesWithDefaults() *SteerInvestigationResponseDataAttributes {
	this := SteerInvestigationResponseDataAttributes{}
	return &this
}

// GetStatus returns the Status field value.
func (o *SteerInvestigationResponseDataAttributes) GetStatus() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Status
}

// GetStatusOk returns a tuple with the Status field value
// and a boolean to check if the value has been set.
func (o *SteerInvestigationResponseDataAttributes) GetStatusOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Status, true
}

// SetStatus sets field value.
func (o *SteerInvestigationResponseDataAttributes) SetStatus(v string) {
	o.Status = v
}

// GetSteerRequestUuid returns the SteerRequestUuid field value.
func (o *SteerInvestigationResponseDataAttributes) GetSteerRequestUuid() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.SteerRequestUuid
}

// GetSteerRequestUuidOk returns a tuple with the SteerRequestUuid field value
// and a boolean to check if the value has been set.
func (o *SteerInvestigationResponseDataAttributes) GetSteerRequestUuidOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.SteerRequestUuid, true
}

// SetSteerRequestUuid sets field value.
func (o *SteerInvestigationResponseDataAttributes) SetSteerRequestUuid(v string) {
	o.SteerRequestUuid = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SteerInvestigationResponseDataAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["status"] = o.Status
	toSerialize["steer_request_uuid"] = o.SteerRequestUuid

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SteerInvestigationResponseDataAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Status           *string `json:"status"`
		SteerRequestUuid *string `json:"steer_request_uuid"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Status == nil {
		return fmt.Errorf("required field status missing")
	}
	if all.SteerRequestUuid == nil {
		return fmt.Errorf("required field steer_request_uuid missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"status", "steer_request_uuid"})
	} else {
		return err
	}
	o.Status = *all.Status
	o.SteerRequestUuid = *all.SteerRequestUuid

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
