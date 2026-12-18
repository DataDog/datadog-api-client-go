// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ExperimentsCreateHoldoutV2RequestDataAttributes - Attributes for creating a holdout. `uses_datadog_feature_flags` defaults to `true` when omitted.
type ExperimentsCreateHoldoutV2RequestDataAttributes struct {
	ExperimentsCreateManagedHoldoutV2RequestAttributes  *ExperimentsCreateManagedHoldoutV2RequestAttributes
	ExperimentsCreateExternalHoldoutV2RequestAttributes *ExperimentsCreateExternalHoldoutV2RequestAttributes

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ExperimentsCreateManagedHoldoutV2RequestAttributesAsExperimentsCreateHoldoutV2RequestDataAttributes is a convenience function that returns ExperimentsCreateManagedHoldoutV2RequestAttributes wrapped in ExperimentsCreateHoldoutV2RequestDataAttributes.
func ExperimentsCreateManagedHoldoutV2RequestAttributesAsExperimentsCreateHoldoutV2RequestDataAttributes(v *ExperimentsCreateManagedHoldoutV2RequestAttributes) ExperimentsCreateHoldoutV2RequestDataAttributes {
	return ExperimentsCreateHoldoutV2RequestDataAttributes{ExperimentsCreateManagedHoldoutV2RequestAttributes: v}
}

// ExperimentsCreateExternalHoldoutV2RequestAttributesAsExperimentsCreateHoldoutV2RequestDataAttributes is a convenience function that returns ExperimentsCreateExternalHoldoutV2RequestAttributes wrapped in ExperimentsCreateHoldoutV2RequestDataAttributes.
func ExperimentsCreateExternalHoldoutV2RequestAttributesAsExperimentsCreateHoldoutV2RequestDataAttributes(v *ExperimentsCreateExternalHoldoutV2RequestAttributes) ExperimentsCreateHoldoutV2RequestDataAttributes {
	return ExperimentsCreateHoldoutV2RequestDataAttributes{ExperimentsCreateExternalHoldoutV2RequestAttributes: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ExperimentsCreateHoldoutV2RequestDataAttributes) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ExperimentsCreateManagedHoldoutV2RequestAttributes
	err = datadog.Unmarshal(data, &obj.ExperimentsCreateManagedHoldoutV2RequestAttributes)
	if err == nil {
		if obj.ExperimentsCreateManagedHoldoutV2RequestAttributes != nil && obj.ExperimentsCreateManagedHoldoutV2RequestAttributes.UnparsedObject == nil {
			jsonExperimentsCreateManagedHoldoutV2RequestAttributes, _ := datadog.Marshal(obj.ExperimentsCreateManagedHoldoutV2RequestAttributes)
			if string(jsonExperimentsCreateManagedHoldoutV2RequestAttributes) == "{}" { // empty struct
				obj.ExperimentsCreateManagedHoldoutV2RequestAttributes = nil
			} else {
				match++
			}
		} else {
			obj.ExperimentsCreateManagedHoldoutV2RequestAttributes = nil
		}
	} else {
		obj.ExperimentsCreateManagedHoldoutV2RequestAttributes = nil
	}

	// try to unmarshal data into ExperimentsCreateExternalHoldoutV2RequestAttributes
	err = datadog.Unmarshal(data, &obj.ExperimentsCreateExternalHoldoutV2RequestAttributes)
	if err == nil {
		if obj.ExperimentsCreateExternalHoldoutV2RequestAttributes != nil && obj.ExperimentsCreateExternalHoldoutV2RequestAttributes.UnparsedObject == nil {
			jsonExperimentsCreateExternalHoldoutV2RequestAttributes, _ := datadog.Marshal(obj.ExperimentsCreateExternalHoldoutV2RequestAttributes)
			if string(jsonExperimentsCreateExternalHoldoutV2RequestAttributes) == "{}" { // empty struct
				obj.ExperimentsCreateExternalHoldoutV2RequestAttributes = nil
			} else {
				match++
			}
		} else {
			obj.ExperimentsCreateExternalHoldoutV2RequestAttributes = nil
		}
	} else {
		obj.ExperimentsCreateExternalHoldoutV2RequestAttributes = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ExperimentsCreateManagedHoldoutV2RequestAttributes = nil
		obj.ExperimentsCreateExternalHoldoutV2RequestAttributes = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ExperimentsCreateHoldoutV2RequestDataAttributes) MarshalJSON() ([]byte, error) {
	if obj.ExperimentsCreateManagedHoldoutV2RequestAttributes != nil {
		return datadog.Marshal(&obj.ExperimentsCreateManagedHoldoutV2RequestAttributes)
	}

	if obj.ExperimentsCreateExternalHoldoutV2RequestAttributes != nil {
		return datadog.Marshal(&obj.ExperimentsCreateExternalHoldoutV2RequestAttributes)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ExperimentsCreateHoldoutV2RequestDataAttributes) GetActualInstance() interface{} {
	if obj.ExperimentsCreateManagedHoldoutV2RequestAttributes != nil {
		return obj.ExperimentsCreateManagedHoldoutV2RequestAttributes
	}

	if obj.ExperimentsCreateExternalHoldoutV2RequestAttributes != nil {
		return obj.ExperimentsCreateExternalHoldoutV2RequestAttributes
	}

	// all schemas are nil
	return nil
}
