// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ToplistBackendRequest - Toplist Backend Request.
type ToplistBackendRequest struct {
	FormattedScalarFormulaRequest_20270101            *FormattedScalarFormulaRequest
	ToplistBackendRequestQ_20270101                   *ToplistBackendRequestQ
	ToplistBackendRequestLogQuery_20270101            *ToplistBackendRequestLogQuery
	ToplistBackendRequestApmQuery_20270101            *ToplistBackendRequestApmQuery
	ToplistBackendRequestNetworkQuery_20270101        *ToplistBackendRequestNetworkQuery
	ToplistBackendRequestRumQuery_20270101            *ToplistBackendRequestRumQuery
	ToplistBackendRequestSecurityQuery_20270101       *ToplistBackendRequestSecurityQuery
	ToplistBackendRequestEventQuery_20270101          *ToplistBackendRequestEventQuery
	ToplistBackendRequestProfileMetricsQuery_20270101 *ToplistBackendRequestProfileMetricsQuery
	ToplistBackendRequestAuditQuery_20270101          *ToplistBackendRequestAuditQuery
	ToplistBackendRequestProcessQuery_20270101        *ToplistBackendRequestProcessQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FormattedScalarFormulaRequest_20270101AsToplistBackendRequest is a convenience function that returns FormattedScalarFormulaRequest wrapped in ToplistBackendRequest.
func FormattedScalarFormulaRequest_20270101AsToplistBackendRequest(v *FormattedScalarFormulaRequest) ToplistBackendRequest {
	return ToplistBackendRequest{FormattedScalarFormulaRequest_20270101: v}
}

// ToplistBackendRequestQ_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestQ wrapped in ToplistBackendRequest.
func ToplistBackendRequestQ_20270101AsToplistBackendRequest(v *ToplistBackendRequestQ) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestQ_20270101: v}
}

// ToplistBackendRequestLogQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestLogQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestLogQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestLogQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestLogQuery_20270101: v}
}

// ToplistBackendRequestApmQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestApmQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestApmQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestApmQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestApmQuery_20270101: v}
}

// ToplistBackendRequestNetworkQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestNetworkQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestNetworkQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestNetworkQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestNetworkQuery_20270101: v}
}

// ToplistBackendRequestRumQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestRumQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestRumQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestRumQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestRumQuery_20270101: v}
}

// ToplistBackendRequestSecurityQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestSecurityQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestSecurityQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestSecurityQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestSecurityQuery_20270101: v}
}

// ToplistBackendRequestEventQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestEventQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestEventQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestEventQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestEventQuery_20270101: v}
}

// ToplistBackendRequestProfileMetricsQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestProfileMetricsQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestProfileMetricsQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestProfileMetricsQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestProfileMetricsQuery_20270101: v}
}

// ToplistBackendRequestAuditQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestAuditQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestAuditQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestAuditQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestAuditQuery_20270101: v}
}

