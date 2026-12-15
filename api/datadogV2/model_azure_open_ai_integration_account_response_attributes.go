// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountResponseAttributes Attributes of an Azure OpenAI integration account returned in responses.
type AzureOpenAIIntegrationAccountResponseAttributes struct {
	// Authentication configured on the Azure OpenAI integration account.
	Authentication *AzureOpenAIIntegrationAccountAuthenticationResponse `json:"authentication,omitempty"`
	// Human-readable name of the Azure OpenAI integration account.
	Name string `json:"name"`
	// Settings configured on the Azure OpenAI integration account.
	Settings AzureOpenAIIntegrationAccountSettingsResponse `json:"settings"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountResponseAttributes instantiates a new AzureOpenAIIntegrationAccountResponseAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountResponseAttributes(name string, settings AzureOpenAIIntegrationAccountSettingsResponse) *AzureOpenAIIntegrationAccountResponseAttributes {
	this := AzureOpenAIIntegrationAccountResponseAttributes{}
	this.Name = name
	this.Settings = settings
	return &this
}

// NewAzureOpenAIIntegrationAccountResponseAttributesWithDefaults instantiates a new AzureOpenAIIntegrationAccountResponseAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountResponseAttributesWithDefaults() *AzureOpenAIIntegrationAccountResponseAttributes {
	this := AzureOpenAIIntegrationAccountResponseAttributes{}
	return &this
}

// GetAuthentication returns the Authentication field value if set, zero value otherwise.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetAuthentication() AzureOpenAIIntegrationAccountAuthenticationResponse {
	if o == nil || o.Authentication == nil {
		var ret AzureOpenAIIntegrationAccountAuthenticationResponse
		return ret
	}
	return *o.Authentication
}

// GetAuthenticationOk returns a tuple with the Authentication field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetAuthenticationOk() (*AzureOpenAIIntegrationAccountAuthenticationResponse, bool) {
	if o == nil || o.Authentication == nil {
		return nil, false
	}
	return o.Authentication, true
}

// HasAuthentication returns a boolean if a field has been set.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) HasAuthentication() bool {
	return o != nil && o.Authentication != nil
}

// SetAuthentication gets a reference to the given AzureOpenAIIntegrationAccountAuthenticationResponse and assigns it to the Authentication field.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) SetAuthentication(v AzureOpenAIIntegrationAccountAuthenticationResponse) {
	o.Authentication = &v
}

// GetName returns the Name field value.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetName() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Name
}

// GetNameOk returns a tuple with the Name field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetNameOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Name, true
}

// SetName sets field value.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) SetName(v string) {
	o.Name = v
}

// GetSettings returns the Settings field value.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetSettings() AzureOpenAIIntegrationAccountSettingsResponse {
	if o == nil {
		var ret AzureOpenAIIntegrationAccountSettingsResponse
		return ret
	}
	return o.Settings
}

// GetSettingsOk returns a tuple with the Settings field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) GetSettingsOk() (*AzureOpenAIIntegrationAccountSettingsResponse, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Settings, true
}

// SetSettings sets field value.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) SetSettings(v AzureOpenAIIntegrationAccountSettingsResponse) {
	o.Settings = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountResponseAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Authentication != nil {
		toSerialize["authentication"] = o.Authentication
	}
	toSerialize["name"] = o.Name
	toSerialize["settings"] = o.Settings

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountResponseAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Authentication *AzureOpenAIIntegrationAccountAuthenticationResponse `json:"authentication,omitempty"`
		Name           *string                                              `json:"name"`
		Settings       *AzureOpenAIIntegrationAccountSettingsResponse       `json:"settings"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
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
	o.Authentication = all.Authentication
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
