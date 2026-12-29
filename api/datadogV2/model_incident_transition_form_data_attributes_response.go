// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"
	"time"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormDataAttributesResponse Attributes of an incident transition form.
type IncidentTransitionFormDataAttributesResponse struct {
	// Timestamp when the transition form was created.
	Created time.Time `json:"created"`
	// The inputs shown on the form, in display order. A form can have at most 25 elements, and each object can appear only once.
	Elements []IncidentTransitionFormElement `json:"elements"`
	// The incident status that shows the form when an incident moves to it.
	IncidentState string `json:"incident_state"`
	// Timestamp when the transition form was last modified.
	Modified time.Time `json:"modified"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormDataAttributesResponse instantiates a new IncidentTransitionFormDataAttributesResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormDataAttributesResponse(created time.Time, elements []IncidentTransitionFormElement, incidentState string, modified time.Time) *IncidentTransitionFormDataAttributesResponse {
	this := IncidentTransitionFormDataAttributesResponse{}
	this.Created = created
	this.Elements = elements
	this.IncidentState = incidentState
	this.Modified = modified
	return &this
}

// NewIncidentTransitionFormDataAttributesResponseWithDefaults instantiates a new IncidentTransitionFormDataAttributesResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormDataAttributesResponseWithDefaults() *IncidentTransitionFormDataAttributesResponse {
	this := IncidentTransitionFormDataAttributesResponse{}
	return &this
}

// GetCreated returns the Created field value.
func (o *IncidentTransitionFormDataAttributesResponse) GetCreated() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.Created
}

// GetCreatedOk returns a tuple with the Created field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesResponse) GetCreatedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Created, true
}

// SetCreated sets field value.
func (o *IncidentTransitionFormDataAttributesResponse) SetCreated(v time.Time) {
	o.Created = v
}

// GetElements returns the Elements field value.
func (o *IncidentTransitionFormDataAttributesResponse) GetElements() []IncidentTransitionFormElement {
	if o == nil {
		var ret []IncidentTransitionFormElement
		return ret
	}
	return o.Elements
}

// GetElementsOk returns a tuple with the Elements field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesResponse) GetElementsOk() (*[]IncidentTransitionFormElement, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Elements, true
}

// SetElements sets field value.
func (o *IncidentTransitionFormDataAttributesResponse) SetElements(v []IncidentTransitionFormElement) {
	o.Elements = v
}

// GetIncidentState returns the IncidentState field value.
func (o *IncidentTransitionFormDataAttributesResponse) GetIncidentState() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.IncidentState
}

// GetIncidentStateOk returns a tuple with the IncidentState field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesResponse) GetIncidentStateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.IncidentState, true
}

// SetIncidentState sets field value.
func (o *IncidentTransitionFormDataAttributesResponse) SetIncidentState(v string) {
	o.IncidentState = v
}

// GetModified returns the Modified field value.
func (o *IncidentTransitionFormDataAttributesResponse) GetModified() time.Time {
	if o == nil {
		var ret time.Time
		return ret
	}
	return o.Modified
}

// GetModifiedOk returns a tuple with the Modified field value
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormDataAttributesResponse) GetModifiedOk() (*time.Time, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Modified, true
}

// SetModified sets field value.
func (o *IncidentTransitionFormDataAttributesResponse) SetModified(v time.Time) {
	o.Modified = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormDataAttributesResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Created.Nanosecond() == 0 {
		toSerialize["created"] = o.Created.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["created"] = o.Created.Format("2006-01-02T15:04:05.000Z07:00")
	}
	toSerialize["elements"] = o.Elements
	toSerialize["incident_state"] = o.IncidentState
	if o.Modified.Nanosecond() == 0 {
		toSerialize["modified"] = o.Modified.Format("2006-01-02T15:04:05Z07:00")
	} else {
		toSerialize["modified"] = o.Modified.Format("2006-01-02T15:04:05.000Z07:00")
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormDataAttributesResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Created       *time.Time                       `json:"created"`
		Elements      *[]IncidentTransitionFormElement `json:"elements"`
		IncidentState *string                          `json:"incident_state"`
		Modified      *time.Time                       `json:"modified"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Created == nil {
		return fmt.Errorf("required field created missing")
	}
	if all.Elements == nil {
		return fmt.Errorf("required field elements missing")
	}
	if all.IncidentState == nil {
		return fmt.Errorf("required field incident_state missing")
	}
	if all.Modified == nil {
		return fmt.Errorf("required field modified missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"created", "elements", "incident_state", "modified"})
	} else {
		return err
	}
	o.Created = *all.Created
	o.Elements = *all.Elements
	o.IncidentState = *all.IncidentState
	o.Modified = *all.Modified

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
