// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TreeMapWidgetDefinitionSizeBy Tree Map Widget Definition Size By.
type TreeMapWidgetDefinitionSizeBy string

// List of TreeMapWidgetDefinitionSizeBy.
const (
	TREEMAPWIDGETDEFINITIONSIZEBY_PCT_CPU TreeMapWidgetDefinitionSizeBy = "pct_cpu"
	TREEMAPWIDGETDEFINITIONSIZEBY_PCT_MEM TreeMapWidgetDefinitionSizeBy = "pct_mem"
)

var allowedTreeMapWidgetDefinitionSizeByEnumValues = []TreeMapWidgetDefinitionSizeBy{
	TREEMAPWIDGETDEFINITIONSIZEBY_PCT_CPU,
	TREEMAPWIDGETDEFINITIONSIZEBY_PCT_MEM,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TreeMapWidgetDefinitionSizeBy) GetAllowedValues() []TreeMapWidgetDefinitionSizeBy {
	return allowedTreeMapWidgetDefinitionSizeByEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TreeMapWidgetDefinitionSizeBy) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TreeMapWidgetDefinitionSizeBy(value)
	return nil
}

// NewTreeMapWidgetDefinitionSizeByFromValue returns a pointer to a valid TreeMapWidgetDefinitionSizeBy
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTreeMapWidgetDefinitionSizeByFromValue(v string) (*TreeMapWidgetDefinitionSizeBy, error) {
	ev := TreeMapWidgetDefinitionSizeBy(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TreeMapWidgetDefinitionSizeBy: valid values are %v", v, allowedTreeMapWidgetDefinitionSizeByEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TreeMapWidgetDefinitionSizeBy) IsValid() bool {
	for _, existing := range allowedTreeMapWidgetDefinitionSizeByEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TreeMapWidgetDefinitionSizeBy value.
func (v TreeMapWidgetDefinitionSizeBy) Ptr() *TreeMapWidgetDefinitionSizeBy {
	return &v
}
