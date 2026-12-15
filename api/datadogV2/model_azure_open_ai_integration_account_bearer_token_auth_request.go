// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountBearerTokenAuthRequest Bearer token authentication. Datadog uses this key to call the deployment in `settings` when it runs LLM Observability evaluations.
type AzureOpenAIIntegrationAccountBearerTokenAuthRequest struct {
	// The authentication method type.
	AuthType AzureOpenAIIntegrationAccountBearerTokenAuthType `json:"auth_type"`
	// Key 1 or Key 2 of the Azure OpenAI resource, found in the Azure portal under **Resource Management > Keys and Endpoint**.
	Token string `json:"token"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewAzureOpenAIIntegrationAccountBearerTokenAuthRequest instantiates a new AzureOpenAIIntegrationAccountBearerTokenAuthRequest object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewAzureOpenAIIntegrationAccountBearerTokenAuthRequest(authType AzureOpenAIIntegrationAccountBearerTokenAuthType, token string) *AzureOpenAIIntegrationAccountBearerTokenAuthRequest {
	this := AzureOpenAIIntegrationAccountBearerTokenAuthRequest{}
	this.AuthType = authType
	this.Token = token
	return &this
}

// NewAzureOpenAIIntegrationAccountBearerTokenAuthRequestWithDefaults instantiates a new AzureOpenAIIntegrationAccountBearerTokenAuthRequest object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewAzureOpenAIIntegrationAccountBearerTokenAuthRequestWithDefaults() *AzureOpenAIIntegrationAccountBearerTokenAuthRequest {
	this := AzureOpenAIIntegrationAccountBearerTokenAuthRequest{}
	var authType AzureOpenAIIntegrationAccountBearerTokenAuthType = AZUREOPENAIINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN
	this.AuthType = authType
	return &this
}

// GetAuthType returns the AuthType field value.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) GetAuthType() AzureOpenAIIntegrationAccountBearerTokenAuthType {
	if o == nil {
		var ret AzureOpenAIIntegrationAccountBearerTokenAuthType
		return ret
	}
	return o.AuthType
}

// GetAuthTypeOk returns a tuple with the AuthType field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) GetAuthTypeOk() (*AzureOpenAIIntegrationAccountBearerTokenAuthType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.AuthType, true
}

// SetAuthType sets field value.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) SetAuthType(v AzureOpenAIIntegrationAccountBearerTokenAuthType) {
	o.AuthType = v
}

// GetToken returns the Token field value.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) GetToken() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Token
}

// GetTokenOk returns a tuple with the Token field value
// and a boolean to check if the value has been set.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) GetTokenOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Token, true
}

// SetToken sets field value.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) SetToken(v string) {
	o.Token = v
}

// MarshalJSON serializes the struct using spec logic.
func (o AzureOpenAIIntegrationAccountBearerTokenAuthRequest) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["auth_type"] = o.AuthType
	toSerialize["token"] = o.Token
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		AuthType *AzureOpenAIIntegrationAccountBearerTokenAuthType `json:"auth_type"`
		Token    *string                                           `json:"token"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.AuthType == nil {
		return fmt.Errorf("required field auth_type missing")
	}
	if all.Token == nil {
		return fmt.Errorf("required field token missing")
	}

	hasInvalidField := false
	if !all.AuthType.IsValid() {
		hasInvalidField = true
	} else {
		o.AuthType = *all.AuthType
	}
	o.Token = *all.Token

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
