// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// GeomapBackendRegionsRequest - The backend does not allow `text_formats` on regions requests.
type GeomapBackendRegionsRequest struct {
	GeomapBackendRegionsRequestFormula_20270101             *GeomapBackendRegionsRequestFormula
	GeomapBackendRegionsRequestQ_20270101                   *GeomapBackendRegionsRequestQ
	GeomapBackendRegionsRequestLogQuery_20270101            *GeomapBackendRegionsRequestLogQuery
	GeomapBackendRegionsRequestApmQuery_20270101            *GeomapBackendRegionsRequestApmQuery
	GeomapBackendRegionsRequestNetworkQuery_20270101        *GeomapBackendRegionsRequestNetworkQuery
	GeomapBackendRegionsRequestRumQuery_20270101            *GeomapBackendRegionsRequestRumQuery
	GeomapBackendRegionsRequestSecurityQuery_20270101       *GeomapBackendRegionsRequestSecurityQuery
	GeomapBackendRegionsRequestEventQuery_20270101          *GeomapBackendRegionsRequestEventQuery
	GeomapBackendRegionsRequestProfileMetricsQuery_20270101 *GeomapBackendRegionsRequestProfileMetricsQuery
	GeomapBackendRegionsRequestAuditQuery_20270101          *GeomapBackendRegionsRequestAuditQuery

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// GeomapBackendRegionsRequestFormula_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestFormula wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestFormula_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestFormula) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestFormula_20270101: v}
}

// GeomapBackendRegionsRequestQ_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestQ wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestQ_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestQ) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestQ_20270101: v}
}

// GeomapBackendRegionsRequestLogQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestLogQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestLogQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestLogQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestLogQuery_20270101: v}
}

// GeomapBackendRegionsRequestApmQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestApmQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestApmQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestApmQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestApmQuery_20270101: v}
}

// GeomapBackendRegionsRequestNetworkQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestNetworkQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestNetworkQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestNetworkQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestNetworkQuery_20270101: v}
}

// GeomapBackendRegionsRequestRumQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestRumQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestRumQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestRumQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestRumQuery_20270101: v}
}

// GeomapBackendRegionsRequestSecurityQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestSecurityQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestSecurityQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestSecurityQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestSecurityQuery_20270101: v}
}

// GeomapBackendRegionsRequestEventQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestEventQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestEventQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestEventQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestEventQuery_20270101: v}
}

// GeomapBackendRegionsRequestProfileMetricsQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestProfileMetricsQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestProfileMetricsQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestProfileMetricsQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestProfileMetricsQuery_20270101: v}
}

