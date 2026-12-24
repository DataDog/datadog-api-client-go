// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// QueryValueBackendRequest - Query Value Backend Request.
type QueryValueBackendRequest struct {
	QueryValueBackendRequestFormula_20270101             *QueryValueBackendRequestFormula
	QueryValueBackendRequestQ_20270101                   *QueryValueBackendRequestQ
	QueryValueBackendRequestLogQuery_20270101            *QueryValueBackendRequestLogQuery
	QueryValueBackendRequestApmQuery_20270101            *QueryValueBackendRequestApmQuery
	QueryValueBackendRequestNetworkQuery_20270101        *QueryValueBackendRequestNetworkQuery
	QueryValueBackendRequestRumQuery_20270101            *QueryValueBackendRequestRumQuery
	QueryValueBackendRequestSecurityQuery_20270101       *QueryValueBackendRequestSecurityQuery
	QueryValueBackendRequestEventQuery_20270101          *QueryValueBackendRequestEventQuery
	QueryValueBackendRequestProfileMetricsQuery_20270101 *QueryValueBackendRequestProfileMetricsQuery
	QueryValueBackendRequestAuditQuery_20270101          *QueryValueBackendRequestAuditQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// QueryValueBackendRequestFormula_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestFormula wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestFormula_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestFormula) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestFormula_20270101: v}
}

// QueryValueBackendRequestQ_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestQ wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestQ_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestQ) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestQ_20270101: v}
}

// QueryValueBackendRequestLogQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestLogQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestLogQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestLogQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestLogQuery_20270101: v}
}

// QueryValueBackendRequestApmQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestApmQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestApmQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestApmQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestApmQuery_20270101: v}
}

// QueryValueBackendRequestNetworkQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestNetworkQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestNetworkQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestNetworkQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestNetworkQuery_20270101: v}
}

// QueryValueBackendRequestRumQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestRumQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestRumQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestRumQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestRumQuery_20270101: v}
}

// QueryValueBackendRequestSecurityQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestSecurityQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestSecurityQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestSecurityQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestSecurityQuery_20270101: v}
}

// QueryValueBackendRequestEventQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestEventQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestEventQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestEventQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestEventQuery_20270101: v}
}

// QueryValueBackendRequestProfileMetricsQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestProfileMetricsQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestProfileMetricsQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestProfileMetricsQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestProfileMetricsQuery_20270101: v}
}

