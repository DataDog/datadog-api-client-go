// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorType The contributor type.
type EntityRiskContributorType string

// List of EntityRiskContributorType.
const (
	ENTITYRISKCONTRIBUTORTYPE_DETECTION_RULE   EntityRiskContributorType = "detection_rule"
	ENTITYRISKCONTRIBUTORTYPE_MISCONFIGURATION EntityRiskContributorType = "misconfiguration"
	ENTITYRISKCONTRIBUTORTYPE_IDENTITY_RISK    EntityRiskContributorType = "identity_risk"
)

var allowedEntityRiskContributorTypeEnumValues = []EntityRiskContributorType{
	ENTITYRISKCONTRIBUTORTYPE_DETECTION_RULE,
	ENTITYRISKCONTRIBUTORTYPE_MISCONFIGURATION,
	ENTITYRISKCONTRIBUTORTYPE_IDENTITY_RISK,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EntityRiskContributorType) GetAllowedValues() []EntityRiskContributorType {
	return allowedEntityRiskContributorTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EntityRiskContributorType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EntityRiskContributorType(value)
	return nil
}

// NewEntityRiskContributorTypeFromValue returns a pointer to a valid EntityRiskContributorType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEntityRiskContributorTypeFromValue(v string) (*EntityRiskContributorType, error) {
	ev := EntityRiskContributorType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EntityRiskContributorType: valid values are %v", v, allowedEntityRiskContributorTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EntityRiskContributorType) IsValid() bool {
	for _, existing := range allowedEntityRiskContributorTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EntityRiskContributorType value.
func (v EntityRiskContributorType) Ptr() *EntityRiskContributorType {
	return &v
}
