// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayDeletionEffectKind Kind of resource affected by deletion.
type AiGatewayDeletionEffectKind string

// List of AiGatewayDeletionEffectKind.
const (
	AIGATEWAYDELETIONEFFECTKIND_ROUTE   AiGatewayDeletionEffectKind = "route"
	AIGATEWAYDELETIONEFFECTKIND_POLICY  AiGatewayDeletionEffectKind = "policy"
	AIGATEWAYDELETIONEFFECTKIND_BINDING AiGatewayDeletionEffectKind = "binding"
	AIGATEWAYDELETIONEFFECTKIND_CATALOG AiGatewayDeletionEffectKind = "catalog"
)

var allowedAiGatewayDeletionEffectKindEnumValues = []AiGatewayDeletionEffectKind{
	AIGATEWAYDELETIONEFFECTKIND_ROUTE,
	AIGATEWAYDELETIONEFFECTKIND_POLICY,
	AIGATEWAYDELETIONEFFECTKIND_BINDING,
	AIGATEWAYDELETIONEFFECTKIND_CATALOG,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayDeletionEffectKind) GetAllowedValues() []AiGatewayDeletionEffectKind {
	return allowedAiGatewayDeletionEffectKindEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayDeletionEffectKind) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayDeletionEffectKind(value)
	return nil
}

// NewAiGatewayDeletionEffectKindFromValue returns a pointer to a valid AiGatewayDeletionEffectKind
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayDeletionEffectKindFromValue(v string) (*AiGatewayDeletionEffectKind, error) {
	ev := AiGatewayDeletionEffectKind(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayDeletionEffectKind: valid values are %v", v, allowedAiGatewayDeletionEffectKindEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayDeletionEffectKind) IsValid() bool {
	for _, existing := range allowedAiGatewayDeletionEffectKindEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayDeletionEffectKind value.
func (v AiGatewayDeletionEffectKind) Ptr() *AiGatewayDeletionEffectKind {
	return &v
}
