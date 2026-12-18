// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountSettingsResponse Settings configured on the OpenAI Compliance integration account.
type OpenAIComplianceIntegrationAccountSettingsResponse struct {
	// ID of the ChatGPT workspace (a UUID), shown under **Workspace details** in the ChatGPT workspace settings. Use the workspace ID, not the organization ID.
	OpenaiComplianceWorkspaceId string `json:"openai_compliance_workspace_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOpenAIComplianceIntegrationAccountSettingsResponse instantiates a new OpenAIComplianceIntegrationAccountSettingsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOpenAIComplianceIntegrationAccountSettingsResponse(openaiComplianceWorkspaceId string) *OpenAIComplianceIntegrationAccountSettingsResponse {
	this := OpenAIComplianceIntegrationAccountSettingsResponse{}
	this.OpenaiComplianceWorkspaceId = openaiComplianceWorkspaceId
	return &this
}

// NewOpenAIComplianceIntegrationAccountSettingsResponseWithDefaults instantiates a new OpenAIComplianceIntegrationAccountSettingsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOpenAIComplianceIntegrationAccountSettingsResponseWithDefaults() *OpenAIComplianceIntegrationAccountSettingsResponse {
	this := OpenAIComplianceIntegrationAccountSettingsResponse{}
	return &this
}

// GetOpenaiComplianceWorkspaceId returns the OpenaiComplianceWorkspaceId field value.
func (o *OpenAIComplianceIntegrationAccountSettingsResponse) GetOpenaiComplianceWorkspaceId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.OpenaiComplianceWorkspaceId
}

// GetOpenaiComplianceWorkspaceIdOk returns a tuple with the OpenaiComplianceWorkspaceId field value
// and a boolean to check if the value has been set.
func (o *OpenAIComplianceIntegrationAccountSettingsResponse) GetOpenaiComplianceWorkspaceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OpenaiComplianceWorkspaceId, true
}

// SetOpenaiComplianceWorkspaceId sets field value.
func (o *OpenAIComplianceIntegrationAccountSettingsResponse) SetOpenaiComplianceWorkspaceId(v string) {
	o.OpenaiComplianceWorkspaceId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o OpenAIComplianceIntegrationAccountSettingsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["openai_compliance_workspace_id"] = o.OpenaiComplianceWorkspaceId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OpenAIComplianceIntegrationAccountSettingsResponse) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OpenaiComplianceWorkspaceId *string `json:"openai_compliance_workspace_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.OpenaiComplianceWorkspaceId == nil {
		return fmt.Errorf("required field openai_compliance_workspace_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"openai_compliance_workspace_id"})
	} else {
		return err
	}
	o.OpenaiComplianceWorkspaceId = *all.OpenaiComplianceWorkspaceId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
