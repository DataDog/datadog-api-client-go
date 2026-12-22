// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountSettingsUpdate Settings for updating the OpenAI Compliance integration account. Only the provided fields are changed.
type OpenAIComplianceIntegrationAccountSettingsUpdate struct {
	// ID of the ChatGPT workspace (a UUID), shown under **Workspace details** in the ChatGPT workspace settings. Use the workspace ID, not the organization ID. A value that is not a UUID is rejected with a `422` response.
	OpenaiComplianceWorkspaceId *string `json:"openai_compliance_workspace_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceIntegrationAccountSettingsUpdate instantiates a new OpenAIComplianceIntegrationAccountSettingsUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceIntegrationAccountSettingsUpdate() *OpenAIComplianceIntegrationAccountSettingsUpdate {
	this := OpenAIComplianceIntegrationAccountSettingsUpdate{}
	return &this
}

// NewOpenAIComplianceIntegrationAccountSettingsUpdateWithDefaults instantiates a new OpenAIComplianceIntegrationAccountSettingsUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceIntegrationAccountSettingsUpdateWithDefaults() *OpenAIComplianceIntegrationAccountSettingsUpdate {
	this := OpenAIComplianceIntegrationAccountSettingsUpdate{}
	return &this
}

// GetOpenaiComplianceWorkspaceId returns the OpenaiComplianceWorkspaceId field value if set, zero value otherwise.
func (o *OpenAIComplianceIntegrationAccountSettingsUpdate) GetOpenaiComplianceWorkspaceId() string {
	if o == nil || o.OpenaiComplianceWorkspaceId == nil {
		var ret string
		return ret
	}
	return *o.OpenaiComplianceWorkspaceId
}

// GetOpenaiComplianceWorkspaceIdOk returns a tuple with the OpenaiComplianceWorkspaceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationAccountSettingsUpdate) GetOpenaiComplianceWorkspaceIdOk() (*string, bool) {
	if o == nil || o.OpenaiComplianceWorkspaceId == nil {
		return nil, false
	}
	return o.OpenaiComplianceWorkspaceId, true
}

// HasOpenaiComplianceWorkspaceId returns a boolean if a field has been set.
func (o *OpenAIComplianceIntegrationAccountSettingsUpdate) HasOpenaiComplianceWorkspaceId() bool {
	return o != nil && o.OpenaiComplianceWorkspaceId != nil
}

// SetOpenaiComplianceWorkspaceId gets a reference to the given string and assigns it to the OpenaiComplianceWorkspaceId field.
func (o *OpenAIComplianceIntegrationAccountSettingsUpdate) SetOpenaiComplianceWorkspaceId(v string) {
	o.OpenaiComplianceWorkspaceId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceIntegrationAccountSettingsUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.OpenaiComplianceWorkspaceId != nil {
		toSerialize["openai_compliance_workspace_id"] = o.OpenaiComplianceWorkspaceId
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceIntegrationAccountSettingsUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiComplianceWorkspaceId *string `json:"openai_compliance_workspace_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.OpenaiComplianceWorkspaceId = all.OpenaiComplianceWorkspaceId

	return nil
}
