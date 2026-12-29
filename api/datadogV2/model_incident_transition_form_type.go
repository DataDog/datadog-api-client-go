// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentTransitionFormType Incident transition form resource type.
type IncidentTransitionFormType string

// List of IncidentTransitionFormType.
const (
	INCIDENTTRANSITIONFORMTYPE_TRANSITION_FORMS IncidentTransitionFormType = "transition_forms"
)

var allowedIncidentTransitionFormTypeEnumValues = []IncidentTransitionFormType{
	INCIDENTTRANSITIONFORMTYPE_TRANSITION_FORMS,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentTransitionFormType) GetAllowedValues() []IncidentTransitionFormType {
	return allowedIncidentTransitionFormTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentTransitionFormType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentTransitionFormType(value)
	return nil
}

// NewIncidentTransitionFormTypeFromValue returns a pointer to a valid IncidentTransitionFormType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentTransitionFormTypeFromValue(v string) (*IncidentTransitionFormType, error) {
	ev := IncidentTransitionFormType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentTransitionFormType: valid values are %v", v, allowedIncidentTransitionFormTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentTransitionFormType) IsValid() bool {
	for _, existing := range allowedIncidentTransitionFormTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentTransitionFormType value.
func (v IncidentTransitionFormType) Ptr() *IncidentTransitionFormType {
	return &v
}
