// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorStatsElementType The contributor type these statistics describe.
type EntityRiskContributorStatsElementType string

// List of EntityRiskContributorStatsElementType.
const (
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_SIGNALS           EntityRiskContributorStatsElementType = "signals"
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_MISCONFIGURATIONS EntityRiskContributorStatsElementType = "misconfigurations"
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_IDENTITY_RISKS    EntityRiskContributorStatsElementType = "identity_risks"
)

var allowedEntityRiskContributorStatsElementTypeEnumValues = []EntityRiskContributorStatsElementType{
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_SIGNALS,
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_MISCONFIGURATIONS,
	ENTITYRISKCONTRIBUTORSTATSELEMENTTYPE_IDENTITY_RISKS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EntityRiskContributorStatsElementType) GetAllowedValues() []EntityRiskContributorStatsElementType {
	return allowedEntityRiskContributorStatsElementTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EntityRiskContributorStatsElementType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EntityRiskContributorStatsElementType(value)
	return nil
}

// NewEntityRiskContributorStatsElementTypeFromValue returns a pointer to a valid EntityRiskContributorStatsElementType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEntityRiskContributorStatsElementTypeFromValue(v string) (*EntityRiskContributorStatsElementType, error) {
	ev := EntityRiskContributorStatsElementType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EntityRiskContributorStatsElementType: valid values are %v", v, allowedEntityRiskContributorStatsElementTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EntityRiskContributorStatsElementType) IsValid() bool {
	for _, existing := range allowedEntityRiskContributorStatsElementTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EntityRiskContributorStatsElementType value.
func (v EntityRiskContributorStatsElementType) Ptr() *EntityRiskContributorStatsElementType {
	return &v
}
