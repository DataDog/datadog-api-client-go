// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountSettingsUpdate Settings for updating the Azure OpenAI integration account. Only the provided fields are changed.
type AzureOpenAIIntegrationAccountSettingsUpdate struct {
	// Name of the Azure OpenAI model deployment that Datadog calls for evaluations, as set when you deployed the model. The deployed model must support structured output.
	DeploymentId *string `json:"deployment_id,omitempty"`
	// Azure OpenAI API version to use, as in the `api-version` query parameter of the deployment's Target URI. LLM Observability evaluations require structured output, which Azure OpenAI supports from API version `2024-08-01-preview`.
	ModelVersion *string `json:"model_version,omitempty"`
	// Name of the Azure OpenAI resource, as in `https://<resource-name>.openai.azure.com`. Only letters, digits, and hyphens are allowed. Any other value is rejected with a `422` response.
	ResourceId *string `json:"resource_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountSettingsUpdate instantiates a new AzureOpenAIIntegrationAccountSettingsUpdate object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountSettingsUpdate() *AzureOpenAIIntegrationAccountSettingsUpdate {
	this := AzureOpenAIIntegrationAccountSettingsUpdate{}
	return &this
}

// NewAzureOpenAIIntegrationAccountSettingsUpdateWithDefaults instantiates a new AzureOpenAIIntegrationAccountSettingsUpdate object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountSettingsUpdateWithDefaults() *AzureOpenAIIntegrationAccountSettingsUpdate {
	this := AzureOpenAIIntegrationAccountSettingsUpdate{}
	return &this
}

// GetDeploymentId returns the DeploymentId field value if set, zero value otherwise.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetDeploymentId() string {
	if o == nil || o.DeploymentId == nil {
		var ret string
		return ret
	}
	return *o.DeploymentId
}

// GetDeploymentIdOk returns a tuple with the DeploymentId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetDeploymentIdOk() (*string, bool) {
	if o == nil || o.DeploymentId == nil {
		return nil, false
	}
	return o.DeploymentId, true
}

// HasDeploymentId returns a boolean if a field has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) HasDeploymentId() bool {
	return o != nil && o.DeploymentId != nil
}

// SetDeploymentId gets a reference to the given string and assigns it to the DeploymentId field.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) SetDeploymentId(v string) {
	o.DeploymentId = &v
}

// GetModelVersion returns the ModelVersion field value if set, zero value otherwise.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetModelVersion() string {
	if o == nil || o.ModelVersion == nil {
		var ret string
		return ret
	}
	return *o.ModelVersion
}

// GetModelVersionOk returns a tuple with the ModelVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetModelVersionOk() (*string, bool) {
	if o == nil || o.ModelVersion == nil {
		return nil, false
	}
	return o.ModelVersion, true
}

// HasModelVersion returns a boolean if a field has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) HasModelVersion() bool {
	return o != nil && o.ModelVersion != nil
}

// SetModelVersion gets a reference to the given string and assigns it to the ModelVersion field.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) SetModelVersion(v string) {
	o.ModelVersion = &v
}

// GetResourceId returns the ResourceId field value if set, zero value otherwise.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetResourceId() string {
	if o == nil || o.ResourceId == nil {
		var ret string
		return ret
	}
	return *o.ResourceId
}

// GetResourceIdOk returns a tuple with the ResourceId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) GetResourceIdOk() (*string, bool) {
	if o == nil || o.ResourceId == nil {
		return nil, false
	}
	return o.ResourceId, true
}

// HasResourceId returns a boolean if a field has been set.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) HasResourceId() bool {
	return o != nil && o.ResourceId != nil
}

// SetResourceId gets a reference to the given string and assigns it to the ResourceId field.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) SetResourceId(v string) {
	o.ResourceId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountSettingsUpdate) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.DeploymentId != nil {
		toSerialize["deployment_id"] = o.DeploymentId
	}
	if o.ModelVersion != nil {
		toSerialize["model_version"] = o.ModelVersion
	}
	if o.ResourceId != nil {
		toSerialize["resource_id"] = o.ResourceId
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountSettingsUpdate) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		DeploymentId *string `json:"deployment_id,omitempty"`
		ModelVersion *string `json:"model_version,omitempty"`
		ResourceId   *string `json:"resource_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	o.DeploymentId = all.DeploymentId
	o.ModelVersion = all.ModelVersion
	o.ResourceId = all.ResourceId

	return nil
}
