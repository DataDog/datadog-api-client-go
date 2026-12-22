// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayRoutingRepairReason A route paused with `decision_provider_removed` needs a replacement decision provider. A route paused with `unsupported_ordering` needs a supported routing order. Saving a valid routing configuration resumes the route.
type AiGatewayRoutingRepairReason string

// List of AiGatewayRoutingRepairReason.
const (
	AIGATEWAYROUTINGREPAIRREASON_DECISION_PROVIDER_REMOVED AiGatewayRoutingRepairReason = "decision_provider_removed"
	AIGATEWAYROUTINGREPAIRREASON_UNSUPPORTED_ORDERING      AiGatewayRoutingRepairReason = "unsupported_ordering"
)

var allowedAiGatewayRoutingRepairReasonEnumValues = []AiGatewayRoutingRepairReason{
	AIGATEWAYROUTINGREPAIRREASON_DECISION_PROVIDER_REMOVED,
	AIGATEWAYROUTINGREPAIRREASON_UNSUPPORTED_ORDERING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayRoutingRepairReason) GetAllowedValues() []AiGatewayRoutingRepairReason {
	return allowedAiGatewayRoutingRepairReasonEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayRoutingRepairReason) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayRoutingRepairReason(value)
	return nil
}

// NewAiGatewayRoutingRepairReasonFromValue returns a pointer to a valid AiGatewayRoutingRepairReason
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayRoutingRepairReasonFromValue(v string) (*AiGatewayRoutingRepairReason, error) {
	ev := AiGatewayRoutingRepairReason(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayRoutingRepairReason: valid values are %v", v, allowedAiGatewayRoutingRepairReasonEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayRoutingRepairReason) IsValid() bool {
	for _, existing := range allowedAiGatewayRoutingRepairReasonEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayRoutingRepairReason value.
func (v AiGatewayRoutingRepairReason) Ptr() *AiGatewayRoutingRepairReason {
	return &v
}
