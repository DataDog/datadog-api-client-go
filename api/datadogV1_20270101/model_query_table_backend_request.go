// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// QueryTableBackendRequest - Query Table Backend Request.
type QueryTableBackendRequest struct {
	QueryTableBackendRequestQ_20270101                   *QueryTableBackendRequestQ
	QueryTableBackendRequestLogQuery_20270101            *QueryTableBackendRequestLogQuery
	QueryTableBackendRequestApmQuery_20270101            *QueryTableBackendRequestApmQuery
	QueryTableBackendRequestNetworkQuery_20270101        *QueryTableBackendRequestNetworkQuery
	QueryTableBackendRequestRumQuery_20270101            *QueryTableBackendRequestRumQuery
	QueryTableBackendRequestSecurityQuery_20270101       *QueryTableBackendRequestSecurityQuery
	QueryTableBackendRequestEventQuery_20270101          *QueryTableBackendRequestEventQuery
	QueryTableBackendRequestProfileMetricsQuery_20270101 *QueryTableBackendRequestProfileMetricsQuery
	QueryTableBackendRequestAuditQuery_20270101          *QueryTableBackendRequestAuditQuery
	QueryTableBackendRequestApmStatsQuery_20270101       *QueryTableBackendRequestApmStatsQuery
	QueryTableBackendRequestTableFormula_20270101        *QueryTableBackendRequestTableFormula

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// QueryTableBackendRequestQ_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestQ wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestQ_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestQ) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestQ_20270101: v}
}

// QueryTableBackendRequestLogQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestLogQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestLogQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestLogQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestLogQuery_20270101: v}
}

// QueryTableBackendRequestApmQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestApmQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestApmQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestApmQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestApmQuery_20270101: v}
}

// QueryTableBackendRequestNetworkQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestNetworkQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestNetworkQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestNetworkQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestNetworkQuery_20270101: v}
}

// QueryTableBackendRequestRumQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestRumQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestRumQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestRumQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestRumQuery_20270101: v}
}

// QueryTableBackendRequestSecurityQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestSecurityQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestSecurityQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestSecurityQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestSecurityQuery_20270101: v}
}

// QueryTableBackendRequestEventQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestEventQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestEventQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestEventQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestEventQuery_20270101: v}
}

// QueryTableBackendRequestProfileMetricsQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestProfileMetricsQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestProfileMetricsQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestProfileMetricsQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestProfileMetricsQuery_20270101: v}
}

// QueryTableBackendRequestAuditQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestAuditQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestAuditQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestAuditQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestAuditQuery_20270101: v}
}

// QueryTableBackendRequestApmStatsQuery_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestApmStatsQuery wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestApmStatsQuery_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestApmStatsQuery) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestApmStatsQuery_20270101: v}
}

