// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// HeatmapBackendRequest - Heatmap Backend Request.
type HeatmapBackendRequest struct {
	StyledMetricRequest_20270101           *StyledMetricRequest
	HeatmapBackendRequestFormula_20270101  *HeatmapBackendRequestFormula
	StyledProcessRequest_20270101          *StyledProcessRequest
	StyledMetricsHistogramRequest_20270101 *StyledMetricsHistogramRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// StyledMetricRequest_20270101AsHeatmapBackendRequest is a convenience function that returns StyledMetricRequest wrapped in HeatmapBackendRequest.
func StyledMetricRequest_20270101AsHeatmapBackendRequest(v *StyledMetricRequest) HeatmapBackendRequest {
	return HeatmapBackendRequest{StyledMetricRequest_20270101: v}
}

// HeatmapBackendRequestFormula_20270101AsHeatmapBackendRequest is a convenience function that returns HeatmapBackendRequestFormula wrapped in HeatmapBackendRequest.
func HeatmapBackendRequestFormula_20270101AsHeatmapBackendRequest(v *HeatmapBackendRequestFormula) HeatmapBackendRequest {
	return HeatmapBackendRequest{HeatmapBackendRequestFormula_20270101: v}
}

// StyledProcessRequest_20270101AsHeatmapBackendRequest is a convenience function that returns StyledProcessRequest wrapped in HeatmapBackendRequest.
func StyledProcessRequest_20270101AsHeatmapBackendRequest(v *StyledProcessRequest) HeatmapBackendRequest {
	return HeatmapBackendRequest{StyledProcessRequest_20270101: v}
}

// StyledMetricsHistogramRequest_20270101AsHeatmapBackendRequest is a convenience function that returns StyledMetricsHistogramRequest wrapped in HeatmapBackendRequest.
func StyledMetricsHistogramRequest_20270101AsHeatmapBackendRequest(v *StyledMetricsHistogramRequest) HeatmapBackendRequest {
	return HeatmapBackendRequest{StyledMetricsHistogramRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *HeatmapBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into StyledMetricRequest_20270101
	err = datadog.Unmarshal(data, &obj.StyledMetricRequest_20270101)
	if err == nil {
		if obj.StyledMetricRequest_20270101 != nil && obj.StyledMetricRequest_20270101.UnparsedObject == nil {
			jsonStyledMetricRequest_20270101, _ := datadog.Marshal(obj.StyledMetricRequest_20270101)
			if string(jsonStyledMetricRequest_20270101) == "{}" { // empty struct
				obj.StyledMetricRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.StyledMetricRequest_20270101 = nil
		}
	} else {
		obj.StyledMetricRequest_20270101 = nil
	}

	// try to unmarshal data into HeatmapBackendRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.HeatmapBackendRequestFormula_20270101)
	if err == nil {
		if obj.HeatmapBackendRequestFormula_20270101 != nil && obj.HeatmapBackendRequestFormula_20270101.UnparsedObject == nil {
			jsonHeatmapBackendRequestFormula_20270101, _ := datadog.Marshal(obj.HeatmapBackendRequestFormula_20270101)
			if string(jsonHeatmapBackendRequestFormula_20270101) == "{}" { // empty struct
				obj.HeatmapBackendRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.HeatmapBackendRequestFormula_20270101 = nil
		}
	} else {
		obj.HeatmapBackendRequestFormula_20270101 = nil
	}

	// try to unmarshal data into StyledProcessRequest_20270101
	err = datadog.Unmarshal(data, &obj.StyledProcessRequest_20270101)
	if err == nil {
		if obj.StyledProcessRequest_20270101 != nil && obj.StyledProcessRequest_20270101.UnparsedObject == nil {
			jsonStyledProcessRequest_20270101, _ := datadog.Marshal(obj.StyledProcessRequest_20270101)
			if string(jsonStyledProcessRequest_20270101) == "{}" { // empty struct
				obj.StyledProcessRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.StyledProcessRequest_20270101 = nil
		}
	} else {
		obj.StyledProcessRequest_20270101 = nil
	}

	// try to unmarshal data into StyledMetricsHistogramRequest_20270101
	err = datadog.Unmarshal(data, &obj.StyledMetricsHistogramRequest_20270101)
	if err == nil {
		if obj.StyledMetricsHistogramRequest_20270101 != nil && obj.StyledMetricsHistogramRequest_20270101.UnparsedObject == nil {
			jsonStyledMetricsHistogramRequest_20270101, _ := datadog.Marshal(obj.StyledMetricsHistogramRequest_20270101)
			if string(jsonStyledMetricsHistogramRequest_20270101) == "{}" { // empty struct
				obj.StyledMetricsHistogramRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.StyledMetricsHistogramRequest_20270101 = nil
		}
	} else {
		obj.StyledMetricsHistogramRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.StyledMetricRequest_20270101 = nil
		obj.HeatmapBackendRequestFormula_20270101 = nil
		obj.StyledProcessRequest_20270101 = nil
		obj.StyledMetricsHistogramRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj HeatmapBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.StyledMetricRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledMetricRequest_20270101)
	}

	if obj.HeatmapBackendRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.HeatmapBackendRequestFormula_20270101)
	}

	if obj.StyledProcessRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledProcessRequest_20270101)
	}

	if obj.StyledMetricsHistogramRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledMetricsHistogramRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *HeatmapBackendRequest) GetActualInstance() interface{} {
	if obj.StyledMetricRequest_20270101 != nil {
		return obj.StyledMetricRequest_20270101
	}

	if obj.HeatmapBackendRequestFormula_20270101 != nil {
		return obj.HeatmapBackendRequestFormula_20270101
	}

	if obj.StyledProcessRequest_20270101 != nil {
		return obj.StyledProcessRequest_20270101
	}

	if obj.StyledMetricsHistogramRequest_20270101 != nil {
		return obj.StyledMetricsHistogramRequest_20270101
	}

	// all schemas are nil
	return nil
}
