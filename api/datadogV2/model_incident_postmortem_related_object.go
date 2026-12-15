// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentPostmortemRelatedObject A related resource that can be included with an incident postmortem.
type IncidentPostmortemRelatedObject string

// List of IncidentPostmortemRelatedObject.
const (
	INCIDENTPOSTMORTEMRELATEDOBJECT_INCIDENT                   IncidentPostmortemRelatedObject = "incident"
	INCIDENTPOSTMORTEMRELATEDOBJECT_LAST_MODIFIED_BY_USER      IncidentPostmortemRelatedObject = "last_modified_by_user"
	INCIDENTPOSTMORTEMRELATEDOBJECT_POSTMORTEM_OWNER_USER      IncidentPostmortemRelatedObject = "postmortem_owner_user"
	INCIDENTPOSTMORTEMRELATEDOBJECT_POSTMORTEM_OWNER_RESPONDER IncidentPostmortemRelatedObject = "postmortem_owner_responder"
)

var allowedIncidentPostmortemRelatedObjectEnumValues = []IncidentPostmortemRelatedObject{
	INCIDENTPOSTMORTEMRELATEDOBJECT_INCIDENT,
	INCIDENTPOSTMORTEMRELATEDOBJECT_LAST_MODIFIED_BY_USER,
	INCIDENTPOSTMORTEMRELATEDOBJECT_POSTMORTEM_OWNER_USER,
	INCIDENTPOSTMORTEMRELATEDOBJECT_POSTMORTEM_OWNER_RESPONDER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentPostmortemRelatedObject) GetAllowedValues() []IncidentPostmortemRelatedObject {
	return allowedIncidentPostmortemRelatedObjectEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentPostmortemRelatedObject) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentPostmortemRelatedObject(value)
	return nil
}

// NewIncidentPostmortemRelatedObjectFromValue returns a pointer to a valid IncidentPostmortemRelatedObject
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentPostmortemRelatedObjectFromValue(v string) (*IncidentPostmortemRelatedObject, error) {
	ev := IncidentPostmortemRelatedObject(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentPostmortemRelatedObject: valid values are %v", v, allowedIncidentPostmortemRelatedObjectEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentPostmortemRelatedObject) IsValid() bool {
	for _, existing := range allowedIncidentPostmortemRelatedObjectEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentPostmortemRelatedObject value.
func (v IncidentPostmortemRelatedObject) Ptr() *IncidentPostmortemRelatedObject {
	return &v
}
