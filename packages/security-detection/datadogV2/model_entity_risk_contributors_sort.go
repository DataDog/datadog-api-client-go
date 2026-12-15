// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorsSort Sort key for the returned contributors. Add a `-` prefix to sort in descending order.
type EntityRiskContributorsSort string

// List of EntityRiskContributorsSort.
const (
	ENTITYRISKCONTRIBUTORSSORT_SCORE_IMPACT_ASCENDING  EntityRiskContributorsSort = "score_contribution.score_impact"
	ENTITYRISKCONTRIBUTORSSORT_SCORE_IMPACT_DESCENDING EntityRiskContributorsSort = "-score_contribution.score_impact"
	ENTITYRISKCONTRIBUTORSSORT_LAST_SEEN_AT_ASCENDING  EntityRiskContributorsSort = "last_seen_at"
	ENTITYRISKCONTRIBUTORSSORT_LAST_SEEN_AT_DESCENDING EntityRiskContributorsSort = "-last_seen_at"
	ENTITYRISKCONTRIBUTORSSORT_SEVERITY_ASCENDING      EntityRiskContributorsSort = "severity"
	ENTITYRISKCONTRIBUTORSSORT_SEVERITY_DESCENDING     EntityRiskContributorsSort = "-severity"
)

var allowedEntityRiskContributorsSortEnumValues = []EntityRiskContributorsSort{
	ENTITYRISKCONTRIBUTORSSORT_SCORE_IMPACT_ASCENDING,
	ENTITYRISKCONTRIBUTORSSORT_SCORE_IMPACT_DESCENDING,
	ENTITYRISKCONTRIBUTORSSORT_LAST_SEEN_AT_ASCENDING,
	ENTITYRISKCONTRIBUTORSSORT_LAST_SEEN_AT_DESCENDING,
	ENTITYRISKCONTRIBUTORSSORT_SEVERITY_ASCENDING,
	ENTITYRISKCONTRIBUTORSSORT_SEVERITY_DESCENDING,
}

// GetAllowedValues reeturns the list of possible values.
func (v *EntityRiskContributorsSort) GetAllowedValues() []EntityRiskContributorsSort {
	return allowedEntityRiskContributorsSortEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *EntityRiskContributorsSort) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = EntityRiskContributorsSort(value)
	return nil
}

// NewEntityRiskContributorsSortFromValue returns a pointer to a valid EntityRiskContributorsSort
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewEntityRiskContributorsSortFromValue(v string) (*EntityRiskContributorsSort, error) {
	ev := EntityRiskContributorsSort(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for EntityRiskContributorsSort: valid values are %v", v, allowedEntityRiskContributorsSortEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v EntityRiskContributorsSort) IsValid() bool {
	for _, existing := range allowedEntityRiskContributorsSortEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to EntityRiskContributorsSort value.
func (v EntityRiskContributorsSort) Ptr() *EntityRiskContributorsSort {
	return &v
}
