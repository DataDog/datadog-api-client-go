// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CheckStatusWidgetDefinitionGrouping Check Status Widget Definition Grouping.
type CheckStatusWidgetDefinitionGrouping string

// List of CheckStatusWidgetDefinitionGrouping.
const (
	CHECKSTATUSWIDGETDEFINITIONGROUPING_CHECK   CheckStatusWidgetDefinitionGrouping = "check"
	CHECKSTATUSWIDGETDEFINITIONGROUPING_CLUSTER CheckStatusWidgetDefinitionGrouping = "cluster"
)

var allowedCheckStatusWidgetDefinitionGroupingEnumValues = []CheckStatusWidgetDefinitionGrouping{
	CHECKSTATUSWIDGETDEFINITIONGROUPING_CHECK,
	CHECKSTATUSWIDGETDEFINITIONGROUPING_CLUSTER,
}

// GetAllowedValues reeturns the list of possible values.
func (v *CheckStatusWidgetDefinitionGrouping) GetAllowedValues() []CheckStatusWidgetDefinitionGrouping {
	return allowedCheckStatusWidgetDefinitionGroupingEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *CheckStatusWidgetDefinitionGrouping) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = CheckStatusWidgetDefinitionGrouping(value)
	return nil
}

// NewCheckStatusWidgetDefinitionGroupingFromValue returns a pointer to a valid CheckStatusWidgetDefinitionGrouping
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewCheckStatusWidgetDefinitionGroupingFromValue(v string) (*CheckStatusWidgetDefinitionGrouping, error) {
	ev := CheckStatusWidgetDefinitionGrouping(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for CheckStatusWidgetDefinitionGrouping: valid values are %v", v, allowedCheckStatusWidgetDefinitionGroupingEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v CheckStatusWidgetDefinitionGrouping) IsValid() bool {
	for _, existing := range allowedCheckStatusWidgetDefinitionGroupingEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to CheckStatusWidgetDefinitionGrouping value.
func (v CheckStatusWidgetDefinitionGrouping) Ptr() *CheckStatusWidgetDefinitionGrouping {
	return &v
}
