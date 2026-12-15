// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountAuthenticationRequest - Authentication for creating the Azure OpenAI integration account. Exactly one method is set.
type AzureOpenAIIntegrationAccountAuthenticationRequest struct {
	AzureOpenAIIntegrationAccountBearerTokenAuthRequest *AzureOpenAIIntegrationAccountBearerTokenAuthRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// AzureOpenAIIntegrationAccountBearerTokenAuthRequestAsAzureOpenAIIntegrationAccountAuthenticationRequest is a convenience function that returns AzureOpenAIIntegrationAccountBearerTokenAuthRequest wrapped in AzureOpenAIIntegrationAccountAuthenticationRequest.
func AzureOpenAIIntegrationAccountBearerTokenAuthRequestAsAzureOpenAIIntegrationAccountAuthenticationRequest(v *AzureOpenAIIntegrationAccountBearerTokenAuthRequest) AzureOpenAIIntegrationAccountAuthenticationRequest {
	return AzureOpenAIIntegrationAccountAuthenticationRequest{AzureOpenAIIntegrationAccountBearerTokenAuthRequest: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *AzureOpenAIIntegrationAccountAuthenticationRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into AzureOpenAIIntegrationAccountBearerTokenAuthRequest
	err = datadog.Unmarshal(data, &obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest)
	if err == nil {
		if obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest != nil && obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest.UnparsedObject == nil {
			jsonAzureOpenAIIntegrationAccountBearerTokenAuthRequest, _ := datadog.Marshal(obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest)
			if string(jsonAzureOpenAIIntegrationAccountBearerTokenAuthRequest) == "{}" { // empty struct
				obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest = nil
			} else {
				match++
			}
		} else {
			obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest = nil
		}
	} else {
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj AzureOpenAIIntegrationAccountAuthenticationRequest) MarshalJSON() ([]byte, error) {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest != nil {
		return datadog.Marshal(&obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *AzureOpenAIIntegrationAccountAuthenticationRequest) GetActualInstance() interface{} {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest != nil {
		return obj.AzureOpenAIIntegrationAccountBearerTokenAuthRequest
	}

	// all schemas are nil
	return nil
}
