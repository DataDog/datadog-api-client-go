// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountAuthenticationResponse - Authentication configured on the OpenAI Compliance integration account.
type OpenAIComplianceIntegrationAccountAuthenticationResponse struct {
	OpenAIComplianceIntegrationAccountBearerTokenAuthResponse *OpenAIComplianceIntegrationAccountBearerTokenAuthResponse

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIComplianceIntegrationAccountBearerTokenAuthResponseAsOpenAIComplianceIntegrationAccountAuthenticationResponse is a convenience function that returns OpenAIComplianceIntegrationAccountBearerTokenAuthResponse wrapped in OpenAIComplianceIntegrationAccountAuthenticationResponse.
func OpenAIComplianceIntegrationAccountBearerTokenAuthResponseAsOpenAIComplianceIntegrationAccountAuthenticationResponse(v *OpenAIComplianceIntegrationAccountBearerTokenAuthResponse) OpenAIComplianceIntegrationAccountAuthenticationResponse {
	return OpenAIComplianceIntegrationAccountAuthenticationResponse{OpenAIComplianceIntegrationAccountBearerTokenAuthResponse: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationResponse) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIComplianceIntegrationAccountBearerTokenAuthResponse
	err = datadog.Unmarshal(data, &obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse)
	if err == nil {
		if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse != nil && obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse.UnparsedObject == nil {
			jsonOpenAIComplianceIntegrationAccountBearerTokenAuthResponse, _ := datadog.Marshal(obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse)
			if string(jsonOpenAIComplianceIntegrationAccountBearerTokenAuthResponse) == "{}" { // empty struct
				obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse = nil
		}
	} else {
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIComplianceIntegrationAccountAuthenticationResponse) MarshalJSON() ([]byte, error) {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse != nil {
		return datadog.Marshal(&obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationResponse) GetActualInstance() interface{} {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse != nil {
		return obj.OpenAIComplianceIntegrationAccountBearerTokenAuthResponse
	}

	// all schemas are nil
	return nil
}
