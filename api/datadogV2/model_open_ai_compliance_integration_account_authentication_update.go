// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountAuthenticationUpdate - Authentication for updating the OpenAI Compliance integration account. Exactly one method is set.
type OpenAIComplianceIntegrationAccountAuthenticationUpdate struct {
	OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate *OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OpenAIComplianceIntegrationAccountBearerTokenAuthUpdateAsOpenAIComplianceIntegrationAccountAuthenticationUpdate is a convenience function that returns OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate wrapped in OpenAIComplianceIntegrationAccountAuthenticationUpdate.
func OpenAIComplianceIntegrationAccountBearerTokenAuthUpdateAsOpenAIComplianceIntegrationAccountAuthenticationUpdate(v *OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate) OpenAIComplianceIntegrationAccountAuthenticationUpdate {
	return OpenAIComplianceIntegrationAccountAuthenticationUpdate{OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationUpdate) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate
	err = datadog.Unmarshal(data, &obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate)
	if err == nil {
		if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate != nil && obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate.UnparsedObject == nil {
			jsonOpenAIComplianceIntegrationAccountBearerTokenAuthUpdate, _ := datadog.Marshal(obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate)
			if string(jsonOpenAIComplianceIntegrationAccountBearerTokenAuthUpdate) == "{}" { // empty struct
				obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate = nil
			} else {
				match++
			}
		} else {
			obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate = nil
		}
	} else {
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OpenAIComplianceIntegrationAccountAuthenticationUpdate) MarshalJSON() ([]byte, error) {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate != nil {
		return datadog.Marshal(&obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OpenAIComplianceIntegrationAccountAuthenticationUpdate) GetActualInstance() interface{} {
	if obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate != nil {
		return obj.OpenAIComplianceIntegrationAccountBearerTokenAuthUpdate
	}

	// all schemas are nil
	return nil
}
