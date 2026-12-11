// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayRoutingRuleFallbackStatusCode Provider HTTP status that the routing rule falls back on, in addition to the statuses the gateway already
// retries. Only statuses the gateway otherwise returns to the caller can be listed.
type AiGatewayRoutingRuleFallbackStatusCode int32

// List of AiGatewayRoutingRuleFallbackStatusCode.
const (
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_BAD_REQUEST          AiGatewayRoutingRuleFallbackStatusCode = 400
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_NOT_FOUND            AiGatewayRoutingRuleFallbackStatusCode = 404
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_CONFLICT             AiGatewayRoutingRuleFallbackStatusCode = 409
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_PAYLOAD_TOO_LARGE    AiGatewayRoutingRuleFallbackStatusCode = 413
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_UNPROCESSABLE_ENTITY AiGatewayRoutingRuleFallbackStatusCode = 422
)

var allowedAiGatewayRoutingRuleFallbackStatusCodeEnumValues = []AiGatewayRoutingRuleFallbackStatusCode{
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_BAD_REQUEST,
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_NOT_FOUND,
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_CONFLICT,
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_PAYLOAD_TOO_LARGE,
	AIGATEWAYROUTINGRULEFALLBACKSTATUSCODE_UNPROCESSABLE_ENTITY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayRoutingRuleFallbackStatusCode) GetAllowedValues() []AiGatewayRoutingRuleFallbackStatusCode {
	return allowedAiGatewayRoutingRuleFallbackStatusCodeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayRoutingRuleFallbackStatusCode) UnmarshalJSON(src []byte) error {
	var value int32
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayRoutingRuleFallbackStatusCode(value)
	return nil
}

// NewAiGatewayRoutingRuleFallbackStatusCodeFromValue returns a pointer to a valid AiGatewayRoutingRuleFallbackStatusCode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayRoutingRuleFallbackStatusCodeFromValue(v int32) (*AiGatewayRoutingRuleFallbackStatusCode, error) {
	ev := AiGatewayRoutingRuleFallbackStatusCode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayRoutingRuleFallbackStatusCode: valid values are %v", v, allowedAiGatewayRoutingRuleFallbackStatusCodeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayRoutingRuleFallbackStatusCode) IsValid() bool {
	for _, existing := range allowedAiGatewayRoutingRuleFallbackStatusCodeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayRoutingRuleFallbackStatusCode value.
func (v AiGatewayRoutingRuleFallbackStatusCode) Ptr() *AiGatewayRoutingRuleFallbackStatusCode {
	return &v
}
