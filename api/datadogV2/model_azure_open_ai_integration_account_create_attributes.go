// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountCreateAttributes Writable attributes used to create an Azure OpenAI integration account.
type AzureOpenAIIntegrationAccountCreateAttributes struct {
	// Authentication for creating the Azure OpenAI integration account. Exactly one method is set.
	Authentication AzureOpenAIIntegrationAccountAuthenticationRequest `json:"authentication"`
	// Human-readable name of the Azure OpenAI integration account.
	Name string `json:"name"`
	// Settings for creating the Azure OpenAI integration account.
	Settings AzureOpenAIIntegrationAccountSettingsRequest `json:"settings"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountCreateAttributes instantiates a new AzureOpenAIIntegrationAccountCreateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountCreateAttributes(authentication AzureOpenAIIntegrationAccountAuthenticationRequest, name string, settings AzureOpenAIIntegrationAccountSettingsRequest) *AzureOpenAIIntegrationAccountCreateAttributes {
	this := AzureOpenAIIntegrationAccountCreateAttributes{}
	this.Authentication = authentication
	this.Name = name
	this.Settings = settings
	return &this
}

// NewAzureOpenAIIntegrationAccountCreateAttributesWithDefaults instantiates a new AzureOpenAIIntegrationAccountCreateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountCreateAttributesWithDefaults() *AzureOpenAIIntegrationAccountCreateAttributes {
	this := AzureOpenAIIntegrationAccountCreateAttributes{}
	return &this
}

// GetAuthentication returns the Authentication field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetAuthentication() AzureOpenAIIntegrationAccountAuthenticationRequest {
	if o == nil {
		var ret AzureOpenAIIntegrationAccountAuthenticationRequest
		return ret
	}
	return o.Authentication
}

// GetAuthenticationOk returns a tuple with the Authentication field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetAuthenticationOk() (*AzureOpenAIIntegrationAccountAuthenticationRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Authentication, true
}

// SetAuthentication sets field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) SetAuthentication(v AzureOpenAIIntegrationAccountAuthenticationRequest) {
	o.Authentication = v
}

// GetName returns the Name field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) SetName(v string) {
	o.Name = v
}

// GetSettings returns the Settings field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetSettings() AzureOpenAIIntegrationAccountSettingsRequest {
	if o == nil {
		var ret AzureOpenAIIntegrationAccountSettingsRequest
		return ret
	}
	return o.Settings
}

// GetSettingsOk returns a tuple with the Settings field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) GetSettingsOk() (*AzureOpenAIIntegrationAccountSettingsRequest, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Settings, true
}

// SetSettings sets field value.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) SetSettings(v AzureOpenAIIntegrationAccountSettingsRequest) {
	o.Settings = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountCreateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["authentication"] = o.Authentication
	toSerialize["name"] = o.Name
	toSerialize["settings"] = o.Settings

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountCreateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Authentication *AzureOpenAIIntegrationAccountAuthenticationRequest `json:"authentication"`
		Name           *string                                             `json:"name"`
		Settings       *AzureOpenAIIntegrationAccountSettingsRequest       `json:"settings"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Authentication == nil {
		return fmt.Errorf("required field authentication missing")
	}
	if all.Name == nil {
		return fmt.Errorf("required field name missing")
	}
	if all.Settings == nil {
		return fmt.Errorf("required field settings missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"authentication", "name", "settings"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Authentication = *all.Authentication
	o.Name = *all.Name
	if all.Settings.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Settings = *all.Settings

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
