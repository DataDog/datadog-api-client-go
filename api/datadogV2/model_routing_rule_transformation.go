// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RoutingRuleTransformation - Defines a transformation applied to a Page by a routing rule.
type RoutingRuleTransformation struct {
	RoutingRuleAddTagsTransformation   *RoutingRuleAddTagsTransformation
	RoutingRuleLowercaseTransformation *RoutingRuleLowercaseTransformation
	RoutingRuleUppercaseTransformation *RoutingRuleUppercaseTransformation
	RoutingRulePrependTransformation   *RoutingRulePrependTransformation
	RoutingRuleReplaceTransformation   *RoutingRuleReplaceTransformation
	RoutingRuleAppendTransformation    *RoutingRuleAppendTransformation

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// RoutingRuleAddTagsTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRuleAddTagsTransformation wrapped in RoutingRuleTransformation.
func RoutingRuleAddTagsTransformationAsRoutingRuleTransformation(v *RoutingRuleAddTagsTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRuleAddTagsTransformation: v}
}

// RoutingRuleLowercaseTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRuleLowercaseTransformation wrapped in RoutingRuleTransformation.
func RoutingRuleLowercaseTransformationAsRoutingRuleTransformation(v *RoutingRuleLowercaseTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRuleLowercaseTransformation: v}
}

// RoutingRuleUppercaseTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRuleUppercaseTransformation wrapped in RoutingRuleTransformation.
func RoutingRuleUppercaseTransformationAsRoutingRuleTransformation(v *RoutingRuleUppercaseTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRuleUppercaseTransformation: v}
}

// RoutingRulePrependTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRulePrependTransformation wrapped in RoutingRuleTransformation.
func RoutingRulePrependTransformationAsRoutingRuleTransformation(v *RoutingRulePrependTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRulePrependTransformation: v}
}

// RoutingRuleReplaceTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRuleReplaceTransformation wrapped in RoutingRuleTransformation.
func RoutingRuleReplaceTransformationAsRoutingRuleTransformation(v *RoutingRuleReplaceTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRuleReplaceTransformation: v}
}

