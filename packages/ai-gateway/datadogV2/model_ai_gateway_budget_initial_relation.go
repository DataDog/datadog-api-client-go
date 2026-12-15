// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// AiGatewayBudgetInitialRelation View or Edit access granted to restriction policy principals.
type AiGatewayBudgetInitialRelation string

// List of AiGatewayBudgetInitialRelation.
const (
	AIGATEWAYBUDGETINITIALRELATION_VIEWER AiGatewayBudgetInitialRelation = "viewer"
	AIGATEWAYBUDGETINITIALRELATION_EDITOR AiGatewayBudgetInitialRelation = "editor"
)

var allowedAiGatewayBudgetInitialRelationEnumValues = []AiGatewayBudgetInitialRelation{
	AIGATEWAYBUDGETINITIALRELATION_VIEWER,
	AIGATEWAYBUDGETINITIALRELATION_EDITOR,
}

// GetAllowedValues reeturns the list of possible values.
func (v *AiGatewayBudgetInitialRelation) GetAllowedValues() []AiGatewayBudgetInitialRelation {
	return allowedAiGatewayBudgetInitialRelationEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *AiGatewayBudgetInitialRelation) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = AiGatewayBudgetInitialRelation(value)
	return nil
}

// NewAiGatewayBudgetInitialRelationFromValue returns a pointer to a valid AiGatewayBudgetInitialRelation
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewAiGatewayBudgetInitialRelationFromValue(v string) (*AiGatewayBudgetInitialRelation, error) {
	ev := AiGatewayBudgetInitialRelation(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for AiGatewayBudgetInitialRelation: valid values are %v", v, allowedAiGatewayBudgetInitialRelationEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v AiGatewayBudgetInitialRelation) IsValid() bool {
	for _, existing := range allowedAiGatewayBudgetInitialRelationEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to AiGatewayBudgetInitialRelation value.
func (v AiGatewayBudgetInitialRelation) Ptr() *AiGatewayBudgetInitialRelation {
	return &v
}
