// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// DistributionBackendRequest - Distribution Backend Request.
type DistributionBackendRequest struct {
	DistributionBackendRequestFormula_20270101             *DistributionBackendRequestFormula
	StyledMetricRequest_20270101                           *StyledMetricRequest
	DistributionBackendRequestLogQuery_20270101            *DistributionBackendRequestLogQuery
	DistributionBackendRequestApmQuery_20270101            *DistributionBackendRequestApmQuery
	DistributionBackendRequestNetworkQuery_20270101        *DistributionBackendRequestNetworkQuery
	DistributionBackendRequestRumQuery_20270101            *DistributionBackendRequestRumQuery
	DistributionBackendRequestSecurityQuery_20270101       *DistributionBackendRequestSecurityQuery
	DistributionBackendRequestEventQuery_20270101          *DistributionBackendRequestEventQuery
	DistributionBackendRequestProfileMetricsQuery_20270101 *DistributionBackendRequestProfileMetricsQuery
	DistributionBackendRequestAuditQuery_20270101          *DistributionBackendRequestAuditQuery
	DistributionBackendRequestApmStatsQuery_20270101       *DistributionBackendRequestApmStatsQuery
	StyledProcessRequest_20270101                          *StyledProcessRequest
	StyledMetricsHistogramRequest_20270101                 *StyledMetricsHistogramRequest
	DistributionBackendRequestHistogram_20270101           *DistributionBackendRequestHistogram
	DistributionBackendRequestHistogram2_20270101          *DistributionBackendRequestHistogram2
	DistributionBackendRequestHistogram3_20270101          *DistributionBackendRequestHistogram3

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// DistributionBackendRequestFormula_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestFormula wrapped in DistributionBackendRequest.
func DistributionBackendRequestFormula_20270101AsDistributionBackendRequest(v *DistributionBackendRequestFormula) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestFormula_20270101: v}
}

// StyledMetricRequest_20270101AsDistributionBackendRequest is a convenience function that returns StyledMetricRequest wrapped in DistributionBackendRequest.
func StyledMetricRequest_20270101AsDistributionBackendRequest(v *StyledMetricRequest) DistributionBackendRequest {
	return DistributionBackendRequest{StyledMetricRequest_20270101: v}
}

// DistributionBackendRequestLogQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestLogQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestLogQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestLogQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestLogQuery_20270101: v}
}

// DistributionBackendRequestApmQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestApmQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestApmQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestApmQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestApmQuery_20270101: v}
}

// DistributionBackendRequestNetworkQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestNetworkQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestNetworkQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestNetworkQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestNetworkQuery_20270101: v}
}

// DistributionBackendRequestRumQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestRumQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestRumQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestRumQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestRumQuery_20270101: v}
}

// DistributionBackendRequestSecurityQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestSecurityQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestSecurityQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestSecurityQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestSecurityQuery_20270101: v}
}

// DistributionBackendRequestEventQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestEventQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestEventQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestEventQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestEventQuery_20270101: v}
}

// DistributionBackendRequestProfileMetricsQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestProfileMetricsQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestProfileMetricsQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestProfileMetricsQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestProfileMetricsQuery_20270101: v}
}

// DistributionBackendRequestAuditQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestAuditQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestAuditQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestAuditQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestAuditQuery_20270101: v}
}

// DistributionBackendRequestApmStatsQuery_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestApmStatsQuery wrapped in DistributionBackendRequest.
func DistributionBackendRequestApmStatsQuery_20270101AsDistributionBackendRequest(v *DistributionBackendRequestApmStatsQuery) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestApmStatsQuery_20270101: v}
}

// StyledProcessRequest_20270101AsDistributionBackendRequest is a convenience function that returns StyledProcessRequest wrapped in DistributionBackendRequest.
func StyledProcessRequest_20270101AsDistributionBackendRequest(v *StyledProcessRequest) DistributionBackendRequest {
	return DistributionBackendRequest{StyledProcessRequest_20270101: v}
}

// StyledMetricsHistogramRequest_20270101AsDistributionBackendRequest is a convenience function that returns StyledMetricsHistogramRequest wrapped in DistributionBackendRequest.
func StyledMetricsHistogramRequest_20270101AsDistributionBackendRequest(v *StyledMetricsHistogramRequest) DistributionBackendRequest {
	return DistributionBackendRequest{StyledMetricsHistogramRequest_20270101: v}
}

// DistributionBackendRequestHistogram_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestHistogram wrapped in DistributionBackendRequest.
func DistributionBackendRequestHistogram_20270101AsDistributionBackendRequest(v *DistributionBackendRequestHistogram) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestHistogram_20270101: v}
}

// DistributionBackendRequestHistogram2_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestHistogram2 wrapped in DistributionBackendRequest.
func DistributionBackendRequestHistogram2_20270101AsDistributionBackendRequest(v *DistributionBackendRequestHistogram2) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestHistogram2_20270101: v}
}