// RoutingRuleAppendTransformationAsRoutingRuleTransformation is a convenience function that returns RoutingRuleAppendTransformation wrapped in RoutingRuleTransformation.
func RoutingRuleAppendTransformationAsRoutingRuleTransformation(v *RoutingRuleAppendTransformation) RoutingRuleTransformation {
	return RoutingRuleTransformation{RoutingRuleAppendTransformation: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *RoutingRuleTransformation) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into RoutingRuleAddTagsTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRuleAddTagsTransformation)
	if err == nil {
		if obj.RoutingRuleAddTagsTransformation != nil && obj.RoutingRuleAddTagsTransformation.UnparsedObject == nil {
			jsonRoutingRuleAddTagsTransformation, _ := datadog.Marshal(obj.RoutingRuleAddTagsTransformation)
			if string(jsonRoutingRuleAddTagsTransformation) == "{}" { // empty struct
				obj.RoutingRuleAddTagsTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRuleAddTagsTransformation = nil
		}
	} else {
		obj.RoutingRuleAddTagsTransformation = nil
	}

	// try to unmarshal data into RoutingRuleLowercaseTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRuleLowercaseTransformation)
	if err == nil {
		if obj.RoutingRuleLowercaseTransformation != nil && obj.RoutingRuleLowercaseTransformation.UnparsedObject == nil {
			jsonRoutingRuleLowercaseTransformation, _ := datadog.Marshal(obj.RoutingRuleLowercaseTransformation)
			if string(jsonRoutingRuleLowercaseTransformation) == "{}" { // empty struct
				obj.RoutingRuleLowercaseTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRuleLowercaseTransformation = nil
		}
	} else {
		obj.RoutingRuleLowercaseTransformation = nil
	}

	// try to unmarshal data into RoutingRuleUppercaseTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRuleUppercaseTransformation)
	if err == nil {
		if obj.RoutingRuleUppercaseTransformation != nil && obj.RoutingRuleUppercaseTransformation.UnparsedObject == nil {
			jsonRoutingRuleUppercaseTransformation, _ := datadog.Marshal(obj.RoutingRuleUppercaseTransformation)
			if string(jsonRoutingRuleUppercaseTransformation) == "{}" { // empty struct
				obj.RoutingRuleUppercaseTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRuleUppercaseTransformation = nil
		}
	} else {
		obj.RoutingRuleUppercaseTransformation = nil
	}

	// try to unmarshal data into RoutingRulePrependTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRulePrependTransformation)
	if err == nil {
		if obj.RoutingRulePrependTransformation != nil && obj.RoutingRulePrependTransformation.UnparsedObject == nil {
			jsonRoutingRulePrependTransformation, _ := datadog.Marshal(obj.RoutingRulePrependTransformation)
			if string(jsonRoutingRulePrependTransformation) == "{}" { // empty struct
				obj.RoutingRulePrependTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRulePrependTransformation = nil
		}
	} else {
		obj.RoutingRulePrependTransformation = nil
	}

	// try to unmarshal data into RoutingRuleReplaceTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRuleReplaceTransformation)
	if err == nil {
		if obj.RoutingRuleReplaceTransformation != nil && obj.RoutingRuleReplaceTransformation.UnparsedObject == nil {
			jsonRoutingRuleReplaceTransformation, _ := datadog.Marshal(obj.RoutingRuleReplaceTransformation)
			if string(jsonRoutingRuleReplaceTransformation) == "{}" { // empty struct
				obj.RoutingRuleReplaceTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRuleReplaceTransformation = nil
		}
	} else {
		obj.RoutingRuleReplaceTransformation = nil
	}

	// try to unmarshal data into RoutingRuleAppendTransformation
	err = datadog.Unmarshal(data, &obj.RoutingRuleAppendTransformation)
	if err == nil {
		if obj.RoutingRuleAppendTransformation != nil && obj.RoutingRuleAppendTransformation.UnparsedObject == nil {
			jsonRoutingRuleAppendTransformation, _ := datadog.Marshal(obj.RoutingRuleAppendTransformation)
			if string(jsonRoutingRuleAppendTransformation) == "{}" { // empty struct
				obj.RoutingRuleAppendTransformation = nil
			} else {
				match++
			}
		} else {
			obj.RoutingRuleAppendTransformation = nil
		}
	} else {
		obj.RoutingRuleAppendTransformation = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.RoutingRuleAddTagsTransformation = nil
		obj.RoutingRuleLowercaseTransformation = nil
		obj.RoutingRuleUppercaseTransformation = nil
		obj.RoutingRulePrependTransformation = nil
		obj.RoutingRuleReplaceTransformation = nil
		obj.RoutingRuleAppendTransformation = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj RoutingRuleTransformation) MarshalJSON() ([]byte, error) {
	if obj.RoutingRuleAddTagsTransformation != nil {
		return datadog.Marshal(&obj.RoutingRuleAddTagsTransformation)
	}

	if obj.RoutingRuleLowercaseTransformation != nil {
		return datadog.Marshal(&obj.RoutingRuleLowercaseTransformation)
	}

	if obj.RoutingRuleUppercaseTransformation != nil {
		return datadog.Marshal(&obj.RoutingRuleUppercaseTransformation)
	}

	if obj.RoutingRulePrependTransformation != nil {
		return datadog.Marshal(&obj.RoutingRulePrependTransformation)
	}

	if obj.RoutingRuleReplaceTransformation != nil {
		return datadog.Marshal(&obj.RoutingRuleReplaceTransformation)
	}

	if obj.RoutingRuleAppendTransformation != nil {
		return datadog.Marshal(&obj.RoutingRuleAppendTransformation)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *RoutingRuleTransformation) GetActualInstance() interface{} {
	if obj.RoutingRuleAddTagsTransformation != nil {
		return obj.RoutingRuleAddTagsTransformation
	}

	if obj.RoutingRuleLowercaseTransformation != nil {
		return obj.RoutingRuleLowercaseTransformation
	}

	if obj.RoutingRuleUppercaseTransformation != nil {
		return obj.RoutingRuleUppercaseTransformation
	}

	if obj.RoutingRulePrependTransformation != nil {
		return obj.RoutingRulePrependTransformation
	}

	if obj.RoutingRuleReplaceTransformation != nil {
		return obj.RoutingRuleReplaceTransformation
	}

	if obj.RoutingRuleAppendTransformation != nil {
		return obj.RoutingRuleAppendTransformation
	}

	// all schemas are nil
	return nil
}
