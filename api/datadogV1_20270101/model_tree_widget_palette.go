// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TreeWidgetPalette Color palette for treemap and sunburst widgets.
type TreeWidgetPalette string

// List of TreeWidgetPalette.
const (
	TREEWIDGETPALETTE_SUCCESS                  TreeWidgetPalette = "success"
	TREEWIDGETPALETTE_RED                      TreeWidgetPalette = "red"
	TREEWIDGETPALETTE_GREEN                    TreeWidgetPalette = "green"
	TREEWIDGETPALETTE_ORANGE                   TreeWidgetPalette = "orange"
	TREEWIDGETPALETTE_GRAY                     TreeWidgetPalette = "gray"
	TREEWIDGETPALETTE_DOG_CLASSIC              TreeWidgetPalette = "dog_classic"
	TREEWIDGETPALETTE_DOG_CLASSIC_AREA         TreeWidgetPalette = "dog_classic_area"
	TREEWIDGETPALETTE_DOG_CLASSIC_LINE         TreeWidgetPalette = "dog_classic_line"
	TREEWIDGETPALETTE_DOG_CLASSIC_BARS         TreeWidgetPalette = "dog_classic_bars"
	TREEWIDGETPALETTE_DOG_HIGHLIGHT            TreeWidgetPalette = "dog_highlight"
	TREEWIDGETPALETTE_MONITOR_STATE            TreeWidgetPalette = "monitor_state"
	TREEWIDGETPALETTE_YELLOW_TO_GREEN          TreeWidgetPalette = "yellow_to_green"
	TREEWIDGETPALETTE_GREEN_TO_ORANGE          TreeWidgetPalette = "green_to_orange"
	TREEWIDGETPALETTE_HOSTMAP_BLUES            TreeWidgetPalette = "hostmap_blues"
	TREEWIDGETPALETTE_HOSTMAP_GREEN_RED        TreeWidgetPalette = "hostmap_green_red"
	TREEWIDGETPALETTE_HOSTMAP_GREEN_ORANGE_RED TreeWidgetPalette = "hostmap_green_orange_red"
	TREEWIDGETPALETTE_HOSTMAP_BLUE_RED         TreeWidgetPalette = "hostmap_blue_red"
	TREEWIDGETPALETTE_DARK_GREY                TreeWidgetPalette = "dark_grey"
	TREEWIDGETPALETTE_PRIDE                    TreeWidgetPalette = "pride"
	TREEWIDGETPALETTE_GNBU                     TreeWidgetPalette = "GnBu"
	TREEWIDGETPALETTE_YLORRD                   TreeWidgetPalette = "YlOrRd"
	TREEWIDGETPALETTE_PURPLES                  TreeWidgetPalette = "Purples"
	TREEWIDGETPALETTE_BLUES                    TreeWidgetPalette = "Blues"
	TREEWIDGETPALETTE_ORANGES                  TreeWidgetPalette = "Oranges"
	TREEWIDGETPALETTE_REDS                     TreeWidgetPalette = "Reds"
	TREEWIDGETPALETTE_GREENS                   TreeWidgetPalette = "Greens"
	TREEWIDGETPALETTE_GREYS                    TreeWidgetPalette = "Greys"
	TREEWIDGETPALETTE_STATUS_ERRORS            TreeWidgetPalette = "status_errors"
	TREEWIDGETPALETTE_STATUS_WARNINGS          TreeWidgetPalette = "status_warnings"
	TREEWIDGETPALETTE_STATUS_SUCCESSES         TreeWidgetPalette = "status_successes"
	TREEWIDGETPALETTE_PLASMA                   TreeWidgetPalette = "Plasma"
	TREEWIDGETPALETTE_VIRIDIS                  TreeWidgetPalette = "Viridis"
	TREEWIDGETPALETTE_DOGCAT                   TreeWidgetPalette = "dogcat"
	TREEWIDGETPALETTE_DATADOG16                TreeWidgetPalette = "datadog16"
	TREEWIDGETPALETTE_PA_CLASSIC_LINE          TreeWidgetPalette = "pa_classic_line"
	TREEWIDGETPALETTE_PA_CLASSIC_AREA          TreeWidgetPalette = "pa_classic_area"
	TREEWIDGETPALETTE_PA_CLASSIC_BARS          TreeWidgetPalette = "pa_classic_bars"
	TREEWIDGETPALETTE_PA_DATADOG16             TreeWidgetPalette = "pa_datadog16"
	TREEWIDGETPALETTE_CLASSIC                  TreeWidgetPalette = "classic"
	TREEWIDGETPALETTE_COOL_HM                  TreeWidgetPalette = "Cool_hm"
	TREEWIDGETPALETTE_WARM_HM                  TreeWidgetPalette = "Warm_hm"
	TREEWIDGETPALETTE_YELLOW___GREEN           TreeWidgetPalette = "Yellow / Green"
	TREEWIDGETPALETTE_GREEN___ORANGE           TreeWidgetPalette = "Green / Orange"
	TREEWIDGETPALETTE_GREEN___RED              TreeWidgetPalette = "Green / Red"
	TREEWIDGETPALETTE_GREEN___ORANGE___RED     TreeWidgetPalette = "Green / Orange / Red"
	TREEWIDGETPALETTE_BLUE___RED               TreeWidgetPalette = "Blue / Red"
	TREEWIDGETPALETTE_GOOD___BAD               TreeWidgetPalette = "Good - bad"
	TREEWIDGETPALETTE_COOL                     TreeWidgetPalette = "cool"
	TREEWIDGETPALETTE_OCEAN                    TreeWidgetPalette = "ocean"
	TREEWIDGETPALETTE_WARM                     TreeWidgetPalette = "warm"
	TREEWIDGETPALETTE_FIRE                     TreeWidgetPalette = "fire"
	TREEWIDGETPALETTE_WARN                     TreeWidgetPalette = "warn"
	TREEWIDGETPALETTE_PURPLE                   TreeWidgetPalette = "purple"
	TREEWIDGETPALETTE_GREY                     TreeWidgetPalette = "grey"
	TREEWIDGETPALETTE_BLUE                     TreeWidgetPalette = "blue"
	TREEWIDGETPALETTE_DD20                     TreeWidgetPalette = "dd20"
	TREEWIDGETPALETTE_SEMANTIC                 TreeWidgetPalette = "semantic"
)