// GeomapBackendRegionsRequestAuditQuery_20270101AsGeomapBackendRegionsRequest is a convenience function that returns GeomapBackendRegionsRequestAuditQuery wrapped in GeomapBackendRegionsRequest.
func GeomapBackendRegionsRequestAuditQuery_20270101AsGeomapBackendRegionsRequest(v *GeomapBackendRegionsRequestAuditQuery) GeomapBackendRegionsRequest {
	return GeomapBackendRegionsRequest{GeomapBackendRegionsRequestAuditQuery_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *GeomapBackendRegionsRequest) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into GeomapBackendRegionsRequestFormula_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestFormula_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestFormula_20270101 != nil && obj.GeomapBackendRegionsRequestFormula_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestFormula_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestFormula_20270101)
			if string(jsonGeomapBackendRegionsRequestFormula_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestFormula_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestFormula_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestFormula_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestQ_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestQ_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestQ_20270101 != nil && obj.GeomapBackendRegionsRequestQ_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestQ_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestQ_20270101)
			if string(jsonGeomapBackendRegionsRequestQ_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestQ_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestQ_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestQ_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestLogQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestLogQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestLogQuery_20270101 != nil && obj.GeomapBackendRegionsRequestLogQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestLogQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestLogQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestLogQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestLogQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestLogQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestLogQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestApmQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestApmQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestApmQuery_20270101 != nil && obj.GeomapBackendRegionsRequestApmQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestApmQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestApmQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestApmQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestApmQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestApmQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestApmQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestNetworkQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestNetworkQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestNetworkQuery_20270101 != nil && obj.GeomapBackendRegionsRequestNetworkQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestNetworkQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestNetworkQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestNetworkQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestNetworkQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestNetworkQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestNetworkQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestRumQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestRumQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestRumQuery_20270101 != nil && obj.GeomapBackendRegionsRequestRumQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestRumQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestRumQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestRumQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestRumQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestRumQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestRumQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestSecurityQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestSecurityQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestSecurityQuery_20270101 != nil && obj.GeomapBackendRegionsRequestSecurityQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestSecurityQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestSecurityQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestSecurityQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestSecurityQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestSecurityQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestSecurityQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestEventQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestEventQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestEventQuery_20270101 != nil && obj.GeomapBackendRegionsRequestEventQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestEventQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestEventQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestEventQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestEventQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestEventQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestEventQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestProfileMetricsQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 != nil && obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestProfileMetricsQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestProfileMetricsQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 = nil
	}

	// try to unmarshal data into GeomapBackendRegionsRequestAuditQuery_20270101
	err = datadog.Unmarshal(data, &obj.GeomapBackendRegionsRequestAuditQuery_20270101)
	if err == nil {
		if obj.GeomapBackendRegionsRequestAuditQuery_20270101 != nil && obj.GeomapBackendRegionsRequestAuditQuery_20270101.UnparsedObject == nil {
			jsonGeomapBackendRegionsRequestAuditQuery_20270101, _ := datadog.Marshal(obj.GeomapBackendRegionsRequestAuditQuery_20270101)
			if string(jsonGeomapBackendRegionsRequestAuditQuery_20270101) == "{}" { // empty struct
				obj.GeomapBackendRegionsRequestAuditQuery_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.GeomapBackendRegionsRequestAuditQuery_20270101 = nil
		}
	} else {
		obj.GeomapBackendRegionsRequestAuditQuery_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.GeomapBackendRegionsRequestFormula_20270101 = nil
		obj.GeomapBackendRegionsRequestQ_20270101 = nil
		obj.GeomapBackendRegionsRequestLogQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestApmQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestNetworkQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestRumQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestSecurityQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestEventQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 = nil
		obj.GeomapBackendRegionsRequestAuditQuery_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj GeomapBackendRegionsRequest) MarshalJSON() ([]byte, error) {
	if obj.GeomapBackendRegionsRequestFormula_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestFormula_20270101)
	}

	if obj.GeomapBackendRegionsRequestQ_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestQ_20270101)
	}

	if obj.GeomapBackendRegionsRequestLogQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestLogQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestApmQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestApmQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestNetworkQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestNetworkQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestRumQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestRumQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestSecurityQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestSecurityQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestEventQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestEventQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101)
	}

	if obj.GeomapBackendRegionsRequestAuditQuery_20270101 != nil {
		return datadog.Marshal(&obj.GeomapBackendRegionsRequestAuditQuery_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *GeomapBackendRegionsRequest) GetActualInstance() interface{} {
	if obj.GeomapBackendRegionsRequestFormula_20270101 != nil {
		return obj.GeomapBackendRegionsRequestFormula_20270101
	}

	if obj.GeomapBackendRegionsRequestQ_20270101 != nil {
		return obj.GeomapBackendRegionsRequestQ_20270101
	}

	if obj.GeomapBackendRegionsRequestLogQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestLogQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestApmQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestApmQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestNetworkQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestNetworkQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestRumQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestRumQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestSecurityQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestSecurityQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestEventQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestEventQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestProfileMetricsQuery_20270101
	}

	if obj.GeomapBackendRegionsRequestAuditQuery_20270101 != nil {
		return obj.GeomapBackendRegionsRequestAuditQuery_20270101
	}

	// all schemas are nil
	return nil
}
