// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TimeseriesWidgetRequest - Timeseries Widget Request.
type TimeseriesWidgetRequest struct {
	TimeseriesWidgetMetricRequest_20270101           *TimeseriesWidgetMetricRequest
	TimeseriesWidgetFormulaRequest_20270101          *TimeseriesWidgetFormulaRequest
	TimeseriesWidgetLogRequest_20270101              *TimeseriesWidgetLogRequest
	TimeseriesWidgetApmRequest_20270101              *TimeseriesWidgetApmRequest
	TimeseriesWidgetNetworkRequest_20270101          *TimeseriesWidgetNetworkRequest
	TimeseriesWidgetRumRequest_20270101              *TimeseriesWidgetRumRequest
	TimeseriesWidgetSecurityRequest_20270101         *TimeseriesWidgetSecurityRequest
	TimeseriesWidgetEventRequest_20270101            *TimeseriesWidgetEventRequest
	TimeseriesWidgetProfilingMetricsRequest_20270101 *TimeseriesWidgetProfilingMetricsRequest
	TimeseriesWidgetAuditRequest_20270101            *TimeseriesWidgetAuditRequest
	TimeseriesWidgetProcessRequest_20270101          *TimeseriesWidgetProcessRequest

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TimeseriesWidgetMetricRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetMetricRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetMetricRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetMetricRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetMetricRequest_20270101: v}
}

// TimeseriesWidgetFormulaRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetFormulaRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetFormulaRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetFormulaRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetFormulaRequest_20270101: v}
}

// TimeseriesWidgetLogRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetLogRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetLogRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetLogRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetLogRequest_20270101: v}
}

// TimeseriesWidgetApmRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetApmRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetApmRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetApmRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetApmRequest_20270101: v}
}

// TimeseriesWidgetNetworkRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetNetworkRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetNetworkRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetNetworkRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetNetworkRequest_20270101: v}
}

// TimeseriesWidgetRumRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetRumRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetRumRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetRumRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetRumRequest_20270101: v}
}

// TimeseriesWidgetSecurityRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetSecurityRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetSecurityRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetSecurityRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetSecurityRequest_20270101: v}
}

// TimeseriesWidgetEventRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetEventRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetEventRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetEventRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetEventRequest_20270101: v}
}

// TimeseriesWidgetProfilingMetricsRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetProfilingMetricsRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetProfilingMetricsRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetProfilingMetricsRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetProfilingMetricsRequest_20270101: v}
}

// TimeseriesWidgetAuditRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetAuditRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetAuditRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetAuditRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetAuditRequest_20270101: v}
}

