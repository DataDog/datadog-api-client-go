// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// TimelineCellContent - The content payload of a timeline cell, varying by cell type. Cell types without a typed payload do not match any of these schemas, so strictly typed clients receive their `cell_content` unparsed.
type TimelineCellContent struct {
	TimelineCellContentComment               *TimelineCellContentComment
	TimelineCellContentCaseCreated           *TimelineCellContentCaseCreated
	TimelineCellContentLifecycle             *TimelineCellContentLifecycle
	TimelineCellContentAttributeUpdate       *TimelineCellContentAttributeUpdate
	TimelineCellContentCustomAttributeUpdate *TimelineCellContentCustomAttributeUpdate

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TimelineCellContentCommentAsTimelineCellContent is a convenience function that returns TimelineCellContentComment wrapped in TimelineCellContent.
func TimelineCellContentCommentAsTimelineCellContent(v *TimelineCellContentComment) TimelineCellContent {
	return TimelineCellContent{TimelineCellContentComment: v}
}

// TimelineCellContentCaseCreatedAsTimelineCellContent is a convenience function that returns TimelineCellContentCaseCreated wrapped in TimelineCellContent.
func TimelineCellContentCaseCreatedAsTimelineCellContent(v *TimelineCellContentCaseCreated) TimelineCellContent {
	return TimelineCellContent{TimelineCellContentCaseCreated: v}
}

// TimelineCellContentLifecycleAsTimelineCellContent is a convenience function that returns TimelineCellContentLifecycle wrapped in TimelineCellContent.
func TimelineCellContentLifecycleAsTimelineCellContent(v *TimelineCellContentLifecycle) TimelineCellContent {
	return TimelineCellContent{TimelineCellContentLifecycle: v}
}

// TimelineCellContentAttributeUpdateAsTimelineCellContent is a convenience function that returns TimelineCellContentAttributeUpdate wrapped in TimelineCellContent.
func TimelineCellContentAttributeUpdateAsTimelineCellContent(v *TimelineCellContentAttributeUpdate) TimelineCellContent {
	return TimelineCellContent{TimelineCellContentAttributeUpdate: v}
}

// TimelineCellContentCustomAttributeUpdateAsTimelineCellContent is a convenience function that returns TimelineCellContentCustomAttributeUpdate wrapped in TimelineCellContent.
func TimelineCellContentCustomAttributeUpdateAsTimelineCellContent(v *TimelineCellContentCustomAttributeUpdate) TimelineCellContent {
	return TimelineCellContent{TimelineCellContentCustomAttributeUpdate: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TimelineCellContent) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TimelineCellContentComment
	err = datadog.Unmarshal(data, &obj.TimelineCellContentComment)
	if err == nil {
		if obj.TimelineCellContentComment != nil && obj.TimelineCellContentComment.UnparsedObject == nil {
			jsonTimelineCellContentComment, _ := datadog.Marshal(obj.TimelineCellContentComment)
			if string(jsonTimelineCellContentComment) == "{}" { // empty struct
				obj.TimelineCellContentComment = nil
			} else {
				match++
			}
		} else {
			obj.TimelineCellContentComment = nil
		}
	} else {
		obj.TimelineCellContentComment = nil
	}

	// try to unmarshal data into TimelineCellContentCaseCreated
	err = datadog.Unmarshal(data, &obj.TimelineCellContentCaseCreated)
	if err == nil {
		if obj.TimelineCellContentCaseCreated != nil && obj.TimelineCellContentCaseCreated.UnparsedObject == nil {
			jsonTimelineCellContentCaseCreated, _ := datadog.Marshal(obj.TimelineCellContentCaseCreated)
			if string(jsonTimelineCellContentCaseCreated) == "{}" { // empty struct
				obj.TimelineCellContentCaseCreated = nil
			} else {
				match++
			}
		} else {
			obj.TimelineCellContentCaseCreated = nil
		}
	} else {
		obj.TimelineCellContentCaseCreated = nil
	}

	// try to unmarshal data into TimelineCellContentLifecycle
	err = datadog.Unmarshal(data, &obj.TimelineCellContentLifecycle)
	if err == nil {
		if obj.TimelineCellContentLifecycle != nil && obj.TimelineCellContentLifecycle.UnparsedObject == nil {
			jsonTimelineCellContentLifecycle, _ := datadog.Marshal(obj.TimelineCellContentLifecycle)
			if string(jsonTimelineCellContentLifecycle) == "{}" { // empty struct
				obj.TimelineCellContentLifecycle = nil
			} else {
				match++
			}
		} else {
			obj.TimelineCellContentLifecycle = nil
		}
	} else {
		obj.TimelineCellContentLifecycle = nil
	}

	// try to unmarshal data into TimelineCellContentAttributeUpdate
	err = datadog.Unmarshal(data, &obj.TimelineCellContentAttributeUpdate)
	if err == nil {
		if obj.TimelineCellContentAttributeUpdate != nil && obj.TimelineCellContentAttributeUpdate.UnparsedObject == nil {
			jsonTimelineCellContentAttributeUpdate, _ := datadog.Marshal(obj.TimelineCellContentAttributeUpdate)
			if string(jsonTimelineCellContentAttributeUpdate) == "{}" { // empty struct
				obj.TimelineCellContentAttributeUpdate = nil
			} else {
				match++
			}
		} else {
			obj.TimelineCellContentAttributeUpdate = nil
		}
	} else {
		obj.TimelineCellContentAttributeUpdate = nil
	}

	// try to unmarshal data into TimelineCellContentCustomAttributeUpdate
	err = datadog.Unmarshal(data, &obj.TimelineCellContentCustomAttributeUpdate)
	if err == nil {
		if obj.TimelineCellContentCustomAttributeUpdate != nil && obj.TimelineCellContentCustomAttributeUpdate.UnparsedObject == nil {
			jsonTimelineCellContentCustomAttributeUpdate, _ := datadog.Marshal(obj.TimelineCellContentCustomAttributeUpdate)
			if string(jsonTimelineCellContentCustomAttributeUpdate) == "{}" { // empty struct
				obj.TimelineCellContentCustomAttributeUpdate = nil
			} else {
				match++
			}
		} else {
			obj.TimelineCellContentCustomAttributeUpdate = nil
		}
	} else {
		obj.TimelineCellContentCustomAttributeUpdate = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TimelineCellContentComment = nil
		obj.TimelineCellContentCaseCreated = nil
		obj.TimelineCellContentLifecycle = nil
		obj.TimelineCellContentAttributeUpdate = nil
		obj.TimelineCellContentCustomAttributeUpdate = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TimelineCellContent) MarshalJSON() ([]byte, error) {
	if obj.TimelineCellContentComment != nil {
		return datadog.Marshal(&obj.TimelineCellContentComment)
	}

	if obj.TimelineCellContentCaseCreated != nil {
		return datadog.Marshal(&obj.TimelineCellContentCaseCreated)
	}

	if obj.TimelineCellContentLifecycle != nil {
		return datadog.Marshal(&obj.TimelineCellContentLifecycle)
	}

	if obj.TimelineCellContentAttributeUpdate != nil {
		return datadog.Marshal(&obj.TimelineCellContentAttributeUpdate)
	}

	if obj.TimelineCellContentCustomAttributeUpdate != nil {
		return datadog.Marshal(&obj.TimelineCellContentCustomAttributeUpdate)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TimelineCellContent) GetActualInstance() interface{} {
	if obj.TimelineCellContentComment != nil {
		return obj.TimelineCellContentComment
	}

	if obj.TimelineCellContentCaseCreated != nil {
		return obj.TimelineCellContentCaseCreated
	}

	if obj.TimelineCellContentLifecycle != nil {
		return obj.TimelineCellContentLifecycle
	}

	if obj.TimelineCellContentAttributeUpdate != nil {
		return obj.TimelineCellContentAttributeUpdate
	}

	if obj.TimelineCellContentCustomAttributeUpdate != nil {
		return obj.TimelineCellContentCustomAttributeUpdate
	}

	// all schemas are nil
	return nil
}
