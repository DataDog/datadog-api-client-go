// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountSettingsRequest Settings for creating the OpenAI Compliance integration account.
type OpenAIComplianceIntegrationAccountSettingsRequest struct {
	// ID of the ChatGPT workspace (a UUID), shown under **Workspace details** in the ChatGPT workspace settings. Use the workspace ID, not the organization ID. A value that is not a UUID is rejected with a `422` response.
	OpenaiComplianceWorkspaceId string `json:"openai_compliance_workspace_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceIntegrationAccountSettingsRequest instantiates a new OpenAIComplianceIntegrationAccountSettingsRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceIntegrationAccountSettingsRequest(openaiComplianceWorkspaceId string) *OpenAIComplianceIntegrationAccountSettingsRequest {
	this := OpenAIComplianceIntegrationAccountSettingsRequest{}
	this.OpenaiComplianceWorkspaceId = openaiComplianceWorkspaceId
	return &this
}

// NewOpenAIComplianceIntegrationAccountSettingsRequestWithDefaults instantiates a new OpenAIComplianceIntegrationAccountSettingsRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceIntegrationAccountSettingsRequestWithDefaults() *OpenAIComplianceIntegrationAccountSettingsRequest {
	this := OpenAIComplianceIntegrationAccountSettingsRequest{}
	return &this
}

// GetOpenaiComplianceWorkspaceId returns the OpenaiComplianceWorkspaceId field value.
func (o *OpenAIComplianceIntegrationAccountSettingsRequest) GetOpenaiComplianceWorkspaceId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OpenaiComplianceWorkspaceId
}

// GetOpenaiComplianceWorkspaceIdOk returns a tuple with the OpenaiComplianceWorkspaceId field value
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationAccountSettingsRequest) GetOpenaiComplianceWorkspaceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OpenaiComplianceWorkspaceId, true
}

// SetOpenaiComplianceWorkspaceId sets field value.
func (o *OpenAIComplianceIntegrationAccountSettingsRequest) SetOpenaiComplianceWorkspaceId(v string) {
	o.OpenaiComplianceWorkspaceId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceIntegrationAccountSettingsRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["openai_compliance_workspace_id"] = o.OpenaiComplianceWorkspaceId
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceIntegrationAccountSettingsRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiComplianceWorkspaceId *string `json:"openai_compliance_workspace_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.OpenaiComplianceWorkspaceId == nil {
		return fmt.Errorf("required field openai_compliance_workspace_id missing")
	}
	o.OpenaiComplianceWorkspaceId = *all.OpenaiComplianceWorkspaceId

	return nil
}
