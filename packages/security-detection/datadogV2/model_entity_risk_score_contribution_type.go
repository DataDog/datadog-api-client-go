// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskScoreContributionType Whether the contribution is applied as points or as a multiplier.
type EntityRiskScoreContributionType string

// List of EntityRiskScoreContributionType.
const (
	ENTITYRISKSCORECONTRIBUTIONTYPE_POINTS     EntityRiskScoreContributionType = "points"
	ENTITYRISKSCORECONTRIBUTIONTYPE_MULTIPLIER EntityRiskScoreContributionType = "multiplier"
)

var allowedEntityRiskScoreContributionTypeEnumValues = []EntityRiskScoreContributionType{
	ENTITYRISKSCORECONTRIBUTIONTYPE_POINTS,
	ENTITYRISKSCORECONTRIBUTIONTYPE_MULTIPLIER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EntityRiskScoreContributionType) GetAllowedValues() []EntityRiskScoreContributionType {
	return allowedEntityRiskScoreContributionTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EntityRiskScoreContributionType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EntityRiskScoreContributionType(value)
	return nil
}

// NewEntityRiskScoreContributionTypeFromValue returns a pointer to a valid EntityRiskScoreContributionType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEntityRiskScoreContributionTypeFromValue(v string) (*EntityRiskScoreContributionType, error) {
	ev := EntityRiskScoreContributionType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EntityRiskScoreContributionType: valid values are %v", v, allowedEntityRiskScoreContributionTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EntityRiskScoreContributionType) IsValid() bool {
	for _, existing := range allowedEntityRiskScoreContributionTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EntityRiskScoreContributionType value.
func (v EntityRiskScoreContributionType) Ptr() *EntityRiskScoreContributionType {
	return &v
}
