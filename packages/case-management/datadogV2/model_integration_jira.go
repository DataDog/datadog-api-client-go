// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IntegrationJira Jira integration settings.
type IntegrationJira struct {
	// Configuration for creating Datadog work items from incoming Jira issues using the project's pinned Jira integration template.
	InboundCreation *IntegrationJiraInboundCreation `json:"inbound_creation,omitempty"`
	// Identifier of the Jira integration template pinned to this project as its default destination. Set to an empty string on update to clear the pin.
	TemplateId *string `json:"template_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIntegrationJira instantiates a new IntegrationJira object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIntegrationJira() *IntegrationJira {
	this := IntegrationJira{}
	return &this
}

// NewIntegrationJiraWithDefaults instantiates a new IntegrationJira object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIntegrationJiraWithDefaults() *IntegrationJira {
	this := IntegrationJira{}
	return &this
}

// GetInboundCreation returns the InboundCreation field value if set, zero value otherwise.
func (o *IntegrationJira) GetInboundCreation() IntegrationJiraInboundCreation {
	if o == nil || o.InboundCreation == nil {
		var ret IntegrationJiraInboundCreation
		return ret
	}
	return *o.InboundCreation
}

// GetInboundCreationOk returns a tuple with the InboundCreation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IntegrationJira) GetInboundCreationOk() (*IntegrationJiraInboundCreation, bool) {
	if o == nil || o.InboundCreation == nil {
		return nil, false
	}
	return o.InboundCreation, true
}

// HasInboundCreation returns a boolean if a field has been set.
func (o *IntegrationJira) HasInboundCreation() bool {
	return o != nil && o.InboundCreation != nil
}

// SetInboundCreation gets a reference to the given IntegrationJiraInboundCreation and assigns it to the InboundCreation field.
func (o *IntegrationJira) SetInboundCreation(v IntegrationJiraInboundCreation) {
	o.InboundCreation = &v
}

// GetTemplateId returns the TemplateId field value if set, zero value otherwise.
func (o *IntegrationJira) GetTemplateId() string {
	if o == nil || o.TemplateId == nil {
		var ret string
		return ret
	}
	return *o.TemplateId
}

// GetTemplateIdOk returns a tuple with the TemplateId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IntegrationJira) GetTemplateIdOk() (*string, bool) {
	if o == nil || o.TemplateId == nil {
		return nil, false
	}
	return o.TemplateId, true
}

// HasTemplateId returns a boolean if a field has been set.
func (o *IntegrationJira) HasTemplateId() bool {
	return o != nil && o.TemplateId != nil
}

// SetTemplateId gets a reference to the given string and assigns it to the TemplateId field.
func (o *IntegrationJira) SetTemplateId(v string) {
	o.TemplateId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IntegrationJira) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.InboundCreation != nil {
		toSerialize["inbound_creation"] = o.InboundCreation
	}
	if o.TemplateId != nil {
		toSerialize["template_id"] = o.TemplateId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IntegrationJira) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		InboundCreation *IntegrationJiraInboundCreation `json:"inbound_creation,omitempty"`
		TemplateId      *string                         `json:"template_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"inbound_creation", "template_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.InboundCreation != nil && all.InboundCreation.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.InboundCreation = all.InboundCreation
	o.TemplateId = all.TemplateId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
