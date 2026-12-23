// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateDeploymentGateEvaluationFeedbackAttributes - Attributes for creating feedback on a deployment gate evaluation or one of its rule evaluations.
type CreateDeploymentGateEvaluationFeedbackAttributes struct {
	CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes
	CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes  *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// CreateDeploymentGateEvaluationFeedbackWithVerdictAttributesAsCreateDeploymentGateEvaluationFeedbackAttributes is a convenience function that returns CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes wrapped in CreateDeploymentGateEvaluationFeedbackAttributes.
func CreateDeploymentGateEvaluationFeedbackWithVerdictAttributesAsCreateDeploymentGateEvaluationFeedbackAttributes(v *CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) CreateDeploymentGateEvaluationFeedbackAttributes {
	return CreateDeploymentGateEvaluationFeedbackAttributes{CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes: v}
}

// CreateDeploymentGateEvaluationFeedbackWithLegacyAttributesAsCreateDeploymentGateEvaluationFeedbackAttributes is a convenience function that returns CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes wrapped in CreateDeploymentGateEvaluationFeedbackAttributes.
func CreateDeploymentGateEvaluationFeedbackWithLegacyAttributesAsCreateDeploymentGateEvaluationFeedbackAttributes(v *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) CreateDeploymentGateEvaluationFeedbackAttributes {
	return CreateDeploymentGateEvaluationFeedbackAttributes{CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *CreateDeploymentGateEvaluationFeedbackAttributes) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes
	err = datadog.Unmarshal(data, &obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes)
	if err == nil {
		if obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes != nil && obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes.UnparsedObject == nil {
			jsonCreateDeploymentGateEvaluationFeedbackWithVerdictAttributes, _ := datadog.Marshal(obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes)
			if string(jsonCreateDeploymentGateEvaluationFeedbackWithVerdictAttributes) == "{}" { // empty struct
				obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes = nil
			} else {
				match++
			}
		} else {
			obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes = nil
		}
	} else {
		obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes = nil
	}

	// try to unmarshal data into CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes
	err = datadog.Unmarshal(data, &obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes)
	if err == nil {
		if obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes != nil && obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes.UnparsedObject == nil {
			jsonCreateDeploymentGateEvaluationFeedbackWithLegacyAttributes, _ := datadog.Marshal(obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes)
			if string(jsonCreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) == "{}" { // empty struct
				obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes = nil
			} else {
				match++
			}
		} else {
			obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes = nil
		}
	} else {
		obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes = nil
		obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj CreateDeploymentGateEvaluationFeedbackAttributes) MarshalJSON() ([]byte, error) {
	if obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes != nil {
		return datadog.Marshal(&obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes)
	}

	if obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes != nil {
		return datadog.Marshal(&obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *CreateDeploymentGateEvaluationFeedbackAttributes) GetActualInstance() interface{} {
	if obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes != nil {
		return obj.CreateDeploymentGateEvaluationFeedbackWithVerdictAttributes
	}

	if obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes != nil {
		return obj.CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes
	}

	// all schemas are nil
	return nil
}
