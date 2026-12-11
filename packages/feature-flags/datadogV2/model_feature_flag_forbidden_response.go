// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FeatureFlagForbiddenResponse - A permission error. A request that fails the route permission check returns error messages. A request that fails a feature flag permission check in the service returns JSON:API error objects.
type FeatureFlagForbiddenResponse struct {
	FeatureFlagAPIErrorResponse     *FeatureFlagAPIErrorResponse
	FeatureFlagJSONAPIErrorResponse *FeatureFlagJSONAPIErrorResponse

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FeatureFlagAPIErrorResponseAsFeatureFlagForbiddenResponse is a convenience function that returns FeatureFlagAPIErrorResponse wrapped in FeatureFlagForbiddenResponse.
func FeatureFlagAPIErrorResponseAsFeatureFlagForbiddenResponse(v *FeatureFlagAPIErrorResponse) FeatureFlagForbiddenResponse {
	return FeatureFlagForbiddenResponse{FeatureFlagAPIErrorResponse: v}
}

// FeatureFlagJSONAPIErrorResponseAsFeatureFlagForbiddenResponse is a convenience function that returns FeatureFlagJSONAPIErrorResponse wrapped in FeatureFlagForbiddenResponse.
func FeatureFlagJSONAPIErrorResponseAsFeatureFlagForbiddenResponse(v *FeatureFlagJSONAPIErrorResponse) FeatureFlagForbiddenResponse {
	return FeatureFlagForbiddenResponse{FeatureFlagJSONAPIErrorResponse: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FeatureFlagForbiddenResponse) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FeatureFlagAPIErrorResponse
	err = datadog.Unmarshal(data, &obj.FeatureFlagAPIErrorResponse)
	if err == nil {
		if obj.FeatureFlagAPIErrorResponse != nil && obj.FeatureFlagAPIErrorResponse.UnparsedObject == nil {
			jsonFeatureFlagAPIErrorResponse, _ := datadog.Marshal(obj.FeatureFlagAPIErrorResponse)
			if string(jsonFeatureFlagAPIErrorResponse) == "{}" { // empty struct
				obj.FeatureFlagAPIErrorResponse = nil
			} else {
				match++
			}
		} else {
			obj.FeatureFlagAPIErrorResponse = nil
		}
	} else {
		obj.FeatureFlagAPIErrorResponse = nil
	}

	// try to unmarshal data into FeatureFlagJSONAPIErrorResponse
	err = datadog.Unmarshal(data, &obj.FeatureFlagJSONAPIErrorResponse)
	if err == nil {
		if obj.FeatureFlagJSONAPIErrorResponse != nil && obj.FeatureFlagJSONAPIErrorResponse.UnparsedObject == nil {
			jsonFeatureFlagJSONAPIErrorResponse, _ := datadog.Marshal(obj.FeatureFlagJSONAPIErrorResponse)
			if string(jsonFeatureFlagJSONAPIErrorResponse) == "{}" { // empty struct
				obj.FeatureFlagJSONAPIErrorResponse = nil
			} else {
				match++
			}
		} else {
			obj.FeatureFlagJSONAPIErrorResponse = nil
		}
	} else {
		obj.FeatureFlagJSONAPIErrorResponse = nil
	}

	if match > 1 {
		// more than one variant matched, so tell them apart by the items of the arrays they hold
		if obj.FeatureFlagJSONAPIErrorResponse != nil {
			allErrorsUnparsed := len(obj.FeatureFlagJSONAPIErrorResponse.Errors) > 0
			for _, item := range obj.FeatureFlagJSONAPIErrorResponse.Errors {
				if item.UnparsedObject == nil {
					allErrorsUnparsed = false
					break
				}
			}
			if allErrorsUnparsed {
				obj.FeatureFlagJSONAPIErrorResponse = nil
				match--
			}
		}
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FeatureFlagAPIErrorResponse = nil
		obj.FeatureFlagJSONAPIErrorResponse = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FeatureFlagForbiddenResponse) MarshalJSON() ([]byte, error) {
	if obj.FeatureFlagAPIErrorResponse != nil {
		return datadog.Marshal(&obj.FeatureFlagAPIErrorResponse)
	}

	if obj.FeatureFlagJSONAPIErrorResponse != nil {
		return datadog.Marshal(&obj.FeatureFlagJSONAPIErrorResponse)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FeatureFlagForbiddenResponse) GetActualInstance() interface{} {
	if obj.FeatureFlagAPIErrorResponse != nil {
		return obj.FeatureFlagAPIErrorResponse
	}

	if obj.FeatureFlagJSONAPIErrorResponse != nil {
		return obj.FeatureFlagJSONAPIErrorResponse
	}

	// all schemas are nil
	return nil
}
