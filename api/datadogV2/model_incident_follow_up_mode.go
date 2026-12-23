// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentFollowUpMode The follow-up mode for the incident's organization. `legacy` means the organization uses incident todos. `external` means it uses follow-up drafts and linked work items.
type IncidentFollowUpMode string

// List of IncidentFollowUpMode.
const (
	INCIDENTFOLLOWUPMODE_LEGACY   IncidentFollowUpMode = "legacy"
	INCIDENTFOLLOWUPMODE_EXTERNAL IncidentFollowUpMode = "external"
)

var allowedIncidentFollowUpModeEnumValues = []IncidentFollowUpMode{
	INCIDENTFOLLOWUPMODE_LEGACY,
	INCIDENTFOLLOWUPMODE_EXTERNAL,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentFollowUpMode) GetAllowedValues() []IncidentFollowUpMode {
	return allowedIncidentFollowUpModeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentFollowUpMode) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentFollowUpMode(value)
	return nil
}

// NewIncidentFollowUpModeFromValue returns a pointer to a valid IncidentFollowUpMode
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentFollowUpModeFromValue(v string) (*IncidentFollowUpMode, error) {
	ev := IncidentFollowUpMode(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentFollowUpMode: valid values are %v", v, allowedIncidentFollowUpModeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentFollowUpMode) IsValid() bool {
	for _, existing := range allowedIncidentFollowUpModeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentFollowUpMode value.
func (v IncidentFollowUpMode) Ptr() *IncidentFollowUpMode {
	return &v
}
