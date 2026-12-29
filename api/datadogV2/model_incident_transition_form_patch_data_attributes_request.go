// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormPatchDataAttributesRequest Attributes for updating an incident transition form.
type IncidentTransitionFormPatchDataAttributesRequest struct {
	// The inputs shown on the form, in display order. A form can have at most 25 elements, and each object can appear only once.
	Elements []IncidentTransitionFormElement `json:"elements,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIncidentTransitionFormPatchDataAttributesRequest instantiates a new IncidentTransitionFormPatchDataAttributesRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIncidentTransitionFormPatchDataAttributesRequest() *IncidentTransitionFormPatchDataAttributesRequest {
	this := IncidentTransitionFormPatchDataAttributesRequest{}
	return &this
}

// NewIncidentTransitionFormPatchDataAttributesRequestWithDefaults instantiates a new IncidentTransitionFormPatchDataAttributesRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIncidentTransitionFormPatchDataAttributesRequestWithDefaults() *IncidentTransitionFormPatchDataAttributesRequest {
	this := IncidentTransitionFormPatchDataAttributesRequest{}
	return &this
}

// GetElements returns the Elements field value if set, zero value otherwise.
func (o *IncidentTransitionFormPatchDataAttributesRequest) GetElements() []IncidentTransitionFormElement {
	if o == nil || o.Elements == nil {
		var ret []IncidentTransitionFormElement
		return ret
	}
	return o.Elements
}

// GetElementsOk returns a tuple with the Elements field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IncidentTransitionFormPatchDataAttributesRequest) GetElementsOk() (*[]IncidentTransitionFormElement, bool) {
	if o == nil || o.Elements == nil {
		return nil, false
	}
	return &o.Elements, true
}

// HasElements returns a boolean if a field has been set.
func (o *IncidentTransitionFormPatchDataAttributesRequest) HasElements() bool {
	return o != nil && o.Elements != nil
}

// SetElements gets a reference to the given []IncidentTransitionFormElement and assigns it to the Elements field.
func (o *IncidentTransitionFormPatchDataAttributesRequest) SetElements(v []IncidentTransitionFormElement) {
	o.Elements = v
}

// MarshalJSON serializes the struct using spec logic.
func (o IncidentTransitionFormPatchDataAttributesRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Elements != nil {
		toSerialize["elements"] = o.Elements
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IncidentTransitionFormPatchDataAttributesRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Elements []IncidentTransitionFormElement `json:"elements,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"elements"})
	} else {
		return err
	}
	o.Elements = all.Elements

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
