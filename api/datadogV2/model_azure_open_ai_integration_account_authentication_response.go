// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountAuthenticationResponse - Authentication configured on the Azure OpenAI integration account.
type AzureOpenAIIntegrationAccountAuthenticationResponse struct {
	AzureOpenAIIntegrationAccountBearerTokenAuthResponse *AzureOpenAIIntegrationAccountBearerTokenAuthResponse

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// AzureOpenAIIntegrationAccountBearerTokenAuthResponseAsAzureOpenAIIntegrationAccountAuthenticationResponse is a convenience function that returns AzureOpenAIIntegrationAccountBearerTokenAuthResponse wrapped in AzureOpenAIIntegrationAccountAuthenticationResponse.
func AzureOpenAIIntegrationAccountBearerTokenAuthResponseAsAzureOpenAIIntegrationAccountAuthenticationResponse(v *AzureOpenAIIntegrationAccountBearerTokenAuthResponse) AzureOpenAIIntegrationAccountAuthenticationResponse {
	return AzureOpenAIIntegrationAccountAuthenticationResponse{AzureOpenAIIntegrationAccountBearerTokenAuthResponse: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *AzureOpenAIIntegrationAccountAuthenticationResponse) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into AzureOpenAIIntegrationAccountBearerTokenAuthResponse
	err = datadog.Unmarshal(data, &obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse)
	if err == nil {
		if obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse != nil && obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse.UnparsedObject == nil {
			jsonAzureOpenAIIntegrationAccountBearerTokenAuthResponse, _ := datadog.Marshal(obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse)
			if string(jsonAzureOpenAIIntegrationAccountBearerTokenAuthResponse) == "{}" { // empty struct
				obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse = nil
			} else {
				match++
			}
		} else {
			obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse = nil
		}
	} else {
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj AzureOpenAIIntegrationAccountAuthenticationResponse) MarshalJSON() ([]byte, error) {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse != nil {
		return datadog.Marshal(&obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *AzureOpenAIIntegrationAccountAuthenticationResponse) GetActualInstance() interface{} {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse != nil {
		return obj.AzureOpenAIIntegrationAccountBearerTokenAuthResponse
	}

	// all schemas are nil
	return nil
}
