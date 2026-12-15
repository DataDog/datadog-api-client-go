// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountSettingsRequest Settings for creating the Azure OpenAI integration account.
type AzureOpenAIIntegrationAccountSettingsRequest struct {
	// Name of the Azure OpenAI model deployment that Datadog calls for evaluations, as set when you deployed the model. The deployed model must support structured output.
	DeploymentId string `json:"deployment_id"`
	// Azure OpenAI API version to use, as in the `api-version` query parameter of the deployment's Target URI. LLM Observability evaluations require structured output, which Azure OpenAI supports from API version `2024-08-01-preview`.
	ModelVersion string `json:"model_version"`
	// Name of the Azure OpenAI resource, as in `https://<resource-name>.openai.azure.com`. Only letters, digits, and hyphens are allowed. Any other value is rejected with a `422` response.
	ResourceId string `json:"resource_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountSettingsRequest instantiates a new AzureOpenAIIntegrationAccountSettingsRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountSettingsRequest(deploymentId string, modelVersion string, resourceId string) *AzureOpenAIIntegrationAccountSettingsRequest {
	this := AzureOpenAIIntegrationAccountSettingsRequest{}
	this.DeploymentId = deploymentId
	this.ModelVersion = modelVersion
	this.ResourceId = resourceId
	return &this
}

// NewAzureOpenAIIntegrationAccountSettingsRequestWithDefaults instantiates a new AzureOpenAIIntegrationAccountSettingsRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountSettingsRequestWithDefaults() *AzureOpenAIIntegrationAccountSettingsRequest {
	this := AzureOpenAIIntegrationAccountSettingsRequest{}
	return &this
}

// GetDeploymentId returns the DeploymentId field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetDeploymentId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DeploymentId
}

// GetDeploymentIdOk returns a tuple with the DeploymentId field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetDeploymentIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentId, true
}

// SetDeploymentId sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) SetDeploymentId(v string) {
	o.DeploymentId = v
}

// GetModelVersion returns the ModelVersion field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetModelVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ModelVersion
}

// GetModelVersionOk returns a tuple with the ModelVersion field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetModelVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModelVersion, true
}

// SetModelVersion sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) SetModelVersion(v string) {
	o.ModelVersion = v
}

// GetResourceId returns the ResourceId field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetResourceId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) GetResourceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceId, true
}

// SetResourceId sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) SetResourceId(v string) {
	o.ResourceId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountSettingsRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["deployment_id"] = o.DeploymentId
	toSerialize["model_version"] = o.ModelVersion
	toSerialize["resource_id"] = o.ResourceId
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountSettingsRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DeploymentId *string `json:"deployment_id"`
		ModelVersion *string `json:"model_version"`
		ResourceId   *string `json:"resource_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.DeploymentId == nil {
		return fmt.Errorf("required field deployment_id missing")
	}
	if all.ModelVersion == nil {
		return fmt.Errorf("required field model_version missing")
	}
	if all.ResourceId == nil {
		return fmt.Errorf("required field resource_id missing")
	}
	o.DeploymentId = *all.DeploymentId
	o.ModelVersion = *all.ModelVersion
	o.ResourceId = *all.ResourceId

	return nil
}
