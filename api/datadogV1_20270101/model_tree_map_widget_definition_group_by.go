// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TreeMapWidgetDefinitionGroupBy Grouping for process-memory treemaps: `process`, `user`, or `family`.
type TreeMapWidgetDefinitionGroupBy string

// List of TreeMapWidgetDefinitionGroupBy.
const (
	TREEMAPWIDGETDEFINITIONGROUPBY_PROCESS TreeMapWidgetDefinitionGroupBy = "process"
	TREEMAPWIDGETDEFINITIONGROUPBY_USER    TreeMapWidgetDefinitionGroupBy = "user"
	TREEMAPWIDGETDEFINITIONGROUPBY_FAMILY  TreeMapWidgetDefinitionGroupBy = "family"
)

var allowedTreeMapWidgetDefinitionGroupByEnumValues = []TreeMapWidgetDefinitionGroupBy{
	TREEMAPWIDGETDEFINITIONGROUPBY_PROCESS,
	TREEMAPWIDGETDEFINITIONGROUPBY_USER,
	TREEMAPWIDGETDEFINITIONGROUPBY_FAMILY,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TreeMapWidgetDefinitionGroupBy) GetAllowedValues() []TreeMapWidgetDefinitionGroupBy {
	return allowedTreeMapWidgetDefinitionGroupByEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TreeMapWidgetDefinitionGroupBy) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TreeMapWidgetDefinitionGroupBy(value)
	return nil
}

// NewTreeMapWidgetDefinitionGroupByFromValue returns a pointer to a valid TreeMapWidgetDefinitionGroupBy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTreeMapWidgetDefinitionGroupByFromValue(v string) (*TreeMapWidgetDefinitionGroupBy, error) {
	ev := TreeMapWidgetDefinitionGroupBy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TreeMapWidgetDefinitionGroupBy: valid values are %v", v, allowedTreeMapWidgetDefinitionGroupByEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TreeMapWidgetDefinitionGroupBy) IsValid() bool {
	for _, existing := range allowedTreeMapWidgetDefinitionGroupByEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TreeMapWidgetDefinitionGroupBy value.
func (v TreeMapWidgetDefinitionGroupBy) Ptr() *TreeMapWidgetDefinitionGroupBy {
	return &v
}
