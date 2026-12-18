// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OpenAIComplianceIntegrationAccountBearerTokenAuthType The authentication method type.
type OpenAIComplianceIntegrationAccountBearerTokenAuthType string

// List of OpenAIComplianceIntegrationAccountBearerTokenAuthType.
const (
	OPENAICOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN OpenAIComplianceIntegrationAccountBearerTokenAuthType = "bearer_token"
)

var allowedOpenAIComplianceIntegrationAccountBearerTokenAuthTypeEnumValues = []OpenAIComplianceIntegrationAccountBearerTokenAuthType{
	OPENAICOMPLIANCEINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OpenAIComplianceIntegrationAccountBearerTokenAuthType) GetAllowedValues() []OpenAIComplianceIntegrationAccountBearerTokenAuthType {
	return allowedOpenAIComplianceIntegrationAccountBearerTokenAuthTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OpenAIComplianceIntegrationAccountBearerTokenAuthType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OpenAIComplianceIntegrationAccountBearerTokenAuthType(value)
	return nil
}

// NewOpenAIComplianceIntegrationAccountBearerTokenAuthTypeFromValue returns a pointer to a valid OpenAIComplianceIntegrationAccountBearerTokenAuthType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOpenAIComplianceIntegrationAccountBearerTokenAuthTypeFromValue(v string) (*OpenAIComplianceIntegrationAccountBearerTokenAuthType, error) {
	ev := OpenAIComplianceIntegrationAccountBearerTokenAuthType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OpenAIComplianceIntegrationAccountBearerTokenAuthType: valid values are %v", v, allowedOpenAIComplianceIntegrationAccountBearerTokenAuthTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OpenAIComplianceIntegrationAccountBearerTokenAuthType) IsValid() bool {
	for _, existing := range allowedOpenAIComplianceIntegrationAccountBearerTokenAuthTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OpenAIComplianceIntegrationAccountBearerTokenAuthType value.
func (v OpenAIComplianceIntegrationAccountBearerTokenAuthType) Ptr() *OpenAIComplianceIntegrationAccountBearerTokenAuthType {
	return &v
}
