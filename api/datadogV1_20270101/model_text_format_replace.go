// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// TextFormatReplace - Text replacement rule for widget labels.
type TextFormatReplace struct {
	TextFormatReplaceSubstring_20270101 *TextFormatReplaceSubstring
	TextFormatReplaceAll_20270101       *TextFormatReplaceAll

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// TextFormatReplaceSubstring_20270101AsTextFormatReplace is a convenience function that returns TextFormatReplaceSubstring wrapped in TextFormatReplace.
func TextFormatReplaceSubstring_20270101AsTextFormatReplace(v *TextFormatReplaceSubstring) TextFormatReplace {
	return TextFormatReplace{TextFormatReplaceSubstring_20270101: v}
}

// TextFormatReplaceAll_20270101AsTextFormatReplace is a convenience function that returns TextFormatReplaceAll wrapped in TextFormatReplace.
func TextFormatReplaceAll_20270101AsTextFormatReplace(v *TextFormatReplaceAll) TextFormatReplace {
	return TextFormatReplace{TextFormatReplaceAll_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *TextFormatReplace) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into TextFormatReplaceSubstring_20270101
	err = datadog.Unmarshal(data, &obj.TextFormatReplaceSubstring_20270101)
	if err == nil {
		if obj.TextFormatReplaceSubstring_20270101 != nil && obj.TextFormatReplaceSubstring_20270101.UnparsedObject == nil {
			jsonTextFormatReplaceSubstring_20270101, _ := datadog.Marshal(obj.TextFormatReplaceSubstring_20270101)
			if string(jsonTextFormatReplaceSubstring_20270101) == "{}" { // empty struct
				obj.TextFormatReplaceSubstring_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextFormatReplaceSubstring_20270101 = nil
		}
	} else {
		obj.TextFormatReplaceSubstring_20270101 = nil
	}

	// try to unmarshal data into TextFormatReplaceAll_20270101
	err = datadog.Unmarshal(data, &obj.TextFormatReplaceAll_20270101)
	if err == nil {
		if obj.TextFormatReplaceAll_20270101 != nil && obj.TextFormatReplaceAll_20270101.UnparsedObject == nil {
			jsonTextFormatReplaceAll_20270101, _ := datadog.Marshal(obj.TextFormatReplaceAll_20270101)
			if string(jsonTextFormatReplaceAll_20270101) == "{}" { // empty struct
				obj.TextFormatReplaceAll_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.TextFormatReplaceAll_20270101 = nil
		}
	} else {
		obj.TextFormatReplaceAll_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.TextFormatReplaceSubstring_20270101 = nil
		obj.TextFormatReplaceAll_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj TextFormatReplace) MarshalJSON() ([]byte, error) {
	if obj.TextFormatReplaceSubstring_20270101 != nil {
		return datadog.Marshal(&obj.TextFormatReplaceSubstring_20270101)
	}

	if obj.TextFormatReplaceAll_20270101 != nil {
		return datadog.Marshal(&obj.TextFormatReplaceAll_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *TextFormatReplace) GetActualInstance() interface{} {
	if obj.TextFormatReplaceSubstring_20270101 != nil {
		return obj.TextFormatReplaceSubstring_20270101
	}

	if obj.TextFormatReplaceAll_20270101 != nil {
		return obj.TextFormatReplaceAll_20270101
	}

	// all schemas are nil
	return nil
}
