// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentPostmortemStatus The review status of the postmortem.
type IncidentPostmortemStatus string

// List of IncidentPostmortemStatus.
const (
	INCIDENTPOSTMORTEMSTATUS_DRAFT     IncidentPostmortemStatus = "draft"
	INCIDENTPOSTMORTEMSTATUS_IN_REVIEW IncidentPostmortemStatus = "in_review"
	INCIDENTPOSTMORTEMSTATUS_COMPLETED IncidentPostmortemStatus = "completed"
)

var allowedIncidentPostmortemStatusEnumValues = []IncidentPostmortemStatus{
	INCIDENTPOSTMORTEMSTATUS_DRAFT,
	INCIDENTPOSTMORTEMSTATUS_IN_REVIEW,
	INCIDENTPOSTMORTEMSTATUS_COMPLETED,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentPostmortemStatus) GetAllowedValues() []IncidentPostmortemStatus {
	return allowedIncidentPostmortemStatusEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentPostmortemStatus) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentPostmortemStatus(value)
	return nil
}

// NewIncidentPostmortemStatusFromValue returns a pointer to a valid IncidentPostmortemStatus
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentPostmortemStatusFromValue(v string) (*IncidentPostmortemStatus, error) {
	ev := IncidentPostmortemStatus(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentPostmortemStatus: valid values are %v", v, allowedIncidentPostmortemStatusEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentPostmortemStatus) IsValid() bool {
	for _, existing := range allowedIncidentPostmortemStatusEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentPostmortemStatus value.
func (v IncidentPostmortemStatus) Ptr() *IncidentPostmortemStatus {
	return &v
}
