// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// OpenAIAuditLogsIntegrationAccountBearerTokenAuthType The authentication method type.
type OpenAIAuditLogsIntegrationAccountBearerTokenAuthType string

// List of OpenAIAuditLogsIntegrationAccountBearerTokenAuthType.
const (
	OPENAIAUDITLOGSINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN OpenAIAuditLogsIntegrationAccountBearerTokenAuthType = "bearer_token"
)

var allowedOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeEnumValues = []OpenAIAuditLogsIntegrationAccountBearerTokenAuthType{
	OPENAIAUDITLOGSINTEGRATIONACCOUNTBEARERTOKENAUTHTYPE_BEARER_TOKEN,
}

// GetAllowedValues reeturns the list of possible values.
func (v *OpenAIAuditLogsIntegrationAccountBearerTokenAuthType) GetAllowedValues() []OpenAIAuditLogsIntegrationAccountBearerTokenAuthType {
	return allowedOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *OpenAIAuditLogsIntegrationAccountBearerTokenAuthType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = OpenAIAuditLogsIntegrationAccountBearerTokenAuthType(value)
	return nil
}

// NewOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeFromValue returns a pointer to a valid OpenAIAuditLogsIntegrationAccountBearerTokenAuthType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeFromValue(v string) (*OpenAIAuditLogsIntegrationAccountBearerTokenAuthType, error) {
	ev := OpenAIAuditLogsIntegrationAccountBearerTokenAuthType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for OpenAIAuditLogsIntegrationAccountBearerTokenAuthType: valid values are %v", v, allowedOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v OpenAIAuditLogsIntegrationAccountBearerTokenAuthType) IsValid() bool {
	for _, existing := range allowedOpenAIAuditLogsIntegrationAccountBearerTokenAuthTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to OpenAIAuditLogsIntegrationAccountBearerTokenAuthType value.
func (v OpenAIAuditLogsIntegrationAccountBearerTokenAuthType) Ptr() *OpenAIAuditLogsIntegrationAccountBearerTokenAuthType {
	return &v
}
