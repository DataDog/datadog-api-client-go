// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountAuthenticationRequest - Authentication for creating the OpenAI Compliance integration account. Exactly one method is set.
type OpenAIComplianceIntegrationAccountAuthenticationRequest struct {
	OpenAIComplianceIntegrationAccountBearerTokenAuthRequest *OpenAIComplianceIntegrationAccountBearerTokenAuthRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIComplianceIntegrationAccountBearerTokenAuthRequestAsOpenAIComplianceIntegrationAccountAuthenticationRequest is a convenience function that returns OpenAIComplianceIntegrationAccountBearerTokenAuthRequest wrapped in OpenAIComplianceIntegrationAccountAuthenticationRequest.
func OpenAIComplianceIntegrationAccountBearerTokenAuthRequestAsOpenAIComplianceIntegrationAccountAuthenticationRequest(v *OpenAIComplianceIntegrationAccountBearerTokenAuthRequest) OpenAIComplianceIntegrationAccountAuthenticationRequest {
	return OpenAIComplianceIntegrationAccountAuthenticationRequest{OpenAIComplianceIntegrationAccountBearerTokenAuthRequest: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIComplianceIntegrationAccountBearerTokenAuthRequest
	err = datadog.Unmarshal(data, &obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest)
	if err == nil {
		if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest != nil && obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest.UnparsedObject == nil {
			jsonOpenAIComplianceIntegrationAccountBearerTokenAuthRequest, _ := datadog.Marshal(obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest)
			if string(jsonOpenAIComplianceIntegrationAccountBearerTokenAuthRequest) == "{}" { // empty struct
				obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest = nil
		}
	} else {
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIComplianceIntegrationAccountAuthenticationRequest) MarshalJSON() ([]byte, error) {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest != nil {
		return datadog.Marshal(&obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationRequest) GetActualInstance() interface{} {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest != nil {
		return obj.OpenAIComplianceIntegrationAccountBearerTokenAuthRequest
	}

	// all schemas are nil
	return nil
}
