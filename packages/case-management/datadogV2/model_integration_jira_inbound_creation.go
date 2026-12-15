// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// IntegrationJiraInboundCreation Configuration for creating Datadog work items from incoming Jira issues using the project's pinned Jira integration template.
type IntegrationJiraInboundCreation struct {
	// Whether inbound Jira issue creation is enabled for this project.
	Enabled *bool `json:"enabled,omitempty"`
	// Work item type identifier assigned to work items created from Jira issues.
	WorkTypeId *string `json:"work_type_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewIntegrationJiraInboundCreation instantiates a new IntegrationJiraInboundCreation object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewIntegrationJiraInboundCreation() *IntegrationJiraInboundCreation {
	this := IntegrationJiraInboundCreation{}
	return &this
}

// NewIntegrationJiraInboundCreationWithDefaults instantiates a new IntegrationJiraInboundCreation object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewIntegrationJiraInboundCreationWithDefaults() *IntegrationJiraInboundCreation {
	this := IntegrationJiraInboundCreation{}
	return &this
}

// GetEnabled returns the Enabled field value if set, zero value otherwise.
func (o *IntegrationJiraInboundCreation) GetEnabled() bool {
	if o == nil || o.Enabled == nil {
		var ret bool
		return ret
	}
	return *o.Enabled
}

// GetEnabledOk returns a tuple with the Enabled field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IntegrationJiraInboundCreation) GetEnabledOk() (*bool, bool) {
	if o == nil || o.Enabled == nil {
		return nil, false
	}
	return o.Enabled, true
}

// HasEnabled returns a boolean if a field has been set.
func (o *IntegrationJiraInboundCreation) HasEnabled() bool {
	return o != nil && o.Enabled != nil
}

// SetEnabled gets a reference to the given bool and assigns it to the Enabled field.
func (o *IntegrationJiraInboundCreation) SetEnabled(v bool) {
	o.Enabled = &v
}

// GetWorkTypeId returns the WorkTypeId field value if set, zero value otherwise.
func (o *IntegrationJiraInboundCreation) GetWorkTypeId() string {
	if o == nil || o.WorkTypeId == nil {
		var ret string
		return ret
	}
	return *o.WorkTypeId
}

// GetWorkTypeIdOk returns a tuple with the WorkTypeId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *IntegrationJiraInboundCreation) GetWorkTypeIdOk() (*string, bool) {
	if o == nil || o.WorkTypeId == nil {
		return nil, false
	}
	return o.WorkTypeId, true
}

// HasWorkTypeId returns a boolean if a field has been set.
func (o *IntegrationJiraInboundCreation) HasWorkTypeId() bool {
	return o != nil && o.WorkTypeId != nil
}

// SetWorkTypeId gets a reference to the given string and assigns it to the WorkTypeId field.
func (o *IntegrationJiraInboundCreation) SetWorkTypeId(v string) {
	o.WorkTypeId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o IntegrationJiraInboundCreation) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Enabled != nil {
		toSerialize["enabled"] = o.Enabled
	}
	if o.WorkTypeId != nil {
		toSerialize["work_type_id"] = o.WorkTypeId
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *IntegrationJiraInboundCreation) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Enabled    *bool   `json:"enabled,omitempty"`
		WorkTypeId *string `json:"work_type_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"enabled", "work_type_id"})
	} else {
		return err
	}
	o.Enabled = all.Enabled
	o.WorkTypeId = all.WorkTypeId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
