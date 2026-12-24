// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormDataAttributesRequest Attributes for creating an incident transition form.
type IncidentTransitionFormDataAttributesRequest struct {
	// The inputs shown on the form, in display order. A form can have at most 25 elements, and each object can appear only once.
	Elements []IncidentTransitionFormElement `json:"elements"`
	// The incident status that shows the form when an incident moves to it. Must be one of the statuses of the incident type, and each status can have only one form.
	IncidentState string `json:"incident_state"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormDataAttributesRequest instantiates a new IncidentTransitionFormDataAttributesRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormDataAttributesRequest(elements []IncidentTransitionFormElement, incidentState string) *IncidentTransitionFormDataAttributesRequest {
	this := IncidentTransitionFormDataAttributesRequest{}
	this.Elements = elements
	this.IncidentState = incidentState
	return &this
}

// NewIncidentTransitionFormDataAttributesRequestWithDefaults instantiates a new IncidentTransitionFormDataAttributesRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormDataAttributesRequestWithDefaults() *IncidentTransitionFormDataAttributesRequest {
	this := IncidentTransitionFormDataAttributesRequest{}
	return &this
}

// GetElements returns the Elements field value.
func (o *IncidentTransitionFormDataAttributesRequest) GetElements() []IncidentTransitionFormElement {
	if o == nil {
		var ret []IncidentTransitionFormElement
		return ret
	}
	return o.Elements
}

// GetElementsOk returns a tuple with the Elements field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesRequest) GetElementsOk() (*[]IncidentTransitionFormElement, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Elements, true
}

// SetElements sets field value.
func (o *IncidentTransitionFormDataAttributesRequest) SetElements(v []IncidentTransitionFormElement) {
	o.Elements = v
}

// GetIncidentState returns the IncidentState field value.
func (o *IncidentTransitionFormDataAttributesRequest) GetIncidentState() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.IncidentState
}

// GetIncidentStateOk returns a tuple with the IncidentState field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesRequest) GetIncidentStateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IncidentState, true
}

// SetIncidentState sets field value.
func (o *IncidentTransitionFormDataAttributesRequest) SetIncidentState(v string) {
	o.IncidentState = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormDataAttributesRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["elements"] = o.Elements
	toSerialize["incident_state"] = o.IncidentState

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormDataAttributesRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Elements      *[]IncidentTransitionFormElement `json:"elements"`
		IncidentState *string                          `json:"incident_state"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Elements == nil {
		return fmt.Errorf("required field elements missing")
	}
	if all.IncidentState == nil {
		return fmt.Errorf("required field incident_state missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"elements", "incident_state"})
	} else {
		return err
	}
	o.Elements = *all.Elements
	o.IncidentState = *all.IncidentState

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
