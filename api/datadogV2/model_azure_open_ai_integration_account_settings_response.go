// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountSettingsResponse Settings configured on the Azure OpenAI integration account.
type AzureOpenAIIntegrationAccountSettingsResponse struct {
	// Name of the Azure OpenAI model deployment that Datadog calls for evaluations. The deployed model must support structured output.
	DeploymentId string `json:"deployment_id"`
	// Azure OpenAI API version used, as in the `api-version` query parameter of the deployment's Target URI.
	ModelVersion string `json:"model_version"`
	// Name of the Azure OpenAI resource, as in `https://<resource-name>.openai.azure.com`.
	ResourceId string `json:"resource_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountSettingsResponse instantiates a new AzureOpenAIIntegrationAccountSettingsResponse object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountSettingsResponse(deploymentId string, modelVersion string, resourceId string) *AzureOpenAIIntegrationAccountSettingsResponse {
	this := AzureOpenAIIntegrationAccountSettingsResponse{}
	this.DeploymentId = deploymentId
	this.ModelVersion = modelVersion
	this.ResourceId = resourceId
	return &this
}

// NewAzureOpenAIIntegrationAccountSettingsResponseWithDefaults instantiates a new AzureOpenAIIntegrationAccountSettingsResponse object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountSettingsResponseWithDefaults() *AzureOpenAIIntegrationAccountSettingsResponse {
	this := AzureOpenAIIntegrationAccountSettingsResponse{}
	return &this
}

// GetDeploymentId returns the DeploymentId field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetDeploymentId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.DeploymentId
}

// GetDeploymentIdOk returns a tuple with the DeploymentId field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetDeploymentIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.DeploymentId, true
}

// SetDeploymentId sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) SetDeploymentId(v string) {
	o.DeploymentId = v
}

// GetModelVersion returns the ModelVersion field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetModelVersion() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ModelVersion
}

// GetModelVersionOk returns a tuple with the ModelVersion field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetModelVersionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ModelVersion, true
}

// SetModelVersion sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) SetModelVersion(v string) {
	o.ModelVersion = v
}

// GetResourceId returns the ResourceId field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetResourceId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) GetResourceIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ResourceId, true
}

// SetResourceId sets field value.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) SetResourceId(v string) {
	o.ResourceId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountSettingsResponse) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["deployment_id"] = o.DeploymentId
	toSerialize["model_version"] = o.ModelVersion
	toSerialize["resource_id"] = o.ResourceId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountSettingsResponse) UnmarshalJSON(bytes []byte) (err error) {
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
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"deployment_id", "model_version", "resource_id"})
	} else {
		return err
	}
	o.DeploymentId = *all.DeploymentId
	o.ModelVersion = *all.ModelVersion
	o.ResourceId = *all.ResourceId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
