// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DashboardBackendWidgetDefinition - Definition of a dashboard widget.
type DashboardBackendWidgetDefinition struct {
	AlertGraphWidgetDefinition_20270101     *AlertGraphWidgetDefinition
	AlertValueWidgetDefinition_20270101     *AlertValueWidgetDefinition
	BarChartWidgetDefinition_20270101       *BarChartWidgetDefinition
	ChangeWidgetDefinition_20270101         *ChangeWidgetDefinition
	CheckStatusWidgetDefinition_20270101    *CheckStatusWidgetDefinition
	CohortWidgetDefinition_20270101         *CohortWidgetDefinition
	DistributionWidgetDefinition_20270101   *DistributionWidgetDefinition
	EmbeddedAppWidgetDefinition_20270101    *EmbeddedAppWidgetDefinition
	EventStreamWidgetDefinition_20270101    *EventStreamWidgetDefinition
	EventTimelineWidgetDefinition_20270101  *EventTimelineWidgetDefinition
	FreeTextWidgetDefinition_20270101       *FreeTextWidgetDefinition
	FunnelWidgetDefinition_20270101         *FunnelWidgetDefinition
	GeomapWidgetDefinition_20270101         *GeomapWidgetDefinition
	GroupWidgetDefinition_20270101          *GroupWidgetDefinition
	HeatgridWidgetDefinition_20270101       *HeatgridWidgetDefinition
	HeatMapWidgetDefinition_20270101        *HeatMapWidgetDefinition
	HostMapWidgetDefinition_20270101        *HostMapWidgetDefinition
	IFrameWidgetDefinition_20270101         *IFrameWidgetDefinition
	ImageWidgetDefinition_20270101          *ImageWidgetDefinition
	JourneyMapWidgetDefinition_20270101     *JourneyMapWidgetDefinition
	ListStreamWidgetDefinition_20270101     *ListStreamWidgetDefinition
	LogStreamWidgetDefinition_20270101      *LogStreamWidgetDefinition
	MonitorSummaryWidgetDefinition_20270101 *MonitorSummaryWidgetDefinition
	NoteWidgetDefinition_20270101           *NoteWidgetDefinition
	PointPlotWidgetDefinition_20270101      *PointPlotWidgetDefinition
	PowerpackWidgetDefinition_20270101      *PowerpackWidgetDefinition
	TableWidgetDefinition_20270101          *TableWidgetDefinition
	QueryValueWidgetDefinition_20270101     *QueryValueWidgetDefinition
	RetentionCurveWidgetDefinition_20270101 *RetentionCurveWidgetDefinition
	RunWorkflowWidgetDefinition_20270101    *RunWorkflowWidgetDefinition
	SankeyWidgetDefinition_20270101         *SankeyWidgetDefinition
	ScatterPlotWidgetDefinition_20270101    *ScatterPlotWidgetDefinition
	ServiceMapWidgetDefinition_20270101     *ServiceMapWidgetDefinition
	SLOWidgetDefinition_20270101            *SLOWidgetDefinition
	SLOListWidgetDefinition_20270101        *SLOListWidgetDefinition
	SplitGraphWidgetDefinition_20270101     *SplitGraphWidgetDefinition
	SunburstWidgetDefinition_20270101       *SunburstWidgetDefinition
	TimeseriesWidgetDefinition_20270101     *TimeseriesWidgetDefinition
	ToplistWidgetDefinition_20270101        *ToplistWidgetDefinition
	TopologyMapWidgetDefinition_20270101    *TopologyMapWidgetDefinition
	ServiceSummaryWidgetDefinition_20270101 *ServiceSummaryWidgetDefinition
	TreeMapWidgetDefinition_20270101        *TreeMapWidgetDefinition

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// AlertGraphWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns AlertGraphWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func AlertGraphWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *AlertGraphWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{AlertGraphWidgetDefinition_20270101: v}
}

// AlertValueWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns AlertValueWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func AlertValueWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *AlertValueWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{AlertValueWidgetDefinition_20270101: v}
}

// BarChartWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns BarChartWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func BarChartWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *BarChartWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{BarChartWidgetDefinition_20270101: v}
}

// ChangeWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ChangeWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ChangeWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ChangeWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ChangeWidgetDefinition_20270101: v}
}

// CheckStatusWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns CheckStatusWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func CheckStatusWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *CheckStatusWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{CheckStatusWidgetDefinition_20270101: v}
}

// CohortWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns CohortWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func CohortWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *CohortWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{CohortWidgetDefinition_20270101: v}
}

// DistributionWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns DistributionWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func DistributionWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *DistributionWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{DistributionWidgetDefinition_20270101: v}
}

// EmbeddedAppWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns EmbeddedAppWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func EmbeddedAppWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *EmbeddedAppWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{EmbeddedAppWidgetDefinition_20270101: v}
}

// EventStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns EventStreamWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func EventStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *EventStreamWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{EventStreamWidgetDefinition_20270101: v}
}

// EventTimelineWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns EventTimelineWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func EventTimelineWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *EventTimelineWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{EventTimelineWidgetDefinition_20270101: v}
}

// FreeTextWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns FreeTextWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func FreeTextWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *FreeTextWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{FreeTextWidgetDefinition_20270101: v}
}

// FunnelWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns FunnelWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func FunnelWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *FunnelWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{FunnelWidgetDefinition_20270101: v}
}

// GeomapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns GeomapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func GeomapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *GeomapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{GeomapWidgetDefinition_20270101: v}
}

// GroupWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns GroupWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func GroupWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *GroupWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{GroupWidgetDefinition_20270101: v}
}

// HeatgridWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns HeatgridWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func HeatgridWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *HeatgridWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{HeatgridWidgetDefinition_20270101: v}
}

// HeatMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns HeatMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func HeatMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *HeatMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{HeatMapWidgetDefinition_20270101: v}
}

// HostMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns HostMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func HostMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *HostMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{HostMapWidgetDefinition_20270101: v}
}

// IFrameWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns IFrameWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func IFrameWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *IFrameWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{IFrameWidgetDefinition_20270101: v}
}

// ImageWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ImageWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ImageWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ImageWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ImageWidgetDefinition_20270101: v}
}

// JourneyMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns JourneyMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func JourneyMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *JourneyMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{JourneyMapWidgetDefinition_20270101: v}
}

// ListStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ListStreamWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ListStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ListStreamWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ListStreamWidgetDefinition_20270101: v}
}

// LogStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns LogStreamWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func LogStreamWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *LogStreamWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{LogStreamWidgetDefinition_20270101: v}
}

// MonitorSummaryWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns MonitorSummaryWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func MonitorSummaryWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *MonitorSummaryWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{MonitorSummaryWidgetDefinition_20270101: v}
}

// NoteWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns NoteWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func NoteWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *NoteWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{NoteWidgetDefinition_20270101: v}
}

// PointPlotWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns PointPlotWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func PointPlotWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *PointPlotWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{PointPlotWidgetDefinition_20270101: v}
}

// PowerpackWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns PowerpackWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func PowerpackWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *PowerpackWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{PowerpackWidgetDefinition_20270101: v}
}

// TableWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns TableWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func TableWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *TableWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{TableWidgetDefinition_20270101: v}
}

// QueryValueWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns QueryValueWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func QueryValueWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *QueryValueWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{QueryValueWidgetDefinition_20270101: v}
}

// RetentionCurveWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns RetentionCurveWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func RetentionCurveWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *RetentionCurveWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{RetentionCurveWidgetDefinition_20270101: v}
}

// RunWorkflowWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns RunWorkflowWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func RunWorkflowWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *RunWorkflowWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{RunWorkflowWidgetDefinition_20270101: v}
}

// SankeyWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns SankeyWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func SankeyWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *SankeyWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{SankeyWidgetDefinition_20270101: v}
}

// ScatterPlotWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ScatterPlotWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ScatterPlotWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ScatterPlotWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ScatterPlotWidgetDefinition_20270101: v}
}

// ServiceMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ServiceMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ServiceMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ServiceMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ServiceMapWidgetDefinition_20270101: v}
}

// SLOWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns SLOWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func SLOWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *SLOWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{SLOWidgetDefinition_20270101: v}
}

// SLOListWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns SLOListWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func SLOListWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *SLOListWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{SLOListWidgetDefinition_20270101: v}
}

// SplitGraphWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns SplitGraphWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func SplitGraphWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *SplitGraphWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{SplitGraphWidgetDefinition_20270101: v}
}

// SunburstWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns SunburstWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func SunburstWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *SunburstWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{SunburstWidgetDefinition_20270101: v}
}

// TimeseriesWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns TimeseriesWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func TimeseriesWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *TimeseriesWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{TimeseriesWidgetDefinition_20270101: v}
}

// ToplistWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ToplistWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ToplistWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ToplistWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ToplistWidgetDefinition_20270101: v}
}

// TopologyMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns TopologyMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func TopologyMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *TopologyMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{TopologyMapWidgetDefinition_20270101: v}
}

// ServiceSummaryWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns ServiceSummaryWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func ServiceSummaryWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *ServiceSummaryWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{ServiceSummaryWidgetDefinition_20270101: v}
}

// TreeMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition is a convenience function that returns TreeMapWidgetDefinition wrapped in DashboardBackendWidgetDefinition.
func TreeMapWidgetDefinition_20270101AsDashboardBackendWidgetDefinition(v *TreeMapWidgetDefinition) DashboardBackendWidgetDefinition {
	return DashboardBackendWidgetDefinition{TreeMapWidgetDefinition_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *DashboardBackendWidgetDefinition) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into AlertGraphWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.AlertGraphWidgetDefinition_20270101)
	if err == nil {
		if obj.AlertGraphWidgetDefinition_20270101 != nil && obj.AlertGraphWidgetDefinition_20270101.UnparsedObject == nil {
			jsonAlertGraphWidgetDefinition_20270101, _ := datadog.Marshal(obj.AlertGraphWidgetDefinition_20270101)
			if string(jsonAlertGraphWidgetDefinition_20270101) == "{}" { // empty struct
				obj.AlertGraphWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.AlertGraphWidgetDefinition_20270101 = nil
		}
	} else {
		obj.AlertGraphWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into AlertValueWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.AlertValueWidgetDefinition_20270101)
	if err == nil {
		if obj.AlertValueWidgetDefinition_20270101 != nil && obj.AlertValueWidgetDefinition_20270101.UnparsedObject == nil {
			jsonAlertValueWidgetDefinition_20270101, _ := datadog.Marshal(obj.AlertValueWidgetDefinition_20270101)
			if string(jsonAlertValueWidgetDefinition_20270101) == "{}" { // empty struct
				obj.AlertValueWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.AlertValueWidgetDefinition_20270101 = nil
		}
	} else {
		obj.AlertValueWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into BarChartWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.BarChartWidgetDefinition_20270101)
	if err == nil {
		if obj.BarChartWidgetDefinition_20270101 != nil && obj.BarChartWidgetDefinition_20270101.UnparsedObject == nil {
			jsonBarChartWidgetDefinition_20270101, _ := datadog.Marshal(obj.BarChartWidgetDefinition_20270101)
			if string(jsonBarChartWidgetDefinition_20270101) == "{}" { // empty struct
				obj.BarChartWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.BarChartWidgetDefinition_20270101 = nil
		}
	} else {
		obj.BarChartWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ChangeWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ChangeWidgetDefinition_20270101)
	if err == nil {
		if obj.ChangeWidgetDefinition_20270101 != nil && obj.ChangeWidgetDefinition_20270101.UnparsedObject == nil {
			jsonChangeWidgetDefinition_20270101, _ := datadog.Marshal(obj.ChangeWidgetDefinition_20270101)
			if string(jsonChangeWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ChangeWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ChangeWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ChangeWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into CheckStatusWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.CheckStatusWidgetDefinition_20270101)
	if err == nil {
		if obj.CheckStatusWidgetDefinition_20270101 != nil && obj.CheckStatusWidgetDefinition_20270101.UnparsedObject == nil {
			jsonCheckStatusWidgetDefinition_20270101, _ := datadog.Marshal(obj.CheckStatusWidgetDefinition_20270101)
			if string(jsonCheckStatusWidgetDefinition_20270101) == "{}" { // empty struct
				obj.CheckStatusWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CheckStatusWidgetDefinition_20270101 = nil
		}
	} else {
		obj.CheckStatusWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into CohortWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.CohortWidgetDefinition_20270101)
	if err == nil {
		if obj.CohortWidgetDefinition_20270101 != nil && obj.CohortWidgetDefinition_20270101.UnparsedObject == nil {
			jsonCohortWidgetDefinition_20270101, _ := datadog.Marshal(obj.CohortWidgetDefinition_20270101)
			if string(jsonCohortWidgetDefinition_20270101) == "{}" { // empty struct
				obj.CohortWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.CohortWidgetDefinition_20270101 = nil
		}
	} else {
		obj.CohortWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into DistributionWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.DistributionWidgetDefinition_20270101)
	if err == nil {
		if obj.DistributionWidgetDefinition_20270101 != nil && obj.DistributionWidgetDefinition_20270101.UnparsedObject == nil {
			jsonDistributionWidgetDefinition_20270101, _ := datadog.Marshal(obj.DistributionWidgetDefinition_20270101)
			if string(jsonDistributionWidgetDefinition_20270101) == "{}" { // empty struct
				obj.DistributionWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionWidgetDefinition_20270101 = nil
		}
	} else {
		obj.DistributionWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into EmbeddedAppWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.EmbeddedAppWidgetDefinition_20270101)
	if err == nil {
		if obj.EmbeddedAppWidgetDefinition_20270101 != nil && obj.EmbeddedAppWidgetDefinition_20270101.UnparsedObject == nil {
			jsonEmbeddedAppWidgetDefinition_20270101, _ := datadog.Marshal(obj.EmbeddedAppWidgetDefinition_20270101)
			if string(jsonEmbeddedAppWidgetDefinition_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.EmbeddedAppWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EmbeddedAppWidgetDefinition_20270101 = nil
		}
	} else {
		obj.EmbeddedAppWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into EventStreamWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.EventStreamWidgetDefinition_20270101)
	if err == nil {
		if obj.EventStreamWidgetDefinition_20270101 != nil && obj.EventStreamWidgetDefinition_20270101.UnparsedObject == nil {
			jsonEventStreamWidgetDefinition_20270101, _ := datadog.Marshal(obj.EventStreamWidgetDefinition_20270101)
			if string(jsonEventStreamWidgetDefinition_20270101) == "{}" { // empty struct
				obj.EventStreamWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EventStreamWidgetDefinition_20270101 = nil
		}
	} else {
		obj.EventStreamWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into EventTimelineWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.EventTimelineWidgetDefinition_20270101)
	if err == nil {
		if obj.EventTimelineWidgetDefinition_20270101 != nil && obj.EventTimelineWidgetDefinition_20270101.UnparsedObject == nil {
			jsonEventTimelineWidgetDefinition_20270101, _ := datadog.Marshal(obj.EventTimelineWidgetDefinition_20270101)
			if string(jsonEventTimelineWidgetDefinition_20270101) == "{}" { // empty struct
				obj.EventTimelineWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.EventTimelineWidgetDefinition_20270101 = nil
		}
	} else {
		obj.EventTimelineWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into FreeTextWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.FreeTextWidgetDefinition_20270101)
	if err == nil {
		if obj.FreeTextWidgetDefinition_20270101 != nil && obj.FreeTextWidgetDefinition_20270101.UnparsedObject == nil {
			jsonFreeTextWidgetDefinition_20270101, _ := datadog.Marshal(obj.FreeTextWidgetDefinition_20270101)
			if string(jsonFreeTextWidgetDefinition_20270101) == "{}" { // empty struct
				obj.FreeTextWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FreeTextWidgetDefinition_20270101 = nil
		}
	} else {
		obj.FreeTextWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into FunnelWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.FunnelWidgetDefinition_20270101)
	if err == nil {
		if obj.FunnelWidgetDefinition_20270101 != nil && obj.FunnelWidgetDefinition_20270101.UnparsedObject == nil {
			jsonFunnelWidgetDefinition_20270101, _ := datadog.Marshal(obj.FunnelWidgetDefinition_20270101)
			if string(jsonFunnelWidgetDefinition_20270101) == "{}" { // empty struct
				obj.FunnelWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FunnelWidgetDefinition_20270101 = nil
		}
	} else {
		obj.FunnelWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into GeomapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.GeomapWidgetDefinition_20270101)
	if err == nil {
		if obj.GeomapWidgetDefinition_20270101 != nil && obj.GeomapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonGeomapWidgetDefinition_20270101, _ := datadog.Marshal(obj.GeomapWidgetDefinition_20270101)
			if string(jsonGeomapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.GeomapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.GeomapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into GroupWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.GroupWidgetDefinition_20270101)
	if err == nil {
		if obj.GroupWidgetDefinition_20270101 != nil && obj.GroupWidgetDefinition_20270101.UnparsedObject == nil {
			jsonGroupWidgetDefinition_20270101, _ := datadog.Marshal(obj.GroupWidgetDefinition_20270101)
			if string(jsonGroupWidgetDefinition_20270101) == "{}" { // empty struct
				obj.GroupWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GroupWidgetDefinition_20270101 = nil
		}
	} else {
		obj.GroupWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into HeatgridWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.HeatgridWidgetDefinition_20270101)
	if err == nil {
		if obj.HeatgridWidgetDefinition_20270101 != nil && obj.HeatgridWidgetDefinition_20270101.UnparsedObject == nil {
			jsonHeatgridWidgetDefinition_20270101, _ := datadog.Marshal(obj.HeatgridWidgetDefinition_20270101)
			if string(jsonHeatgridWidgetDefinition_20270101) == "{}" { // empty struct
				obj.HeatgridWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatgridWidgetDefinition_20270101 = nil
		}
	} else {
		obj.HeatgridWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into HeatMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.HeatMapWidgetDefinition_20270101)
	if err == nil {
		if obj.HeatMapWidgetDefinition_20270101 != nil && obj.HeatMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonHeatMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.HeatMapWidgetDefinition_20270101)
			if string(jsonHeatMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.HeatMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.HeatMapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into HostMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.HostMapWidgetDefinition_20270101)
	if err == nil {
		if obj.HostMapWidgetDefinition_20270101 != nil && obj.HostMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonHostMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.HostMapWidgetDefinition_20270101)
			if string(jsonHostMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.HostMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HostMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.HostMapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into IFrameWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.IFrameWidgetDefinition_20270101)
	if err == nil {
		if obj.IFrameWidgetDefinition_20270101 != nil && obj.IFrameWidgetDefinition_20270101.UnparsedObject == nil {
			jsonIFrameWidgetDefinition_20270101, _ := datadog.Marshal(obj.IFrameWidgetDefinition_20270101)
			if string(jsonIFrameWidgetDefinition_20270101) == "{}" { // empty struct
				obj.IFrameWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.IFrameWidgetDefinition_20270101 = nil
		}
	} else {
		obj.IFrameWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ImageWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ImageWidgetDefinition_20270101)
	if err == nil {
		if obj.ImageWidgetDefinition_20270101 != nil && obj.ImageWidgetDefinition_20270101.UnparsedObject == nil {
			jsonImageWidgetDefinition_20270101, _ := datadog.Marshal(obj.ImageWidgetDefinition_20270101)
			if string(jsonImageWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ImageWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ImageWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ImageWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into JourneyMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.JourneyMapWidgetDefinition_20270101)
	if err == nil {
		if obj.JourneyMapWidgetDefinition_20270101 != nil && obj.JourneyMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonJourneyMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.JourneyMapWidgetDefinition_20270101)
			if string(jsonJourneyMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.JourneyMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.JourneyMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.JourneyMapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ListStreamWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ListStreamWidgetDefinition_20270101)
	if err == nil {
		if obj.ListStreamWidgetDefinition_20270101 != nil && obj.ListStreamWidgetDefinition_20270101.UnparsedObject == nil {
			jsonListStreamWidgetDefinition_20270101, _ := datadog.Marshal(obj.ListStreamWidgetDefinition_20270101)
			if string(jsonListStreamWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ListStreamWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ListStreamWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ListStreamWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into LogStreamWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.LogStreamWidgetDefinition_20270101)
	if err == nil {
		if obj.LogStreamWidgetDefinition_20270101 != nil && obj.LogStreamWidgetDefinition_20270101.UnparsedObject == nil {
			jsonLogStreamWidgetDefinition_20270101, _ := datadog.Marshal(obj.LogStreamWidgetDefinition_20270101)
			if string(jsonLogStreamWidgetDefinition_20270101) == "{}" { // empty struct
				obj.LogStreamWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.LogStreamWidgetDefinition_20270101 = nil
		}
	} else {
		obj.LogStreamWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into MonitorSummaryWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.MonitorSummaryWidgetDefinition_20270101)
	if err == nil {
		if obj.MonitorSummaryWidgetDefinition_20270101 != nil && obj.MonitorSummaryWidgetDefinition_20270101.UnparsedObject == nil {
			jsonMonitorSummaryWidgetDefinition_20270101, _ := datadog.Marshal(obj.MonitorSummaryWidgetDefinition_20270101)
			if string(jsonMonitorSummaryWidgetDefinition_20270101) == "{}" { // empty struct
				obj.MonitorSummaryWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.MonitorSummaryWidgetDefinition_20270101 = nil
		}
	} else {
		obj.MonitorSummaryWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into NoteWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.NoteWidgetDefinition_20270101)
	if err == nil {
		if obj.NoteWidgetDefinition_20270101 != nil && obj.NoteWidgetDefinition_20270101.UnparsedObject == nil {
			jsonNoteWidgetDefinition_20270101, _ := datadog.Marshal(obj.NoteWidgetDefinition_20270101)
			if string(jsonNoteWidgetDefinition_20270101) == "{}" { // empty struct
				obj.NoteWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.NoteWidgetDefinition_20270101 = nil
		}
	} else {
		obj.NoteWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into PointPlotWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.PointPlotWidgetDefinition_20270101)
	if err == nil {
		if obj.PointPlotWidgetDefinition_20270101 != nil && obj.PointPlotWidgetDefinition_20270101.UnparsedObject == nil {
			jsonPointPlotWidgetDefinition_20270101, _ := datadog.Marshal(obj.PointPlotWidgetDefinition_20270101)
			if string(jsonPointPlotWidgetDefinition_20270101) == "{}" { // empty struct
				obj.PointPlotWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.PointPlotWidgetDefinition_20270101 = nil
		}
	} else {
		obj.PointPlotWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into PowerpackWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.PowerpackWidgetDefinition_20270101)
	if err == nil {
		if obj.PowerpackWidgetDefinition_20270101 != nil && obj.PowerpackWidgetDefinition_20270101.UnparsedObject == nil {
			jsonPowerpackWidgetDefinition_20270101, _ := datadog.Marshal(obj.PowerpackWidgetDefinition_20270101)
			if string(jsonPowerpackWidgetDefinition_20270101) == "{}" { // empty struct
				obj.PowerpackWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.PowerpackWidgetDefinition_20270101 = nil
		}
	} else {
		obj.PowerpackWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into TableWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.TableWidgetDefinition_20270101)
	if err == nil {
		if obj.TableWidgetDefinition_20270101 != nil && obj.TableWidgetDefinition_20270101.UnparsedObject == nil {
			jsonTableWidgetDefinition_20270101, _ := datadog.Marshal(obj.TableWidgetDefinition_20270101)
			if string(jsonTableWidgetDefinition_20270101) == "{}" { // empty struct
				obj.TableWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TableWidgetDefinition_20270101 = nil
		}
	} else {
		obj.TableWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into QueryValueWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueWidgetDefinition_20270101)
	if err == nil {
		if obj.QueryValueWidgetDefinition_20270101 != nil && obj.QueryValueWidgetDefinition_20270101.UnparsedObject == nil {
			jsonQueryValueWidgetDefinition_20270101, _ := datadog.Marshal(obj.QueryValueWidgetDefinition_20270101)
			if string(jsonQueryValueWidgetDefinition_20270101) == "{}" { // empty struct
				obj.QueryValueWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueWidgetDefinition_20270101 = nil
		}
	} else {
		obj.QueryValueWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into RetentionCurveWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.RetentionCurveWidgetDefinition_20270101)
	if err == nil {
		if obj.RetentionCurveWidgetDefinition_20270101 != nil && obj.RetentionCurveWidgetDefinition_20270101.UnparsedObject == nil {
			jsonRetentionCurveWidgetDefinition_20270101, _ := datadog.Marshal(obj.RetentionCurveWidgetDefinition_20270101)
			if string(jsonRetentionCurveWidgetDefinition_20270101) == "{}" { // empty struct
				obj.RetentionCurveWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RetentionCurveWidgetDefinition_20270101 = nil
		}
	} else {
		obj.RetentionCurveWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into RunWorkflowWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.RunWorkflowWidgetDefinition_20270101)
	if err == nil {
		if obj.RunWorkflowWidgetDefinition_20270101 != nil && obj.RunWorkflowWidgetDefinition_20270101.UnparsedObject == nil {
			jsonRunWorkflowWidgetDefinition_20270101, _ := datadog.Marshal(obj.RunWorkflowWidgetDefinition_20270101)
			if string(jsonRunWorkflowWidgetDefinition_20270101) == "{}" { // empty struct
				obj.RunWorkflowWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RunWorkflowWidgetDefinition_20270101 = nil
		}
	} else {
		obj.RunWorkflowWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into SankeyWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.SankeyWidgetDefinition_20270101)
	if err == nil {
		if obj.SankeyWidgetDefinition_20270101 != nil && obj.SankeyWidgetDefinition_20270101.UnparsedObject == nil {
			jsonSankeyWidgetDefinition_20270101, _ := datadog.Marshal(obj.SankeyWidgetDefinition_20270101)
			if string(jsonSankeyWidgetDefinition_20270101) == "{}" { // empty struct
				obj.SankeyWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SankeyWidgetDefinition_20270101 = nil
		}
	} else {
		obj.SankeyWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ScatterPlotWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ScatterPlotWidgetDefinition_20270101)
	if err == nil {
		if obj.ScatterPlotWidgetDefinition_20270101 != nil && obj.ScatterPlotWidgetDefinition_20270101.UnparsedObject == nil {
			jsonScatterPlotWidgetDefinition_20270101, _ := datadog.Marshal(obj.ScatterPlotWidgetDefinition_20270101)
			if string(jsonScatterPlotWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ScatterPlotWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ScatterPlotWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ScatterPlotWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ServiceMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ServiceMapWidgetDefinition_20270101)
	if err == nil {
		if obj.ServiceMapWidgetDefinition_20270101 != nil && obj.ServiceMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonServiceMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.ServiceMapWidgetDefinition_20270101)
			if string(jsonServiceMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ServiceMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ServiceMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ServiceMapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into SLOWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.SLOWidgetDefinition_20270101)
	if err == nil {
		if obj.SLOWidgetDefinition_20270101 != nil && obj.SLOWidgetDefinition_20270101.UnparsedObject == nil {
			jsonSLOWidgetDefinition_20270101, _ := datadog.Marshal(obj.SLOWidgetDefinition_20270101)
			if string(jsonSLOWidgetDefinition_20270101) == "{}" { // empty struct
				obj.SLOWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SLOWidgetDefinition_20270101 = nil
		}
	} else {
		obj.SLOWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into SLOListWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.SLOListWidgetDefinition_20270101)
	if err == nil {
		if obj.SLOListWidgetDefinition_20270101 != nil && obj.SLOListWidgetDefinition_20270101.UnparsedObject == nil {
			jsonSLOListWidgetDefinition_20270101, _ := datadog.Marshal(obj.SLOListWidgetDefinition_20270101)
			if string(jsonSLOListWidgetDefinition_20270101) == "{}" { // empty struct
				obj.SLOListWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SLOListWidgetDefinition_20270101 = nil
		}
	} else {
		obj.SLOListWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into SplitGraphWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.SplitGraphWidgetDefinition_20270101)
	if err == nil {
		if obj.SplitGraphWidgetDefinition_20270101 != nil && obj.SplitGraphWidgetDefinition_20270101.UnparsedObject == nil {
			jsonSplitGraphWidgetDefinition_20270101, _ := datadog.Marshal(obj.SplitGraphWidgetDefinition_20270101)
			if string(jsonSplitGraphWidgetDefinition_20270101) == "{}" { // empty struct
				obj.SplitGraphWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SplitGraphWidgetDefinition_20270101 = nil
		}
	} else {
		obj.SplitGraphWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into SunburstWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.SunburstWidgetDefinition_20270101)
	if err == nil {
		if obj.SunburstWidgetDefinition_20270101 != nil && obj.SunburstWidgetDefinition_20270101.UnparsedObject == nil {
			jsonSunburstWidgetDefinition_20270101, _ := datadog.Marshal(obj.SunburstWidgetDefinition_20270101)
			if string(jsonSunburstWidgetDefinition_20270101) == "{}" { // empty struct
				obj.SunburstWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.SunburstWidgetDefinition_20270101 = nil
		}
	} else {
		obj.SunburstWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetDefinition_20270101)
	if err == nil {
		if obj.TimeseriesWidgetDefinition_20270101 != nil && obj.TimeseriesWidgetDefinition_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetDefinition_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetDefinition_20270101)
			if string(jsonTimeseriesWidgetDefinition_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetDefinition_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ToplistWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ToplistWidgetDefinition_20270101)
	if err == nil {
		if obj.ToplistWidgetDefinition_20270101 != nil && obj.ToplistWidgetDefinition_20270101.UnparsedObject == nil {
			jsonToplistWidgetDefinition_20270101, _ := datadog.Marshal(obj.ToplistWidgetDefinition_20270101)
			if string(jsonToplistWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ToplistWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ToplistWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into TopologyMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.TopologyMapWidgetDefinition_20270101)
	if err == nil {
		if obj.TopologyMapWidgetDefinition_20270101 != nil && obj.TopologyMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonTopologyMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.TopologyMapWidgetDefinition_20270101)
			if string(jsonTopologyMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.TopologyMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TopologyMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.TopologyMapWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into ServiceSummaryWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.ServiceSummaryWidgetDefinition_20270101)
	if err == nil {
		if obj.ServiceSummaryWidgetDefinition_20270101 != nil && obj.ServiceSummaryWidgetDefinition_20270101.UnparsedObject == nil {
			jsonServiceSummaryWidgetDefinition_20270101, _ := datadog.Marshal(obj.ServiceSummaryWidgetDefinition_20270101)
			if string(jsonServiceSummaryWidgetDefinition_20270101) == "{}" { // empty struct
				obj.ServiceSummaryWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ServiceSummaryWidgetDefinition_20270101 = nil
		}
	} else {
		obj.ServiceSummaryWidgetDefinition_20270101 = nil
	}

	// try to unmarshal data into TreeMapWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.TreeMapWidgetDefinition_20270101)
	if err == nil {
		if obj.TreeMapWidgetDefinition_20270101 != nil && obj.TreeMapWidgetDefinition_20270101.UnparsedObject == nil {
			jsonTreeMapWidgetDefinition_20270101, _ := datadog.Marshal(obj.TreeMapWidgetDefinition_20270101)
			if string(jsonTreeMapWidgetDefinition_20270101) == "{}" { // empty struct
				obj.TreeMapWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TreeMapWidgetDefinition_20270101 = nil
		}
	} else {
		obj.TreeMapWidgetDefinition_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.AlertGraphWidgetDefinition_20270101 = nil
		obj.AlertValueWidgetDefinition_20270101 = nil
		obj.BarChartWidgetDefinition_20270101 = nil
		obj.ChangeWidgetDefinition_20270101 = nil
		obj.CheckStatusWidgetDefinition_20270101 = nil
		obj.CohortWidgetDefinition_20270101 = nil
		obj.DistributionWidgetDefinition_20270101 = nil
		obj.EmbeddedAppWidgetDefinition_20270101 = nil
		obj.EventStreamWidgetDefinition_20270101 = nil
		obj.EventTimelineWidgetDefinition_20270101 = nil
		obj.FreeTextWidgetDefinition_20270101 = nil
		obj.FunnelWidgetDefinition_20270101 = nil
		obj.GeomapWidgetDefinition_20270101 = nil
		obj.GroupWidgetDefinition_20270101 = nil
		obj.HeatgridWidgetDefinition_20270101 = nil
		obj.HeatMapWidgetDefinition_20270101 = nil
		obj.HostMapWidgetDefinition_20270101 = nil
		obj.IFrameWidgetDefinition_20270101 = nil
		obj.ImageWidgetDefinition_20270101 = nil
		obj.JourneyMapWidgetDefinition_20270101 = nil
		obj.ListStreamWidgetDefinition_20270101 = nil
		obj.LogStreamWidgetDefinition_20270101 = nil
		obj.MonitorSummaryWidgetDefinition_20270101 = nil
		obj.NoteWidgetDefinition_20270101 = nil
		obj.PointPlotWidgetDefinition_20270101 = nil
		obj.PowerpackWidgetDefinition_20270101 = nil
		obj.TableWidgetDefinition_20270101 = nil
		obj.QueryValueWidgetDefinition_20270101 = nil
		obj.RetentionCurveWidgetDefinition_20270101 = nil
		obj.RunWorkflowWidgetDefinition_20270101 = nil
		obj.SankeyWidgetDefinition_20270101 = nil
		obj.ScatterPlotWidgetDefinition_20270101 = nil
		obj.ServiceMapWidgetDefinition_20270101 = nil
		obj.SLOWidgetDefinition_20270101 = nil
		obj.SLOListWidgetDefinition_20270101 = nil
		obj.SplitGraphWidgetDefinition_20270101 = nil
		obj.SunburstWidgetDefinition_20270101 = nil
		obj.TimeseriesWidgetDefinition_20270101 = nil
		obj.ToplistWidgetDefinition_20270101 = nil
		obj.TopologyMapWidgetDefinition_20270101 = nil
		obj.ServiceSummaryWidgetDefinition_20270101 = nil
		obj.TreeMapWidgetDefinition_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj DashboardBackendWidgetDefinition) MarshalJSON() ([]byte, error) {
	if obj.AlertGraphWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.AlertGraphWidgetDefinition_20270101)
	}

	if obj.AlertValueWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.AlertValueWidgetDefinition_20270101)
	}

	if obj.BarChartWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.BarChartWidgetDefinition_20270101)
	}

	if obj.ChangeWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ChangeWidgetDefinition_20270101)
	}

	if obj.CheckStatusWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.CheckStatusWidgetDefinition_20270101)
	}

	if obj.CohortWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.CohortWidgetDefinition_20270101)
	}

	if obj.DistributionWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.DistributionWidgetDefinition_20270101)
	}

	if obj.EmbeddedAppWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.EmbeddedAppWidgetDefinition_20270101)
	}

	if obj.EventStreamWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.EventStreamWidgetDefinition_20270101)
	}

	if obj.EventTimelineWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.EventTimelineWidgetDefinition_20270101)
	}

	if obj.FreeTextWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.FreeTextWidgetDefinition_20270101)
	}

	if obj.FunnelWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.FunnelWidgetDefinition_20270101)
	}

	if obj.GeomapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.GeomapWidgetDefinition_20270101)
	}

	if obj.GroupWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.GroupWidgetDefinition_20270101)
	}

	if obj.HeatgridWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.HeatgridWidgetDefinition_20270101)
	}

	if obj.HeatMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.HeatMapWidgetDefinition_20270101)
	}

	if obj.HostMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.HostMapWidgetDefinition_20270101)
	}

	if obj.IFrameWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.IFrameWidgetDefinition_20270101)
	}

	if obj.ImageWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ImageWidgetDefinition_20270101)
	}

	if obj.JourneyMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.JourneyMapWidgetDefinition_20270101)
	}

	if obj.ListStreamWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ListStreamWidgetDefinition_20270101)
	}

	if obj.LogStreamWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.LogStreamWidgetDefinition_20270101)
	}

	if obj.MonitorSummaryWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.MonitorSummaryWidgetDefinition_20270101)
	}

	if obj.NoteWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.NoteWidgetDefinition_20270101)
	}

	if obj.PointPlotWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.PointPlotWidgetDefinition_20270101)
	}

	if obj.PowerpackWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.PowerpackWidgetDefinition_20270101)
	}

	if obj.TableWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TableWidgetDefinition_20270101)
	}

	if obj.QueryValueWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueWidgetDefinition_20270101)
	}

	if obj.RetentionCurveWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.RetentionCurveWidgetDefinition_20270101)
	}

	if obj.RunWorkflowWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.RunWorkflowWidgetDefinition_20270101)
	}

	if obj.SankeyWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.SankeyWidgetDefinition_20270101)
	}

	if obj.ScatterPlotWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ScatterPlotWidgetDefinition_20270101)
	}

	if obj.ServiceMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ServiceMapWidgetDefinition_20270101)
	}

	if obj.SLOWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.SLOWidgetDefinition_20270101)
	}

	if obj.SLOListWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.SLOListWidgetDefinition_20270101)
	}

	if obj.SplitGraphWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.SplitGraphWidgetDefinition_20270101)
	}

	if obj.SunburstWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.SunburstWidgetDefinition_20270101)
	}

	if obj.TimeseriesWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetDefinition_20270101)
	}

	if obj.ToplistWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ToplistWidgetDefinition_20270101)
	}

	if obj.TopologyMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TopologyMapWidgetDefinition_20270101)
	}

	if obj.ServiceSummaryWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ServiceSummaryWidgetDefinition_20270101)
	}

	if obj.TreeMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TreeMapWidgetDefinition_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *DashboardBackendWidgetDefinition) GetActualInstance() interface{} {
	if obj.AlertGraphWidgetDefinition_20270101 != nil {
		return obj.AlertGraphWidgetDefinition_20270101
	}

	if obj.AlertValueWidgetDefinition_20270101 != nil {
		return obj.AlertValueWidgetDefinition_20270101
	}

	if obj.BarChartWidgetDefinition_20270101 != nil {
		return obj.BarChartWidgetDefinition_20270101
	}

	if obj.ChangeWidgetDefinition_20270101 != nil {
		return obj.ChangeWidgetDefinition_20270101
	}

	if obj.CheckStatusWidgetDefinition_20270101 != nil {
		return obj.CheckStatusWidgetDefinition_20270101
	}

	if obj.CohortWidgetDefinition_20270101 != nil {
		return obj.CohortWidgetDefinition_20270101
	}

	if obj.DistributionWidgetDefinition_20270101 != nil {
		return obj.DistributionWidgetDefinition_20270101
	}

	if obj.EmbeddedAppWidgetDefinition_20270101 != nil {
		return obj.EmbeddedAppWidgetDefinition_20270101
	}

	if obj.EventStreamWidgetDefinition_20270101 != nil {
		return obj.EventStreamWidgetDefinition_20270101
	}

	if obj.EventTimelineWidgetDefinition_20270101 != nil {
		return obj.EventTimelineWidgetDefinition_20270101
	}

	if obj.FreeTextWidgetDefinition_20270101 != nil {
		return obj.FreeTextWidgetDefinition_20270101
	}

	if obj.FunnelWidgetDefinition_20270101 != nil {
		return obj.FunnelWidgetDefinition_20270101
	}

	if obj.GeomapWidgetDefinition_20270101 != nil {
		return obj.GeomapWidgetDefinition_20270101
	}

	if obj.GroupWidgetDefinition_20270101 != nil {
		return obj.GroupWidgetDefinition_20270101
	}

	if obj.HeatgridWidgetDefinition_20270101 != nil {
		return obj.HeatgridWidgetDefinition_20270101
	}

	if obj.HeatMapWidgetDefinition_20270101 != nil {
		return obj.HeatMapWidgetDefinition_20270101
	}

	if obj.HostMapWidgetDefinition_20270101 != nil {
		return obj.HostMapWidgetDefinition_20270101
	}

	if obj.IFrameWidgetDefinition_20270101 != nil {
		return obj.IFrameWidgetDefinition_20270101
	}

	if obj.ImageWidgetDefinition_20270101 != nil {
		return obj.ImageWidgetDefinition_20270101
	}

	if obj.JourneyMapWidgetDefinition_20270101 != nil {
		return obj.JourneyMapWidgetDefinition_20270101
	}

	if obj.ListStreamWidgetDefinition_20270101 != nil {
		return obj.ListStreamWidgetDefinition_20270101
	}

	if obj.LogStreamWidgetDefinition_20270101 != nil {
		return obj.LogStreamWidgetDefinition_20270101
	}

	if obj.MonitorSummaryWidgetDefinition_20270101 != nil {
		return obj.MonitorSummaryWidgetDefinition_20270101
	}

	if obj.NoteWidgetDefinition_20270101 != nil {
		return obj.NoteWidgetDefinition_20270101
	}

	if obj.PointPlotWidgetDefinition_20270101 != nil {
		return obj.PointPlotWidgetDefinition_20270101
	}

	if obj.PowerpackWidgetDefinition_20270101 != nil {
		return obj.PowerpackWidgetDefinition_20270101
	}

	if obj.TableWidgetDefinition_20270101 != nil {
		return obj.TableWidgetDefinition_20270101
	}

	if obj.QueryValueWidgetDefinition_20270101 != nil {
		return obj.QueryValueWidgetDefinition_20270101
	}

	if obj.RetentionCurveWidgetDefinition_20270101 != nil {
		return obj.RetentionCurveWidgetDefinition_20270101
	}

	if obj.RunWorkflowWidgetDefinition_20270101 != nil {
		return obj.RunWorkflowWidgetDefinition_20270101
	}

	if obj.SankeyWidgetDefinition_20270101 != nil {
		return obj.SankeyWidgetDefinition_20270101
	}

	if obj.ScatterPlotWidgetDefinition_20270101 != nil {
		return obj.ScatterPlotWidgetDefinition_20270101
	}

	if obj.ServiceMapWidgetDefinition_20270101 != nil {
		return obj.ServiceMapWidgetDefinition_20270101
	}

	if obj.SLOWidgetDefinition_20270101 != nil {
		return obj.SLOWidgetDefinition_20270101
	}

	if obj.SLOListWidgetDefinition_20270101 != nil {
		return obj.SLOListWidgetDefinition_20270101
	}

	if obj.SplitGraphWidgetDefinition_20270101 != nil {
		return obj.SplitGraphWidgetDefinition_20270101
	}

	if obj.SunburstWidgetDefinition_20270101 != nil {
		return obj.SunburstWidgetDefinition_20270101
	}

	if obj.TimeseriesWidgetDefinition_20270101 != nil {
		return obj.TimeseriesWidgetDefinition_20270101
	}

	if obj.ToplistWidgetDefinition_20270101 != nil {
		return obj.ToplistWidgetDefinition_20270101
	}

	if obj.TopologyMapWidgetDefinition_20270101 != nil {
		return obj.TopologyMapWidgetDefinition_20270101
	}

	if obj.ServiceSummaryWidgetDefinition_20270101 != nil {
		return obj.ServiceSummaryWidgetDefinition_20270101
	}

	if obj.TreeMapWidgetDefinition_20270101 != nil {
		return obj.TreeMapWidgetDefinition_20270101
	}

	// all schemas are nil
	return nil
}