var allowedTreeWidgetPaletteEnumValues = []TreeWidgetPalette{
	TREEWIDGETPALETTE_SUCCESS,
	TREEWIDGETPALETTE_RED,
	TREEWIDGETPALETTE_GREEN,
	TREEWIDGETPALETTE_ORANGE,
	TREEWIDGETPALETTE_GRAY,
	TREEWIDGETPALETTE_DOG_CLASSIC,
	TREEWIDGETPALETTE_DOG_CLASSIC_AREA,
	TREEWIDGETPALETTE_DOG_CLASSIC_LINE,
	TREEWIDGETPALETTE_DOG_CLASSIC_BARS,
	TREEWIDGETPALETTE_DOG_HIGHLIGHT,
	TREEWIDGETPALETTE_MONITOR_STATE,
	TREEWIDGETPALETTE_YELLOW_TO_GREEN,
	TREEWIDGETPALETTE_GREEN_TO_ORANGE,
	TREEWIDGETPALETTE_HOSTMAP_BLUES,
	TREEWIDGETPALETTE_HOSTMAP_GREEN_RED,
	TREEWIDGETPALETTE_HOSTMAP_GREEN_ORANGE_RED,
	TREEWIDGETPALETTE_HOSTMAP_BLUE_RED,
	TREEWIDGETPALETTE_DARK_GREY,
	TREEWIDGETPALETTE_PRIDE,
	TREEWIDGETPALETTE_GNBU,
	TREEWIDGETPALETTE_YLORRD,
	TREEWIDGETPALETTE_PURPLES,
	TREEWIDGETPALETTE_BLUES,
	TREEWIDGETPALETTE_ORANGES,
	TREEWIDGETPALETTE_REDS,
	TREEWIDGETPALETTE_GREENS,
	TREEWIDGETPALETTE_GREYS,
	TREEWIDGETPALETTE_STATUS_ERRORS,
	TREEWIDGETPALETTE_STATUS_WARNINGS,
	TREEWIDGETPALETTE_STATUS_SUCCESSES,
	TREEWIDGETPALETTE_PLASMA,
	TREEWIDGETPALETTE_VIRIDIS,
	TREEWIDGETPALETTE_DOGCAT,
	TREEWIDGETPALETTE_DATADOG16,
	TREEWIDGETPALETTE_PA_CLASSIC_LINE,
	TREEWIDGETPALETTE_PA_CLASSIC_AREA,
	TREEWIDGETPALETTE_PA_CLASSIC_BARS,
	TREEWIDGETPALETTE_PA_DATADOG16,
	TREEWIDGETPALETTE_CLASSIC,
	TREEWIDGETPALETTE_COOL_HM,
	TREEWIDGETPALETTE_WARM_HM,
	TREEWIDGETPALETTE_YELLOW___GREEN,
	TREEWIDGETPALETTE_GREEN___ORANGE,
	TREEWIDGETPALETTE_GREEN___RED,
	TREEWIDGETPALETTE_GREEN___ORANGE___RED,
	TREEWIDGETPALETTE_BLUE___RED,
	TREEWIDGETPALETTE_GOOD___BAD,
	TREEWIDGETPALETTE_COOL,
	TREEWIDGETPALETTE_OCEAN,
	TREEWIDGETPALETTE_WARM,
	TREEWIDGETPALETTE_FIRE,
	TREEWIDGETPALETTE_WARN,
	TREEWIDGETPALETTE_PURPLE,
	TREEWIDGETPALETTE_GREY,
	TREEWIDGETPALETTE_BLUE,
	TREEWIDGETPALETTE_DD20,
	TREEWIDGETPALETTE_SEMANTIC,
}

// GetAllowedValues reeturns the list of possible values.
func (v *TreeWidgetPalette) GetAllowedValues() []TreeWidgetPalette {
	return allowedTreeWidgetPaletteEnumValues
}

// UnmarshalJSON deserializes the given payload.
func (v *TreeWidgetPalette) UnmarshalJSON(src []byte) error {
	var value string
	err := datadog.Unmarshal(src, &value)
	if err != nil {
		return err
	}
	*v = TreeWidgetPalette(value)
	return nil
}

// NewTreeWidgetPaletteFromValue returns a pointer to a valid TreeWidgetPalette
// for the value passed as argument, or an error if the value passed is not allowed by the enum.
func NewTreeWidgetPaletteFromValue(v string) (*TreeWidgetPalette, error) {
	ev := TreeWidgetPalette(v)
	if ev.IsValid() {
		return &ev, nil
	}
	return nil, fmt.Errorf("invalid value '%v' for TreeWidgetPalette: valid values are %v", v, allowedTreeWidgetPaletteEnumValues)
}

// IsValid return true if the value is valid for the enum, false otherwise.
func (v TreeWidgetPalette) IsValid() bool {
	for _, existing := range allowedTreeWidgetPaletteEnumValues {
		if existing == v {
			return true
		}
	}
	return false
}

// Ptr returns reference to TreeWidgetPalette value.
func (v TreeWidgetPalette) Ptr() *TreeWidgetPalette {
	return &v
}
