// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationAccountAuthenticationRequest - Authentication for creating the OpenAI Audit Logs integration account. Exactly one method is set.
type OpenAIAuditLogsIntegrationAccountAuthenticationRequest struct {
	OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest *OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequestAsOpenAIAuditLogsIntegrationAccountAuthenticationRequest is a convenience function that returns OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest wrapped in OpenAIAuditLogsIntegrationAccountAuthenticationRequest.
func OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequestAsOpenAIAuditLogsIntegrationAccountAuthenticationRequest(v *OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest) OpenAIAuditLogsIntegrationAccountAuthenticationRequest {
	return OpenAIAuditLogsIntegrationAccountAuthenticationRequest{OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest
	err = datadog.Unmarshal(data, &obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest)
	if err == nil {
		if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest != nil && obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest.UnparsedObject == nil {
			jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest, _ := datadog.Marshal(obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest)
			if string(jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest) == "{}" { // empty struct
				obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest = nil
		}
	} else {
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIAuditLogsIntegrationAccountAuthenticationRequest) MarshalJSON() ([]byte, error) {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest != nil {
		return datadog.Marshal(&obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationRequest) GetActualInstance() interface{} {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest != nil {
		return obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthRequest
	}

	// all schemas are nil
	return nil
}