// DistributionBackendRequestHistogram3_20270101AsDistributionBackendRequest is a convenience function that returns DistributionBackendRequestHistogram3 wrapped in DistributionBackendRequest.
func DistributionBackendRequestHistogram3_20270101AsDistributionBackendRequest(v *DistributionBackendRequestHistogram3) DistributionBackendRequest {
	return DistributionBackendRequest{DistributionBackendRequestHistogram3_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *DistributionBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into DistributionBackendRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestFormula_20270101)
	if err == nil {
		if obj.DistributionBackendRequestFormula_20270101 != nil && obj.DistributionBackendRequestFormula_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestFormula_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestFormula_20270101)
			if string(jsonDistributionBackendRequestFormula_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestFormula_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestFormula_20270101 = nil
	}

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

	// try to unmarshal data into DistributionBackendRequestLogQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestLogQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestLogQuery_20270101 != nil && obj.DistributionBackendRequestLogQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestLogQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestLogQuery_20270101)
			if string(jsonDistributionBackendRequestLogQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestLogQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestLogQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestLogQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestApmQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestApmQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestApmQuery_20270101 != nil && obj.DistributionBackendRequestApmQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestApmQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestApmQuery_20270101)
			if string(jsonDistributionBackendRequestApmQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestApmQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestApmQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestApmQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestNetworkQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestNetworkQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestNetworkQuery_20270101 != nil && obj.DistributionBackendRequestNetworkQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestNetworkQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestNetworkQuery_20270101)
			if string(jsonDistributionBackendRequestNetworkQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestNetworkQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestNetworkQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestNetworkQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestRumQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestRumQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestRumQuery_20270101 != nil && obj.DistributionBackendRequestRumQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestRumQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestRumQuery_20270101)
			if string(jsonDistributionBackendRequestRumQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestRumQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestRumQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestRumQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestSecurityQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestSecurityQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestSecurityQuery_20270101 != nil && obj.DistributionBackendRequestSecurityQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestSecurityQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestSecurityQuery_20270101)
			if string(jsonDistributionBackendRequestSecurityQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestSecurityQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestSecurityQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestSecurityQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestEventQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestEventQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestEventQuery_20270101 != nil && obj.DistributionBackendRequestEventQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestEventQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestEventQuery_20270101)
			if string(jsonDistributionBackendRequestEventQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestEventQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestEventQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestEventQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestProfileMetricsQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestProfileMetricsQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestProfileMetricsQuery_20270101 != nil && obj.DistributionBackendRequestProfileMetricsQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestProfileMetricsQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestProfileMetricsQuery_20270101)
			if string(jsonDistributionBackendRequestProfileMetricsQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestProfileMetricsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestProfileMetricsQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestProfileMetricsQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestAuditQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestAuditQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestAuditQuery_20270101 != nil && obj.DistributionBackendRequestAuditQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestAuditQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestAuditQuery_20270101)
			if string(jsonDistributionBackendRequestAuditQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestAuditQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestAuditQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestAuditQuery_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestApmStatsQuery_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestApmStatsQuery_20270101)
	if err == nil {
		if obj.DistributionBackendRequestApmStatsQuery_20270101 != nil && obj.DistributionBackendRequestApmStatsQuery_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestApmStatsQuery_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestApmStatsQuery_20270101)
			if string(jsonDistributionBackendRequestApmStatsQuery_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestApmStatsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestApmStatsQuery_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestApmStatsQuery_20270101 = nil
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

	// try to unmarshal data into DistributionBackendRequestHistogram_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestHistogram_20270101)
	if err == nil {
		if obj.DistributionBackendRequestHistogram_20270101 != nil && obj.DistributionBackendRequestHistogram_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestHistogram_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestHistogram_20270101)
			if string(jsonDistributionBackendRequestHistogram_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestHistogram_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestHistogram_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestHistogram_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestHistogram2_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestHistogram2_20270101)
	if err == nil {
		if obj.DistributionBackendRequestHistogram2_20270101 != nil && obj.DistributionBackendRequestHistogram2_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestHistogram2_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestHistogram2_20270101)
			if string(jsonDistributionBackendRequestHistogram2_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestHistogram2_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestHistogram2_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestHistogram2_20270101 = nil
	}

	// try to unmarshal data into DistributionBackendRequestHistogram3_20270101
	err = datadog.Unmarshal(data, &obj.DistributionBackendRequestHistogram3_20270101)
	if err == nil {
		if obj.DistributionBackendRequestHistogram3_20270101 != nil && obj.DistributionBackendRequestHistogram3_20270101.UnparsedObject == nil {
			jsonDistributionBackendRequestHistogram3_20270101, _ := datadog.Marshal(obj.DistributionBackendRequestHistogram3_20270101)
			if string(jsonDistributionBackendRequestHistogram3_20270101) == "{}" { // empty struct
				obj.DistributionBackendRequestHistogram3_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.DistributionBackendRequestHistogram3_20270101 = nil
		}
	} else {
		obj.DistributionBackendRequestHistogram3_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.DistributionBackendRequestFormula_20270101 = nil
		obj.StyledMetricRequest_20270101 = nil
		obj.DistributionBackendRequestLogQuery_20270101 = nil
		obj.DistributionBackendRequestApmQuery_20270101 = nil
		obj.DistributionBackendRequestNetworkQuery_20270101 = nil
		obj.DistributionBackendRequestRumQuery_20270101 = nil
		obj.DistributionBackendRequestSecurityQuery_20270101 = nil
		obj.DistributionBackendRequestEventQuery_20270101 = nil
		obj.DistributionBackendRequestProfileMetricsQuery_20270101 = nil
		obj.DistributionBackendRequestAuditQuery_20270101 = nil
		obj.DistributionBackendRequestApmStatsQuery_20270101 = nil
		obj.StyledProcessRequest_20270101 = nil
		obj.StyledMetricsHistogramRequest_20270101 = nil
		obj.DistributionBackendRequestHistogram_20270101 = nil
		obj.DistributionBackendRequestHistogram2_20270101 = nil
		obj.DistributionBackendRequestHistogram3_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj DistributionBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.DistributionBackendRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestFormula_20270101)
	}

	if obj.StyledMetricRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledMetricRequest_20270101)
	}

	if obj.DistributionBackendRequestLogQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestLogQuery_20270101)
	}

	if obj.DistributionBackendRequestApmQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestApmQuery_20270101)
	}

	if obj.DistributionBackendRequestNetworkQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestNetworkQuery_20270101)
	}

	if obj.DistributionBackendRequestRumQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestRumQuery_20270101)
	}

	if obj.DistributionBackendRequestSecurityQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestSecurityQuery_20270101)
	}

	if obj.DistributionBackendRequestEventQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestEventQuery_20270101)
	}

	if obj.DistributionBackendRequestProfileMetricsQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestProfileMetricsQuery_20270101)
	}

	if obj.DistributionBackendRequestAuditQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestAuditQuery_20270101)
	}

	if obj.DistributionBackendRequestApmStatsQuery_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestApmStatsQuery_20270101)
	}

	if obj.StyledProcessRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledProcessRequest_20270101)
	}

	if obj.StyledMetricsHistogramRequest_20270101 != nil {
		return datadog.Marshal(&obj.StyledMetricsHistogramRequest_20270101)
	}

	if obj.DistributionBackendRequestHistogram_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestHistogram_20270101)
	}

	if obj.DistributionBackendRequestHistogram2_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestHistogram2_20270101)
	}

	if obj.DistributionBackendRequestHistogram3_20270101 != nil {
		return datadog.Marshal(&obj.DistributionBackendRequestHistogram3_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *DistributionBackendRequest) GetActualInstance() interface{} {
	if obj.DistributionBackendRequestFormula_20270101 != nil {
		return obj.DistributionBackendRequestFormula_20270101
	}

	if obj.StyledMetricRequest_20270101 != nil {
		return obj.StyledMetricRequest_20270101
	}

	if obj.DistributionBackendRequestLogQuery_20270101 != nil {
		return obj.DistributionBackendRequestLogQuery_20270101
	}

	if obj.DistributionBackendRequestApmQuery_20270101 != nil {
		return obj.DistributionBackendRequestApmQuery_20270101
	}

	if obj.DistributionBackendRequestNetworkQuery_20270101 != nil {
		return obj.DistributionBackendRequestNetworkQuery_20270101
	}

	if obj.DistributionBackendRequestRumQuery_20270101 != nil {
		return obj.DistributionBackendRequestRumQuery_20270101
	}

	if obj.DistributionBackendRequestSecurityQuery_20270101 != nil {
		return obj.DistributionBackendRequestSecurityQuery_20270101
	}

	if obj.DistributionBackendRequestEventQuery_20270101 != nil {
		return obj.DistributionBackendRequestEventQuery_20270101
	}

	if obj.DistributionBackendRequestProfileMetricsQuery_20270101 != nil {
		return obj.DistributionBackendRequestProfileMetricsQuery_20270101
	}

	if obj.DistributionBackendRequestAuditQuery_20270101 != nil {
		return obj.DistributionBackendRequestAuditQuery_20270101
	}

	if obj.DistributionBackendRequestApmStatsQuery_20270101 != nil {
		return obj.DistributionBackendRequestApmStatsQuery_20270101
	}

	if obj.StyledProcessRequest_20270101 != nil {
		return obj.StyledProcessRequest_20270101
	}

	if obj.StyledMetricsHistogramRequest_20270101 != nil {
		return obj.StyledMetricsHistogramRequest_20270101
	}

	if obj.DistributionBackendRequestHistogram_20270101 != nil {
		return obj.DistributionBackendRequestHistogram_20270101
	}

	if obj.DistributionBackendRequestHistogram2_20270101 != nil {
		return obj.DistributionBackendRequestHistogram2_20270101
	}

	if obj.DistributionBackendRequestHistogram3_20270101 != nil {
		return obj.DistributionBackendRequestHistogram3_20270101
	}

	// all schemas are nil
	return nil
}
