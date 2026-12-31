// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HostMapWidgetDefinitionNodeType Deprecated - Only used by the legacy metric-based format. Use `node_type` inside `requests` instead.
type HostMapWidgetDefinitionNodeType string

// List of HostMapWidgetDefinitionNodeType.
const (
	HOSTMAPWIDGETDEFINITIONNODETYPE_CONTAINER HostMapWidgetDefinitionNodeType = "container"
	HOSTMAPWIDGETDEFINITIONNODETYPE_HOST      HostMapWidgetDefinitionNodeType = "host"
)

var allowedHostMapWidgetDefinitionNodeTypeEnumValues = []HostMapWidgetDefinitionNodeType{
	HOSTMAPWIDGETDEFINITIONNODETYPE_CONTAINER,
	HOSTMAPWIDGETDEFINITIONNODETYPE_HOST,
}

// GetAllowedValues reeturns the list of possible values.
func (v *HostMapWidgetDefinitionNodeType) GetAllowedValues() []HostMapWidgetDefinitionNodeType {
	return allowedHostMapWidgetDefinitionNodeTypeEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *HostMapWidgetDefinitionNodeType) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = HostMapWidgetDefinitionNodeType(value)
	return nil
}

// NewHostMapWidgetDefinitionNodeTypeFromValue returns a pointer to a valid HostMapWidgetDefinitionNodeType
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewHostMapWidgetDefinitionNodeTypeFromValue(v string) (*HostMapWidgetDefinitionNodeType, error) {
	ev := HostMapWidgetDefinitionNodeType(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for HostMapWidgetDefinitionNodeType: valid values are %v", v, allowedHostMapWidgetDefinitionNodeTypeEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v HostMapWidgetDefinitionNodeType) IsValid() bool {
	for _, existing := range allowedHostMapWidgetDefinitionNodeTypeEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to HostMapWidgetDefinitionNodeType value.
func (v HostMapWidgetDefinitionNodeType) Ptr() *HostMapWidgetDefinitionNodeType {
	return &v
}
