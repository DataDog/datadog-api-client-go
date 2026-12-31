// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV1_20270101

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// ConditionalFormats - Conditional formatting rules: either a list of threshold rules or a single range formatting rule.
type ConditionalFormats struct {
	ThresholdFormattingRuleList_20270101 *ThresholdFormattingRuleList
	RangeFormattingRuleList_20270101     *RangeFormattingRuleList

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// ThresholdFormattingRuleList_20270101AsConditionalFormats is a convenience function that returns ThresholdFormattingRuleList wrapped in ConditionalFormats.
func ThresholdFormattingRuleList_20270101AsConditionalFormats(v *ThresholdFormattingRuleList) ConditionalFormats {
	return ConditionalFormats{ThresholdFormattingRuleList_20270101: v}
}

// RangeFormattingRuleList_20270101AsConditionalFormats is a convenience function that returns RangeFormattingRuleList wrapped in ConditionalFormats.
func RangeFormattingRuleList_20270101AsConditionalFormats(v *RangeFormattingRuleList) ConditionalFormats {
	return ConditionalFormats{RangeFormattingRuleList_20270101: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *ConditionalFormats) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into ThresholdFormattingRuleList_20270101
	err = datadog.Unmarshal(data, &obj.ThresholdFormattingRuleList_20270101)
	if err == nil {
		if obj.ThresholdFormattingRuleList_20270101 != nil {
			jsonThresholdFormattingRuleList_20270101, _ := datadog.Marshal(obj.ThresholdFormattingRuleList_20270101)
			if string(jsonThresholdFormattingRuleList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.ThresholdFormattingRuleList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.ThresholdFormattingRuleList_20270101 = nil
		}
	} else {
		obj.ThresholdFormattingRuleList_20270101 = nil
	}

	// try to unmarshal data into RangeFormattingRuleList_20270101
	err = datadog.Unmarshal(data, &obj.RangeFormattingRuleList_20270101)
	if err == nil {
		if obj.RangeFormattingRuleList_20270101 != nil {
			jsonRangeFormattingRuleList_20270101, _ := datadog.Marshal(obj.RangeFormattingRuleList_20270101)
			if string(jsonRangeFormattingRuleList_20270101) == "{}" && string(data) != "{}" { // empty struct
				obj.RangeFormattingRuleList_20270101 = nil
			} else {
				match++
			}
		} else {
			obj.RangeFormattingRuleList_20270101 = nil
		}
	} else {
		obj.RangeFormattingRuleList_20270101 = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.ThresholdFormattingRuleList_20270101 = nil
		obj.RangeFormattingRuleList_20270101 = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj ConditionalFormats) MarshalJSON() ([]byte, error) {
	if obj.ThresholdFormattingRuleList_20270101 != nil {
		return datadog.Marshal(&obj.ThresholdFormattingRuleList_20270101)
	}

	if obj.RangeFormattingRuleList_20270101 != nil {
		return datadog.Marshal(&obj.RangeFormattingRuleList_20270101)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *ConditionalFormats) GetActualInstance() interface{} {
	if obj.ThresholdFormattingRuleList_20270101 != nil {
		return obj.ThresholdFormattingRuleList_20270101
	}

	if obj.RangeFormattingRuleList_20270101 != nil {
		return obj.RangeFormattingRuleList_20270101
	}

	// all schemas are nil
	return nil
}