// ToplistBackendRequestProcessQuery_20270101AsToplistBackendRequest is a convenience function that returns ToplistBackendRequestProcessQuery wrapped in ToplistBackendRequest.
func ToplistBackendRequestProcessQuery_20270101AsToplistBackendRequest(v *ToplistBackendRequestProcessQuery) ToplistBackendRequest {
	return ToplistBackendRequest{ToplistBackendRequestProcessQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ToplistBackendRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FormattedScalarFormulaRequest_20270101
	err = datadog.Unmarshal(data, &obj.FormattedScalarFormulaRequest_20270101)
	if err == nil {
		if obj.FormattedScalarFormulaRequest_20270101 != nil && obj.FormattedScalarFormulaRequest_20270101.UnparsedObject == nil {
			jsonFormattedScalarFormulaRequest_20270101, _ := datadog.Marshal(obj.FormattedScalarFormulaRequest_20270101)
			if string(jsonFormattedScalarFormulaRequest_20270101) == "{}" { // empty struct
				obj.FormattedScalarFormulaRequest_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.FormattedScalarFormulaRequest_20270101 = nil
		}
	} else {
		obj.FormattedScalarFormulaRequest_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestQ_20270101)
	if err == nil {
		if obj.ToplistBackendRequestQ_20270101 != nil && obj.ToplistBackendRequestQ_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestQ_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestQ_20270101)
			if string(jsonToplistBackendRequestQ_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestQ_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestQ_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestLogQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestLogQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestLogQuery_20270101 != nil && obj.ToplistBackendRequestLogQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestLogQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestLogQuery_20270101)
			if string(jsonToplistBackendRequestLogQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestLogQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestLogQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestLogQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestApmQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestApmQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestApmQuery_20270101 != nil && obj.ToplistBackendRequestApmQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestApmQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestApmQuery_20270101)
			if string(jsonToplistBackendRequestApmQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestApmQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestApmQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestApmQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestNetworkQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestNetworkQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestNetworkQuery_20270101 != nil && obj.ToplistBackendRequestNetworkQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestNetworkQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestNetworkQuery_20270101)
			if string(jsonToplistBackendRequestNetworkQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestNetworkQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestNetworkQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestNetworkQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestRumQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestRumQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestRumQuery_20270101 != nil && obj.ToplistBackendRequestRumQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestRumQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestRumQuery_20270101)
			if string(jsonToplistBackendRequestRumQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestRumQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestRumQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestRumQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestSecurityQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestSecurityQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestSecurityQuery_20270101 != nil && obj.ToplistBackendRequestSecurityQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestSecurityQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestSecurityQuery_20270101)
			if string(jsonToplistBackendRequestSecurityQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestSecurityQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestSecurityQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestSecurityQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestEventQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestEventQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestEventQuery_20270101 != nil && obj.ToplistBackendRequestEventQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestEventQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestEventQuery_20270101)
			if string(jsonToplistBackendRequestEventQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestEventQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestEventQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestEventQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestProfileMetricsQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestProfileMetricsQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestProfileMetricsQuery_20270101 != nil && obj.ToplistBackendRequestProfileMetricsQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestProfileMetricsQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestProfileMetricsQuery_20270101)
			if string(jsonToplistBackendRequestProfileMetricsQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestProfileMetricsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestProfileMetricsQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestProfileMetricsQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestAuditQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestAuditQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestAuditQuery_20270101 != nil && obj.ToplistBackendRequestAuditQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestAuditQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestAuditQuery_20270101)
			if string(jsonToplistBackendRequestAuditQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestAuditQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestAuditQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestAuditQuery_20270101 = nil
	}

	// try to unmarshal data into ToplistBackendRequestProcessQuery_20270101
	err = datadog.Unmarshal(data, &obj.ToplistBackendRequestProcessQuery_20270101)
	if err == nil {
		if obj.ToplistBackendRequestProcessQuery_20270101 != nil && obj.ToplistBackendRequestProcessQuery_20270101.UnparsedObject == nil {
			jsonToplistBackendRequestProcessQuery_20270101, _ := datadog.Marshal(obj.ToplistBackendRequestProcessQuery_20270101)
			if string(jsonToplistBackendRequestProcessQuery_20270101) == "{}" { // empty struct
				obj.ToplistBackendRequestProcessQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ToplistBackendRequestProcessQuery_20270101 = nil
		}
	} else {
		obj.ToplistBackendRequestProcessQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FormattedScalarFormulaRequest_20270101 = nil
		obj.ToplistBackendRequestQ_20270101 = nil
		obj.ToplistBackendRequestLogQuery_20270101 = nil
		obj.ToplistBackendRequestApmQuery_20270101 = nil
		obj.ToplistBackendRequestNetworkQuery_20270101 = nil
		obj.ToplistBackendRequestRumQuery_20270101 = nil
		obj.ToplistBackendRequestSecurityQuery_20270101 = nil
		obj.ToplistBackendRequestEventQuery_20270101 = nil
		obj.ToplistBackendRequestProfileMetricsQuery_20270101 = nil
		obj.ToplistBackendRequestAuditQuery_20270101 = nil
		obj.ToplistBackendRequestProcessQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ToplistBackendRequest) MarshalJSON() ([]byte, error) {
	if obj.FormattedScalarFormulaRequest_20270101 != nil {
		return datadog.Marshal(&obj.FormattedScalarFormulaRequest_20270101)
	}

	if obj.ToplistBackendRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestQ_20270101)
	}

	if obj.ToplistBackendRequestLogQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestLogQuery_20270101)
	}

	if obj.ToplistBackendRequestApmQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestApmQuery_20270101)
	}

	if obj.ToplistBackendRequestNetworkQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestNetworkQuery_20270101)
	}

	if obj.ToplistBackendRequestRumQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestRumQuery_20270101)
	}

	if obj.ToplistBackendRequestSecurityQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestSecurityQuery_20270101)
	}

	if obj.ToplistBackendRequestEventQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestEventQuery_20270101)
	}

	if obj.ToplistBackendRequestProfileMetricsQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestProfileMetricsQuery_20270101)
	}

	if obj.ToplistBackendRequestAuditQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestAuditQuery_20270101)
	}

	if obj.ToplistBackendRequestProcessQuery_20270101 != nil {
		return datadog.Marshal(&obj.ToplistBackendRequestProcessQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ToplistBackendRequest) GetActualInstance() interface{} {
	if obj.FormattedScalarFormulaRequest_20270101 != nil {
		return obj.FormattedScalarFormulaRequest_20270101
	}

	if obj.ToplistBackendRequestQ_20270101 != nil {
		return obj.ToplistBackendRequestQ_20270101
	}

	if obj.ToplistBackendRequestLogQuery_20270101 != nil {
		return obj.ToplistBackendRequestLogQuery_20270101
	}

	if obj.ToplistBackendRequestApmQuery_20270101 != nil {
		return obj.ToplistBackendRequestApmQuery_20270101
	}

	if obj.ToplistBackendRequestNetworkQuery_20270101 != nil {
		return obj.ToplistBackendRequestNetworkQuery_20270101
	}

	if obj.ToplistBackendRequestRumQuery_20270101 != nil {
		return obj.ToplistBackendRequestRumQuery_20270101
	}

	if obj.ToplistBackendRequestSecurityQuery_20270101 != nil {
		return obj.ToplistBackendRequestSecurityQuery_20270101
	}

	if obj.ToplistBackendRequestEventQuery_20270101 != nil {
		return obj.ToplistBackendRequestEventQuery_20270101
	}

	if obj.ToplistBackendRequestProfileMetricsQuery_20270101 != nil {
		return obj.ToplistBackendRequestProfileMetricsQuery_20270101
	}

	if obj.ToplistBackendRequestAuditQuery_20270101 != nil {
		return obj.ToplistBackendRequestAuditQuery_20270101
	}

	if obj.ToplistBackendRequestProcessQuery_20270101 != nil {
		return obj.ToplistBackendRequestProcessQuery_20270101
	}

	// all schemas are nil
	return nil
}
