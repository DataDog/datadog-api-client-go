// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// IncidentStatusColor The color used to display the status.
type IncidentStatusColor string

// List of IncidentStatusColor.
const (
	INCIDENTSTATUSCOLOR_RED    IncidentStatusColor = "red"
	INCIDENTSTATUSCOLOR_AMBER  IncidentStatusColor = "amber"
	INCIDENTSTATUSCOLOR_ORANGE IncidentStatusColor = "orange"
	INCIDENTSTATUSCOLOR_YELLOW IncidentStatusColor = "yellow"
	INCIDENTSTATUSCOLOR_GREEN  IncidentStatusColor = "green"
	INCIDENTSTATUSCOLOR_PURPLE IncidentStatusColor = "purple"
	INCIDENTSTATUSCOLOR_GREY   IncidentStatusColor = "grey"
)

var allowedIncidentStatusColorEnumValues = []IncidentStatusColor{
	INCIDENTSTATUSCOLOR_RED,
	INCIDENTSTATUSCOLOR_AMBER,
	INCIDENTSTATUSCOLOR_ORANGE,
	INCIDENTSTATUSCOLOR_YELLOW,
	INCIDENTSTATUSCOLOR_GREEN,
	INCIDENTSTATUSCOLOR_PURPLE,
	INCIDENTSTATUSCOLOR_GREY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *IncidentStatusColor) GetAllowedValues() []IncidentStatusColor {
	return allowedIncidentStatusColorEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *IncidentStatusColor) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = IncidentStatusColor(value)
	return nil
}

// NewIncidentStatusColorFromValue returns a pointer to a valid IncidentStatusColor
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewIncidentStatusColorFromValue(v string) (*IncidentStatusColor, error) {
	ev := IncidentStatusColor(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for IncidentStatusColor: valid values are %v", v, allowedIncidentStatusColorEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v IncidentStatusColor) IsValid() bool {
	for _, existing := range allowedIncidentStatusColorEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to IncidentStatusColor value.
func (v IncidentStatusColor) Ptr() *IncidentStatusColor {
	return &v
}
