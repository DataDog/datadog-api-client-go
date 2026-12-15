// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationAccountAuthenticationUpdate - Authentication for updating the OpenAI Audit Logs integration account. Exactly one method is set.
type OpenAIAuditLogsIntegrationAccountAuthenticationUpdate struct {
	OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate *OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdateAsOpenAIAuditLogsIntegrationAccountAuthenticationUpdate is a convenience function that returns OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate wrapped in OpenAIAuditLogsIntegrationAccountAuthenticationUpdate.
func OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdateAsOpenAIAuditLogsIntegrationAccountAuthenticationUpdate(v *OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate) OpenAIAuditLogsIntegrationAccountAuthenticationUpdate {
	return OpenAIAuditLogsIntegrationAccountAuthenticationUpdate{OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationUpdate) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate
	err = datadog.Unmarshal(data, &obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate)
	if err == nil {
		if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate != nil && obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate.UnparsedObject == nil {
			jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate, _ := datadog.Marshal(obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate)
			if string(jsonOpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate) == "{}" { // empty struct
				obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate = nil
		}
	} else {
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIAuditLogsIntegrationAccountAuthenticationUpdate) MarshalJSON() ([]byte, error) {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate != nil {
		return datadog.Marshal(&obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIAuditLogsIntegrationAccountAuthenticationUpdate) GetActualInstance() interface{} {
	if obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate != nil {
		return obj.OpenAIAuditLogsIntegrationAccountBearerTokenAuthUpdate
	}

	// all schemas are nil
	return nil
}