// TimeseriesWidgetProcessRequest_20270101AsTimeseriesWidgetRequest is a convenience function that returns TimeseriesWidgetProcessRequest wrapped in TimeseriesWidgetRequest.
func TimeseriesWidgetProcessRequest_20270101AsTimeseriesWidgetRequest(v *TimeseriesWidgetProcessRequest) TimeseriesWidgetRequest {
	return TimeseriesWidgetRequest{TimeseriesWidgetProcessRequest_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TimeseriesWidgetRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TimeseriesWidgetMetricRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetMetricRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetMetricRequest_20270101 != nil && obj.TimeseriesWidgetMetricRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetMetricRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetMetricRequest_20270101)
			if string(jsonTimeseriesWidgetMetricRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetMetricRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetMetricRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetMetricRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetFormulaRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetFormulaRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetFormulaRequest_20270101 != nil && obj.TimeseriesWidgetFormulaRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetFormulaRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetFormulaRequest_20270101)
			if string(jsonTimeseriesWidgetFormulaRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetFormulaRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetFormulaRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetFormulaRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetLogRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetLogRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetLogRequest_20270101 != nil && obj.TimeseriesWidgetLogRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetLogRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetLogRequest_20270101)
			if string(jsonTimeseriesWidgetLogRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetLogRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetLogRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetLogRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetApmRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetApmRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetApmRequest_20270101 != nil && obj.TimeseriesWidgetApmRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetApmRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetApmRequest_20270101)
			if string(jsonTimeseriesWidgetApmRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetApmRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetApmRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetApmRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetNetworkRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetNetworkRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetNetworkRequest_20270101 != nil && obj.TimeseriesWidgetNetworkRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetNetworkRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetNetworkRequest_20270101)
			if string(jsonTimeseriesWidgetNetworkRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetNetworkRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetNetworkRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetNetworkRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetRumRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetRumRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetRumRequest_20270101 != nil && obj.TimeseriesWidgetRumRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetRumRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetRumRequest_20270101)
			if string(jsonTimeseriesWidgetRumRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetRumRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetRumRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetRumRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetSecurityRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetSecurityRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetSecurityRequest_20270101 != nil && obj.TimeseriesWidgetSecurityRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetSecurityRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetSecurityRequest_20270101)
			if string(jsonTimeseriesWidgetSecurityRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetSecurityRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetSecurityRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetSecurityRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetEventRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetEventRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetEventRequest_20270101 != nil && obj.TimeseriesWidgetEventRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetEventRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetEventRequest_20270101)
			if string(jsonTimeseriesWidgetEventRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetEventRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetEventRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetEventRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetProfilingMetricsRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetProfilingMetricsRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetProfilingMetricsRequest_20270101 != nil && obj.TimeseriesWidgetProfilingMetricsRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetProfilingMetricsRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetProfilingMetricsRequest_20270101)
			if string(jsonTimeseriesWidgetProfilingMetricsRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetProfilingMetricsRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetProfilingMetricsRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetProfilingMetricsRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetAuditRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetAuditRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetAuditRequest_20270101 != nil && obj.TimeseriesWidgetAuditRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetAuditRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetAuditRequest_20270101)
			if string(jsonTimeseriesWidgetAuditRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetAuditRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetAuditRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetAuditRequest_20270101 = nil
	}

	// try to unmarshal data into TimeseriesWidgetProcessRequest_20270101
	err = datadog.Unmarshal(data, &obj.TimeseriesWidgetProcessRequest_20270101)
	if err == nil {
		if obj.TimeseriesWidgetProcessRequest_20270101 != nil && obj.TimeseriesWidgetProcessRequest_20270101.UnparsedObject == nil {
			jsonTimeseriesWidgetProcessRequest_20270101, _ := datadog.Marshal(obj.TimeseriesWidgetProcessRequest_20270101)
			if string(jsonTimeseriesWidgetProcessRequest_20270101) == "{}" { // empty struct
				obj.TimeseriesWidgetProcessRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TimeseriesWidgetProcessRequest_20270101 = nil
		}
	} else {
		obj.TimeseriesWidgetProcessRequest_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TimeseriesWidgetMetricRequest_20270101 = nil
		obj.TimeseriesWidgetFormulaRequest_20270101 = nil
		obj.TimeseriesWidgetLogRequest_20270101 = nil
		obj.TimeseriesWidgetApmRequest_20270101 = nil
		obj.TimeseriesWidgetNetworkRequest_20270101 = nil
		obj.TimeseriesWidgetRumRequest_20270101 = nil
		obj.TimeseriesWidgetSecurityRequest_20270101 = nil
		obj.TimeseriesWidgetEventRequest_20270101 = nil
		obj.TimeseriesWidgetProfilingMetricsRequest_20270101 = nil
		obj.TimeseriesWidgetAuditRequest_20270101 = nil
		obj.TimeseriesWidgetProcessRequest_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TimeseriesWidgetRequest) MarshalJSON() ([]byte, error) {
	if obj.TimeseriesWidgetMetricRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetMetricRequest_20270101)
	}

	if obj.TimeseriesWidgetFormulaRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetFormulaRequest_20270101)
	}

	if obj.TimeseriesWidgetLogRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetLogRequest_20270101)
	}

	if obj.TimeseriesWidgetApmRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetApmRequest_20270101)
	}

	if obj.TimeseriesWidgetNetworkRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetNetworkRequest_20270101)
	}

	if obj.TimeseriesWidgetRumRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetRumRequest_20270101)
	}

	if obj.TimeseriesWidgetSecurityRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetSecurityRequest_20270101)
	}

	if obj.TimeseriesWidgetEventRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetEventRequest_20270101)
	}

	if obj.TimeseriesWidgetProfilingMetricsRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetProfilingMetricsRequest_20270101)
	}

	if obj.TimeseriesWidgetAuditRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetAuditRequest_20270101)
	}

	if obj.TimeseriesWidgetProcessRequest_20270101 != nil {
		return datadog.Marshal(&obj.TimeseriesWidgetProcessRequest_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TimeseriesWidgetRequest) GetActualInstance() interface{} {
	if obj.TimeseriesWidgetMetricRequest_20270101 != nil {
		return obj.TimeseriesWidgetMetricRequest_20270101
	}

	if obj.TimeseriesWidgetFormulaRequest_20270101 != nil {
		return obj.TimeseriesWidgetFormulaRequest_20270101
	}

	if obj.TimeseriesWidgetLogRequest_20270101 != nil {
		return obj.TimeseriesWidgetLogRequest_20270101
	}

	if obj.TimeseriesWidgetApmRequest_20270101 != nil {
		return obj.TimeseriesWidgetApmRequest_20270101
	}

	if obj.TimeseriesWidgetNetworkRequest_20270101 != nil {
		return obj.TimeseriesWidgetNetworkRequest_20270101
	}

	if obj.TimeseriesWidgetRumRequest_20270101 != nil {
		return obj.TimeseriesWidgetRumRequest_20270101
	}

	if obj.TimeseriesWidgetSecurityRequest_20270101 != nil {
		return obj.TimeseriesWidgetSecurityRequest_20270101
	}

	if obj.TimeseriesWidgetEventRequest_20270101 != nil {
		return obj.TimeseriesWidgetEventRequest_20270101
	}

	if obj.TimeseriesWidgetProfilingMetricsRequest_20270101 != nil {
		return obj.TimeseriesWidgetProfilingMetricsRequest_20270101
	}

	if obj.TimeseriesWidgetAuditRequest_20270101 != nil {
		return obj.TimeseriesWidgetAuditRequest_20270101
	}

	if obj.TimeseriesWidgetProcessRequest_20270101 != nil {
		return obj.TimeseriesWidgetProcessRequest_20270101
	}

	// all schemas are nil
	return nil
}