// QueryTableBackendRequestTableFormula_20270101AsQueryTableBackendRequest is a convenience function that returns QueryTableBackendRequestTableFormula wrapped in QueryTableBackendRequest.
func QueryTableBackendRequestTableFormula_20270101AsQueryTableBackendRequest(v *QueryTableBackendRequestTableFormula) QueryTableBackendRequest {
	return QueryTableBackendRequest{QueryTableBackendRequestTableFormula_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *QueryTableBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into QueryTableBackendRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestQ_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestQ_20270101 != nil && obj.QueryTableBackendRequestQ_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestQ_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestQ_20270101)
			if string(jsonQueryTableBackendRequestQ_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestQ_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestQ_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestLogQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestLogQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestLogQuery_20270101 != nil && obj.QueryTableBackendRequestLogQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestLogQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestLogQuery_20270101)
			if string(jsonQueryTableBackendRequestLogQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestLogQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestLogQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestLogQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestApmQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestApmQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestApmQuery_20270101 != nil && obj.QueryTableBackendRequestApmQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestApmQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestApmQuery_20270101)
			if string(jsonQueryTableBackendRequestApmQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestApmQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestApmQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestApmQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestNetworkQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestNetworkQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestNetworkQuery_20270101 != nil && obj.QueryTableBackendRequestNetworkQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestNetworkQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestNetworkQuery_20270101)
			if string(jsonQueryTableBackendRequestNetworkQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestNetworkQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestNetworkQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestNetworkQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestRumQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestRumQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestRumQuery_20270101 != nil && obj.QueryTableBackendRequestRumQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestRumQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestRumQuery_20270101)
			if string(jsonQueryTableBackendRequestRumQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestRumQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestRumQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestRumQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestSecurityQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestSecurityQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestSecurityQuery_20270101 != nil && obj.QueryTableBackendRequestSecurityQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestSecurityQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestSecurityQuery_20270101)
			if string(jsonQueryTableBackendRequestSecurityQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestSecurityQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestSecurityQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestSecurityQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestEventQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestEventQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestEventQuery_20270101 != nil && obj.QueryTableBackendRequestEventQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestEventQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestEventQuery_20270101)
			if string(jsonQueryTableBackendRequestEventQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestEventQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestEventQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestEventQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestProfileMetricsQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestProfileMetricsQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestProfileMetricsQuery_20270101 != nil && obj.QueryTableBackendRequestProfileMetricsQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestProfileMetricsQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestProfileMetricsQuery_20270101)
			if string(jsonQueryTableBackendRequestProfileMetricsQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestProfileMetricsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestProfileMetricsQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestProfileMetricsQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestAuditQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestAuditQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestAuditQuery_20270101 != nil && obj.QueryTableBackendRequestAuditQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestAuditQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestAuditQuery_20270101)
			if string(jsonQueryTableBackendRequestAuditQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestAuditQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestAuditQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestAuditQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestApmStatsQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestApmStatsQuery_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestApmStatsQuery_20270101 != nil && obj.QueryTableBackendRequestApmStatsQuery_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestApmStatsQuery_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestApmStatsQuery_20270101)
			if string(jsonQueryTableBackendRequestApmStatsQuery_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestApmStatsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestApmStatsQuery_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestApmStatsQuery_20270101 = nil
	}

	// try to unmarshal data into QueryTableBackendRequestTableFormula_20270101
	err = datadog.Unmarshal(data, &obj.QueryTableBackendRequestTableFormula_20270101)
	if err == nil {
		if obj.QueryTableBackendRequestTableFormula_20270101 != nil && obj.QueryTableBackendRequestTableFormula_20270101.UnparsedObject == nil {
			jsonQueryTableBackendRequestTableFormula_20270101, _ := datadog.Marshal(obj.QueryTableBackendRequestTableFormula_20270101)
			if string(jsonQueryTableBackendRequestTableFormula_20270101) == "{}" { // empty struct
				obj.QueryTableBackendRequestTableFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryTableBackendRequestTableFormula_20270101 = nil
		}
	} else {
		obj.QueryTableBackendRequestTableFormula_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.QueryTableBackendRequestQ_20270101 = nil
		obj.QueryTableBackendRequestLogQuery_20270101 = nil
		obj.QueryTableBackendRequestApmQuery_20270101 = nil
		obj.QueryTableBackendRequestNetworkQuery_20270101 = nil
		obj.QueryTableBackendRequestRumQuery_20270101 = nil
		obj.QueryTableBackendRequestSecurityQuery_20270101 = nil
		obj.QueryTableBackendRequestEventQuery_20270101 = nil
		obj.QueryTableBackendRequestProfileMetricsQuery_20270101 = nil
		obj.QueryTableBackendRequestAuditQuery_20270101 = nil
		obj.QueryTableBackendRequestApmStatsQuery_20270101 = nil
		obj.QueryTableBackendRequestTableFormula_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj QueryTableBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.QueryTableBackendRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestQ_20270101)
	}

	if obj.QueryTableBackendRequestLogQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestLogQuery_20270101)
	}

	if obj.QueryTableBackendRequestApmQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestApmQuery_20270101)
	}

	if obj.QueryTableBackendRequestNetworkQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestNetworkQuery_20270101)
	}

	if obj.QueryTableBackendRequestRumQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestRumQuery_20270101)
	}

	if obj.QueryTableBackendRequestSecurityQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestSecurityQuery_20270101)
	}

	if obj.QueryTableBackendRequestEventQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestEventQuery_20270101)
	}

	if obj.QueryTableBackendRequestProfileMetricsQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestProfileMetricsQuery_20270101)
	}

	if obj.QueryTableBackendRequestAuditQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestAuditQuery_20270101)
	}

	if obj.QueryTableBackendRequestApmStatsQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestApmStatsQuery_20270101)
	}

	if obj.QueryTableBackendRequestTableFormula_20270101 != nil {
		return datadog.Marshal(&obj.QueryTableBackendRequestTableFormula_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *QueryTableBackendRequest) GetActualInstance() interface{} {
	if obj.QueryTableBackendRequestQ_20270101 != nil {
		return obj.QueryTableBackendRequestQ_20270101
	}

	if obj.QueryTableBackendRequestLogQuery_20270101 != nil {
		return obj.QueryTableBackendRequestLogQuery_20270101
	}

	if obj.QueryTableBackendRequestApmQuery_20270101 != nil {
		return obj.QueryTableBackendRequestApmQuery_20270101
	}

	if obj.QueryTableBackendRequestNetworkQuery_20270101 != nil {
		return obj.QueryTableBackendRequestNetworkQuery_20270101
	}

	if obj.QueryTableBackendRequestRumQuery_20270101 != nil {
		return obj.QueryTableBackendRequestRumQuery_20270101
	}

	if obj.QueryTableBackendRequestSecurityQuery_20270101 != nil {
		return obj.QueryTableBackendRequestSecurityQuery_20270101
	}

	if obj.QueryTableBackendRequestEventQuery_20270101 != nil {
		return obj.QueryTableBackendRequestEventQuery_20270101
	}

	if obj.QueryTableBackendRequestProfileMetricsQuery_20270101 != nil {
		return obj.QueryTableBackendRequestProfileMetricsQuery_20270101
	}

	if obj.QueryTableBackendRequestAuditQuery_20270101 != nil {
		return obj.QueryTableBackendRequestAuditQuery_20270101
	}

	if obj.QueryTableBackendRequestApmStatsQuery_20270101 != nil {
		return obj.QueryTableBackendRequestApmStatsQuery_20270101
	}

	if obj.QueryTableBackendRequestTableFormula_20270101 != nil {
		return obj.QueryTableBackendRequestTableFormula_20270101
	}

	// all schemas are nil
	return nil
}
