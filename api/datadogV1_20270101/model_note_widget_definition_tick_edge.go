// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// NoteWidgetDefinitionTickEdge Note Widget Definition Tick Edge.
type NoteWidgetDefinitionTickEdge string

// List of NoteWidgetDefinitionTickEdge.
const (
	NOTEWIDGETDEFINITIONTICKEDGE_LEFT   NoteWidgetDefinitionTickEdge = "left"
	NOTEWIDGETDEFINITIONTICKEDGE_RIGHT  NoteWidgetDefinitionTickEdge = "right"
	NOTEWIDGETDEFINITIONTICKEDGE_TOP    NoteWidgetDefinitionTickEdge = "top"
	NOTEWIDGETDEFINITIONTICKEDGE_BOTTOM NoteWidgetDefinitionTickEdge = "bottom"
)

var allowedNoteWidgetDefinitionTickEdgeEnumValues = []NoteWidgetDefinitionTickEdge{
	NOTEWIDGETDEFINITIONTICKEDGE_LEFT,
	NOTEWIDGETDEFINITIONTICKEDGE_RIGHT,
	NOTEWIDGETDEFINITIONTICKEDGE_TOP,
	NOTEWIDGETDEFINITIONTICKEDGE_BOTTOM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *NoteWidgetDefinitionTickEdge) GetAllowedValues() []NoteWidgetDefinitionTickEdge {
	return allowedNoteWidgetDefinitionTickEdgeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *NoteWidgetDefinitionTickEdge) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = NoteWidgetDefinitionTickEdge(value)
	return nil
}

// NewNoteWidgetDefinitionTickEdgeFromValue returns a pointer to a valid NoteWidgetDefinitionTickEdge
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewNoteWidgetDefinitionTickEdgeFromValue(v string) (*NoteWidgetDefinitionTickEdge, error) {
	ev := NoteWidgetDefinitionTickEdge(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for NoteWidgetDefinitionTickEdge: valid values are %v", v, allowedNoteWidgetDefinitionTickEdgeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v NoteWidgetDefinitionTickEdge) IsValid() bool {
	for _, existing := range allowedNoteWidgetDefinitionTickEdgeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to NoteWidgetDefinitionTickEdge value.
func (v NoteWidgetDefinitionTickEdge) Ptr() *NoteWidgetDefinitionTickEdge {
	return &v
}
