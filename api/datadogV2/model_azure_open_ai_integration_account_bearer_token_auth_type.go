// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AzureOpenAIIntegrationAccountBearerTokenAuthType The authentication method type.
type AzureOpenAIIntegrationAccountBearerTokenAuthType string

// List of AzureOpenAIIntegrationAccountBearerTokenAuthType.
const (
	AZUREOPENAIINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN AzureOpenAIIntegrationAccountBearerTokenAuthType = "bearer_token"
)

var allowedAzureOpenAIIntegrationAccountBearerTokenAuthTypeEnumValues = []AzureOpenAIIntegrationAccountBearerTokenAuthType{
	AZUREOPENAIINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AzureOpenAIIntegrationAccountBearerTokenAuthType) GetAllowedValues() []AzureOpenAIIntegrationAccountBearerTokenAuthType {
	return allowedAzureOpenAIIntegrationAccountBearerTokenAuthTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AzureOpenAIIntegrationAccountBearerTokenAuthType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AzureOpenAIIntegrationAccountBearerTokenAuthType(value)
	return nil
}

// NewAzureOpenAIIntegrationAccountBearerTokenAuthTypeFromValue returns a pointer to a valid AzureOpenAIIntegrationAccountBearerTokenAuthType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAzureOpenAIIntegrationAccountBearerTokenAuthTypeFromValue(v string) (*AzureOpenAIIntegrationAccountBearerTokenAuthType, error) {
	ev := AzureOpenAIIntegrationAccountBearerTokenAuthType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AzureOpenAIIntegrationAccountBearerTokenAuthType: valid values are %v", v, allowedAzureOpenAIIntegrationAccountBearerTokenAuthTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AzureOpenAIIntegrationAccountBearerTokenAuthType) IsValid() bool {
	for _, existing := range allowedAzureOpenAIIntegrationAccountBearerTokenAuthTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AzureOpenAIIntegrationAccountBearerTokenAuthType value.
func (v AzureOpenAIIntegrationAccountBearerTokenAuthType) Ptr() *AzureOpenAIIntegrationAccountBearerTokenAuthType {
	return &v
}