// QueryValueBackendRequestAuditQuery_20270101AsQueryValueBackendRequest is a convenience function that returns QueryValueBackendRequestAuditQuery wrapped in QueryValueBackendRequest.
func QueryValueBackendRequestAuditQuery_20270101AsQueryValueBackendRequest(v *QueryValueBackendRequestAuditQuery) QueryValueBackendRequest {
	return QueryValueBackendRequest{QueryValueBackendRequestAuditQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *QueryValueBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into QueryValueBackendRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestFormula_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestFormula_20270101 != nil && obj.QueryValueBackendRequestFormula_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestFormula_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestFormula_20270101)
			if string(jsonQueryValueBackendRequestFormula_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestFormula_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestFormula_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestQ_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestQ_20270101 != nil && obj.QueryValueBackendRequestQ_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestQ_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestQ_20270101)
			if string(jsonQueryValueBackendRequestQ_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestQ_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestQ_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestLogQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestLogQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestLogQuery_20270101 != nil && obj.QueryValueBackendRequestLogQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestLogQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestLogQuery_20270101)
			if string(jsonQueryValueBackendRequestLogQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestLogQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestLogQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestLogQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestApmQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestApmQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestApmQuery_20270101 != nil && obj.QueryValueBackendRequestApmQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestApmQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestApmQuery_20270101)
			if string(jsonQueryValueBackendRequestApmQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestApmQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestApmQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestApmQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestNetworkQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestNetworkQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestNetworkQuery_20270101 != nil && obj.QueryValueBackendRequestNetworkQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestNetworkQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestNetworkQuery_20270101)
			if string(jsonQueryValueBackendRequestNetworkQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestNetworkQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestNetworkQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestNetworkQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestRumQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestRumQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestRumQuery_20270101 != nil && obj.QueryValueBackendRequestRumQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestRumQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestRumQuery_20270101)
			if string(jsonQueryValueBackendRequestRumQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestRumQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestRumQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestRumQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestSecurityQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestSecurityQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestSecurityQuery_20270101 != nil && obj.QueryValueBackendRequestSecurityQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestSecurityQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestSecurityQuery_20270101)
			if string(jsonQueryValueBackendRequestSecurityQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestSecurityQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestSecurityQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestSecurityQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestEventQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestEventQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestEventQuery_20270101 != nil && obj.QueryValueBackendRequestEventQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestEventQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestEventQuery_20270101)
			if string(jsonQueryValueBackendRequestEventQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestEventQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestEventQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestEventQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestProfileMetricsQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestProfileMetricsQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestProfileMetricsQuery_20270101 != nil && obj.QueryValueBackendRequestProfileMetricsQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestProfileMetricsQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestProfileMetricsQuery_20270101)
			if string(jsonQueryValueBackendRequestProfileMetricsQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestProfileMetricsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestProfileMetricsQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestProfileMetricsQuery_20270101 = nil
	}

	// try to unmarshal data into QueryValueBackendRequestAuditQuery_20270101
	err = datadog.Unmarshal(data, &obj.QueryValueBackendRequestAuditQuery_20270101)
	if err == nil {
		if obj.QueryValueBackendRequestAuditQuery_20270101 != nil && obj.QueryValueBackendRequestAuditQuery_20270101.UnparsedObject == nil {
			jsonQueryValueBackendRequestAuditQuery_20270101, _ := datadog.Marshal(obj.QueryValueBackendRequestAuditQuery_20270101)
			if string(jsonQueryValueBackendRequestAuditQuery_20270101) == "{}" { // empty struct
				obj.QueryValueBackendRequestAuditQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.QueryValueBackendRequestAuditQuery_20270101 = nil
		}
	} else {
		obj.QueryValueBackendRequestAuditQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.QueryValueBackendRequestFormula_20270101 = nil
		obj.QueryValueBackendRequestQ_20270101 = nil
		obj.QueryValueBackendRequestLogQuery_20270101 = nil
		obj.QueryValueBackendRequestApmQuery_20270101 = nil
		obj.QueryValueBackendRequestNetworkQuery_20270101 = nil
		obj.QueryValueBackendRequestRumQuery_20270101 = nil
		obj.QueryValueBackendRequestSecurityQuery_20270101 = nil
		obj.QueryValueBackendRequestEventQuery_20270101 = nil
		obj.QueryValueBackendRequestProfileMetricsQuery_20270101 = nil
		obj.QueryValueBackendRequestAuditQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj QueryValueBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.QueryValueBackendRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestFormula_20270101)
	}

	if obj.QueryValueBackendRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestQ_20270101)
	}

	if obj.QueryValueBackendRequestLogQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestLogQuery_20270101)
	}

	if obj.QueryValueBackendRequestApmQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestApmQuery_20270101)
	}

	if obj.QueryValueBackendRequestNetworkQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestNetworkQuery_20270101)
	}

	if obj.QueryValueBackendRequestRumQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestRumQuery_20270101)
	}

	if obj.QueryValueBackendRequestSecurityQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestSecurityQuery_20270101)
	}

	if obj.QueryValueBackendRequestEventQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestEventQuery_20270101)
	}

	if obj.QueryValueBackendRequestProfileMetricsQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestProfileMetricsQuery_20270101)
	}

	if obj.QueryValueBackendRequestAuditQuery_20270101 != nil {
		return datadog.Marshal(&obj.QueryValueBackendRequestAuditQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *QueryValueBackendRequest) GetActualInstance() interface{} {
	if obj.QueryValueBackendRequestFormula_20270101 != nil {
		return obj.QueryValueBackendRequestFormula_20270101
	}

	if obj.QueryValueBackendRequestQ_20270101 != nil {
		return obj.QueryValueBackendRequestQ_20270101
	}

	if obj.QueryValueBackendRequestLogQuery_20270101 != nil {
		return obj.QueryValueBackendRequestLogQuery_20270101
	}

	if obj.QueryValueBackendRequestApmQuery_20270101 != nil {
		return obj.QueryValueBackendRequestApmQuery_20270101
	}

	if obj.QueryValueBackendRequestNetworkQuery_20270101 != nil {
		return obj.QueryValueBackendRequestNetworkQuery_20270101
	}

	if obj.QueryValueBackendRequestRumQuery_20270101 != nil {
		return obj.QueryValueBackendRequestRumQuery_20270101
	}

	if obj.QueryValueBackendRequestSecurityQuery_20270101 != nil {
		return obj.QueryValueBackendRequestSecurityQuery_20270101
	}

	if obj.QueryValueBackendRequestEventQuery_20270101 != nil {
		return obj.QueryValueBackendRequestEventQuery_20270101
	}

	if obj.QueryValueBackendRequestProfileMetricsQuery_20270101 != nil {
		return obj.QueryValueBackendRequestProfileMetricsQuery_20270101
	}

	if obj.QueryValueBackendRequestAuditQuery_20270101 != nil {
		return obj.QueryValueBackendRequestAuditQuery_20270101
	}

	// all schemas are nil
	return nil
}
