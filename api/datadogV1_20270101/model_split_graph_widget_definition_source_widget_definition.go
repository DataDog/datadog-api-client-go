// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SplitGraphWidgetDefinitionSourceWidgetDefinition - Definition of the widget to split across multiple graphs.
type SplitGraphWidgetDefinitionSourceWidgetDefinition struct {
	BarChartWidgetDefinition_20270101     *BarChartWidgetDefinition
	ChangeWidgetDefinition_20270101       *ChangeWidgetDefinition
	DistributionWidgetDefinition_20270101 *DistributionWidgetDefinition
	GeomapWidgetDefinition_20270101       *GeomapWidgetDefinition
	HeatgridWidgetDefinition_20270101     *HeatgridWidgetDefinition
	TableWidgetDefinition_20270101        *TableWidgetDefinition
	QueryValueWidgetDefinition_20270101   *QueryValueWidgetDefinition
	ScatterPlotWidgetDefinition_20270101  *ScatterPlotWidgetDefinition
	SunburstWidgetDefinition_20270101     *SunburstWidgetDefinition
	TimeseriesWidgetDefinition_20270101   *TimeseriesWidgetDefinition
	ToplistWidgetDefinition_20270101      *ToplistWidgetDefinition
	TreeMapWidgetDefinition_20270101      *TreeMapWidgetDefinition
	WildcardWidgetDefinition_20270101     *WildcardWidgetDefinition

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// BarChartWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns BarChartWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func BarChartWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *BarChartWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{BarChartWidgetDefinition_20270101: v}
}

// ChangeWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns ChangeWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func ChangeWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *ChangeWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{ChangeWidgetDefinition_20270101: v}
}

// DistributionWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns DistributionWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func DistributionWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *DistributionWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{DistributionWidgetDefinition_20270101: v}
}

// GeomapWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns GeomapWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func GeomapWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *GeomapWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{GeomapWidgetDefinition_20270101: v}
}

// HeatgridWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns HeatgridWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func HeatgridWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *HeatgridWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{HeatgridWidgetDefinition_20270101: v}
}

// TableWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns TableWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func TableWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *TableWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{TableWidgetDefinition_20270101: v}
}

// QueryValueWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns QueryValueWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func QueryValueWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *QueryValueWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{QueryValueWidgetDefinition_20270101: v}
}

// ScatterPlotWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns ScatterPlotWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func ScatterPlotWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *ScatterPlotWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{ScatterPlotWidgetDefinition_20270101: v}
}

// SunburstWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns SunburstWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func SunburstWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *SunburstWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{SunburstWidgetDefinition_20270101: v}
}

// TimeseriesWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns TimeseriesWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func TimeseriesWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *TimeseriesWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{TimeseriesWidgetDefinition_20270101: v}
}

// ToplistWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns ToplistWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func ToplistWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *ToplistWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{ToplistWidgetDefinition_20270101: v}
}

// TreeMapWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns TreeMapWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func TreeMapWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *TreeMapWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{TreeMapWidgetDefinition_20270101: v}
}

// WildcardWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition is a convenience function that returns WildcardWidgetDefinition wrapped in SplitGraphWidgetDefinitionSourceWidgetDefinition.
func WildcardWidgetDefinition_20270101AsSplitGraphWidgetDefinitionSourceWidgetDefinition(v *WildcardWidgetDefinition) SplitGraphWidgetDefinitionSourceWidgetDefinition {
	return SplitGraphWidgetDefinitionSourceWidgetDefinition{WildcardWidgetDefinition_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *SplitGraphWidgetDefinitionSourceWidgetDefinition) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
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

	// try to unmarshal data into WildcardWidgetDefinition_20270101
	err = datadog.Unmarshal(data, &obj.WildcardWidgetDefinition_20270101)
	if err == nil {
		if obj.WildcardWidgetDefinition_20270101 != nil && obj.WildcardWidgetDefinition_20270101.UnparsedObject == nil {
			jsonWildcardWidgetDefinition_20270101, _ := datadog.Marshal(obj.WildcardWidgetDefinition_20270101)
			if string(jsonWildcardWidgetDefinition_20270101) == "{}" { // empty struct
				obj.WildcardWidgetDefinition_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.WildcardWidgetDefinition_20270101 = nil
		}
	} else {
		obj.WildcardWidgetDefinition_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.BarChartWidgetDefinition_20270101 = nil
		obj.ChangeWidgetDefinition_20270101 = nil
		obj.DistributionWidgetDefinition_20270101 = nil
		obj.GeomapWidgetDefinition_20270101 = nil
		obj.HeatgridWidgetDefinition_20270101 = nil
		obj.TableWidgetDefinition_20270101 = nil
		obj.QueryValueWidgetDefinition_20270101 = nil
		obj.ScatterPlotWidgetDefinition_20270101 = nil
		obj.SunburstWidgetDefinition_20270101 = nil
		obj.TimeseriesWidgetDefinition_20270101 = nil
		obj.ToplistWidgetDefinition_20270101 = nil
		obj.TreeMapWidgetDefinition_20270101 = nil
		obj.WildcardWidgetDefinition_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj SplitGraphWidgetDefinitionSourceWidgetDefinition) MarshalJSON() ([]byte, error) {
	if obj.BarChartWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.BarChartWidgetDefinition_20270101)
	}

	if obj.ChangeWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ChangeWidgetDefinition_20270101)
	}

	if obj.DistributionWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.DistributionWidgetDefinition_20270101)
	}

	if obj.GeomapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.GeomapWidgetDefinition_20270101)
	}

	if obj.HeatgridWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.HeatgridWidgetDefinition_20270101)
	}

	if obj.TableWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TableWidgetDefinition_20270101)
	}

	if obj.QueryValueWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueWidgetDefinition_20270101)
	}

	if obj.ScatterPlotWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.ScatterPlotWidgetDefinition_20270101)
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

	if obj.TreeMapWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.TreeMapWidgetDefinition_20270101)
	}

	if obj.WildcardWidgetDefinition_20270101 != nil {
		return datadog.Marshal(&obj.WildcardWidgetDefinition_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *SplitGraphWidgetDefinitionSourceWidgetDefinition) GetActualInstance() interface{} {
	if obj.BarChartWidgetDefinition_20270101 != nil {
		return obj.BarChartWidgetDefinition_20270101
	}

	if obj.ChangeWidgetDefinition_20270101 != nil {
		return obj.ChangeWidgetDefinition_20270101
	}

	if obj.DistributionWidgetDefinition_20270101 != nil {
		return obj.DistributionWidgetDefinition_20270101
	}

	if obj.GeomapWidgetDefinition_20270101 != nil {
		return obj.GeomapWidgetDefinition_20270101
	}

	if obj.HeatgridWidgetDefinition_20270101 != nil {
		return obj.HeatgridWidgetDefinition_20270101
	}

	if obj.TableWidgetDefinition_20270101 != nil {
		return obj.TableWidgetDefinition_20270101
	}

	if obj.QueryValueWidgetDefinition_20270101 != nil {
		return obj.QueryValueWidgetDefinition_20270101
	}

	if obj.ScatterPlotWidgetDefinition_20270101 != nil {
		return obj.ScatterPlotWidgetDefinition_20270101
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

	if obj.TreeMapWidgetDefinition_20270101 != nil {
		return obj.TreeMapWidgetDefinition_20270101
	}

	if obj.WildcardWidgetDefinition_20270101 != nil {
		return obj.WildcardWidgetDefinition_20270101
	}

	// all schemas are nil
	return nil
}
