// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusCategory The lifecycle category of the status. Incidents in a `live` status are ongoing; incidents in a `resolved` or `completed` status are no longer ongoing.
type IncidentStatusCategory string

// List of IncidentStatusCategory.
const (
	INCIDENTSTATUSCATEGORY_LIVE      IncidentStatusCategory = "live"
	INCIDENTSTATUSCATEGORY_RESOLVED  IncidentStatusCategory = "resolved"
	INCIDENTSTATUSCATEGORY_COMPLETED IncidentStatusCategory = "completed"
)

var allowedIncidentStatusCategoryEnumValues = []IncidentStatusCategory{
	INCIDENTSTATUSCATEGORY_LIVE,
	INCIDENTSTATUSCATEGORY_RESOLVED,
	INCIDENTSTATUSCATEGORY_COMPLETED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentStatusCategory) GetAllowedValues() []IncidentStatusCategory {
	return allowedIncidentStatusCategoryEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentStatusCategory) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentStatusCategory(value)
	return nil
}

// NewIncidentStatusCategoryFromValue returns a pointer to a valid IncidentStatusCategory
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentStatusCategoryFromValue(v string) (*IncidentStatusCategory, error) {
	ev := IncidentStatusCategory(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentStatusCategory: valid values are %v", v, allowedIncidentStatusCategoryEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentStatusCategory) IsValid() bool {
	for _, existing := range allowedIncidentStatusCategoryEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentStatusCategory value.
func (v IncidentStatusCategory) Ptr() *IncidentStatusCategory {
	return &v
}
