// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// AiGatewayDeletionEffectAction Change applied to the affected resource on confirmation.
type AiGatewayDeletionEffectAction string

// List of AiGatewayDeletionEffectAction.
const (
	AIGATEWAYDELETIONEFFECTACTION_DELETE AiGatewayDeletionEffectAction = "delete"
	AIGATEWAYDELETIONEFFECTACTION_PAUSE  AiGatewayDeletionEffectAction = "pause"
	AIGATEWAYDELETIONEFFECTACTION_UPDATE AiGatewayDeletionEffectAction = "update"
)

var allowedAiGatewayDeletionEffectActionEnumValues = []AiGatewayDeletionEffectAction{
	AIGATEWAYDELETIONEFFECTACTION_DELETE,
	AIGATEWAYDELETIONEFFECTACTION_PAUSE,
	AIGATEWAYDELETIONEFFECTACTION_UPDATE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayDeletionEffectAction) GetAllowedValues() []AiGatewayDeletionEffectAction {
	return allowedAiGatewayDeletionEffectActionEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayDeletionEffectAction) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayDeletionEffectAction(value)
	return nil
}

// NewAiGatewayDeletionEffectActionFromValue returns a pointer to a valid AiGatewayDeletionEffectAction
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayDeletionEffectActionFromValue(v string) (*AiGatewayDeletionEffectAction, error) {
	ev := AiGatewayDeletionEffectAction(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayDeletionEffectAction: valid values are %v", v, allowedAiGatewayDeletionEffectActionEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayDeletionEffectAction) IsValid() bool {
	for _, existing := range allowedAiGatewayDeletionEffectActionEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayDeletionEffectAction value.
func (v AiGatewayDeletionEffectAction) Ptr() *AiGatewayDeletionEffectAction {
	return &v
}
