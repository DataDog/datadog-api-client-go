// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormElementType The kind of input the form element asks for. `user_defined_field` asks for the value of an incident field; `responder_role` asks for a responder to fill a role.
type IncidentTransitionFormElementType string

// List of IncidentTransitionFormElementType.
const (
	INCIDENTTRANSITIONFORMELEMENTTYPE_USER_DEFINED_FIELD IncidentTransitionFormElementType = "user_defined_field"
	INCIDENTTRANSITIONFORMELEMENTTYPE_RESPONDER_ROLE     IncidentTransitionFormElementType = "responder_role"
)

var allowedIncidentTransitionFormElementTypeEnumValues = []IncidentTransitionFormElementType{
	INCIDENTTRANSITIONFORMELEMENTTYPE_USER_DEFINED_FIELD,
	INCIDENTTRANSITIONFORMELEMENTTYPE_RESPONDER_ROLE,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentTransitionFormElementType) GetAllowedValues() []IncidentTransitionFormElementType {
	return allowedIncidentTransitionFormElementTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentTransitionFormElementType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentTransitionFormElementType(value)
	return nil
}

// NewIncidentTransitionFormElementTypeFromValue returns a pointer to a valid IncidentTransitionFormElementType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentTransitionFormElementTypeFromValue(v string) (*IncidentTransitionFormElementType, error) {
	ev := IncidentTransitionFormElementType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentTransitionFormElementType: valid values are %v", v, allowedIncidentTransitionFormElementTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentTransitionFormElementType) IsValid() bool {
	for _, existing := range allowedIncidentTransitionFormElementTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentTransitionFormElementType value.
func (v IncidentTransitionFormElementType) Ptr() *IncidentTransitionFormElementType {
	return &v
}
