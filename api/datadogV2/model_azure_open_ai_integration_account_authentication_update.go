// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountAuthenticationUpdate - Authentication for updating the Azure OpenAI integration account. Exactly one method is set.
type AzureOpenAIIntegrationAccountAuthenticationUpdate struct {
	AzureOpenAIIntegrationAccountBearerTokenAuthUpdate *AzureOpenAIIntegrationAccountBearerTokenAuthUpdate

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// AzureOpenAIIntegrationAccountBearerTokenAuthUpdateAsAzureOpenAIIntegrationAccountAuthenticationUpdate is a convenience function that returns AzureOpenAIIntegrationAccountBearerTokenAuthUpdate wrapped in AzureOpenAIIntegrationAccountAuthenticationUpdate.
func AzureOpenAIIntegrationAccountBearerTokenAuthUpdateAsAzureOpenAIIntegrationAccountAuthenticationUpdate(v *AzureOpenAIIntegrationAccountBearerTokenAuthUpdate) AzureOpenAIIntegrationAccountAuthenticationUpdate {
	return AzureOpenAIIntegrationAccountAuthenticationUpdate{AzureOpenAIIntegrationAccountBearerTokenAuthUpdate: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *AzureOpenAIIntegrationAccountAuthenticationUpdate) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into AzureOpenAIIntegrationAccountBearerTokenAuthUpdate
	err = datadog.Unmarshal(data, &obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate)
	if err == nil {
		if obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate != nil && obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate.UnparsedObject == nil {
			jsonAzureOpenAIIntegrationAccountBearerTokenAuthUpdate, _ := datadog.Marshal(obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate)
			if string(jsonAzureOpenAIIntegrationAccountBearerTokenAuthUpdate) == "{}" { // empty struct
				obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate = nil
			} else {
				match++
			}
		} else {
			obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate = nil
		}
	} else {
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj AzureOpenAIIntegrationAccountAuthenticationUpdate) MarshalJSON() ([]byte, error) {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate != nil {
		return datadog.Marshal(&obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *AzureOpenAIIntegrationAccountAuthenticationUpdate) GetActualInstance() interface{} {
	if obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate != nil {
		return obj.AzureOpenAIIntegrationAccountBearerTokenAuthUpdate
	}

	// all schemas are nil
	return nil
}
