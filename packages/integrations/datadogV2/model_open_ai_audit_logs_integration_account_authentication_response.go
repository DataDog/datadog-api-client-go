// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationAccountAuthenticationResponse - Authentication configured on the OpenAI Audit Logs integration account.
type OpenAIAuditLogsIntegrationAccountAuthenticationResponse struct {
	OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse *OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponseAsOpenAIAuditLogsIntegrationAccountAuthenticationResponse is a convenience function that returns OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse wrapped in OpenAIAuditLogsIntegrationAccountAuthenticationResponse.
func OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponseAsOpenAIAuditLogsIntegrationAccountAuthenticationResponse(v *OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse) OpenAIAuditLogsIntegrationAccountAuthenticationResponse {
	return OpenAIAuditLogsIntegrationAccountAuthenticationResponse{OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationResponse) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse
	err = datadog.Unmarshal(data, &obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse)
	if err == nil {
		if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse != nil && obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse.UnparsedObject == nil {
			jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse, _ := datadog.Marshal(obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse)
			if string(jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse) == "{}" { // empty struct
				obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse = nil
		}
	} else {
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIAuditLogsIntegrationAccountAuthenticationResponse) MarshalJSON() ([]byte, error) {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse != nil {
		return datadog.Marshal(&obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationResponse) GetActualInstance() interface{} {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse != nil {
		return obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthResponse
	}

	// all schemas are nil
	return nil
}
