// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// FindingNotificationRuleRouting - The routing configuration for the notification rule: either manual routing with the targets to notify, or dynamic routing with a fallback target.
type FindingNotificationRuleRouting struct {
	FindingNotificationRuleManualRouting  *FindingNotificationRuleManualRouting
	FindingNotificationRuleDynamicRouting *FindingNotificationRuleDynamicRouting

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// FindingNotificationRuleManualRoutingAsFindingNotificationRuleRouting is a convenience function that returns FindingNotificationRuleManualRouting wrapped in FindingNotificationRuleRouting.
func FindingNotificationRuleManualRoutingAsFindingNotificationRuleRouting(v *FindingNotificationRuleManualRouting) FindingNotificationRuleRouting {
	return FindingNotificationRuleRouting{FindingNotificationRuleManualRouting: v}
}

// FindingNotificationRuleDynamicRoutingAsFindingNotificationRuleRouting is a convenience function that returns FindingNotificationRuleDynamicRouting wrapped in FindingNotificationRuleRouting.
func FindingNotificationRuleDynamicRoutingAsFindingNotificationRuleRouting(v *FindingNotificationRuleDynamicRouting) FindingNotificationRuleRouting {
	return FindingNotificationRuleRouting{FindingNotificationRuleDynamicRouting: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *FindingNotificationRuleRouting) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into FindingNotificationRuleManualRouting
	err = datadog.Unmarshal(data, &obj.FindingNotificationRuleManualRouting)
	if err == nil {
		if obj.FindingNotificationRuleManualRouting != nil && obj.FindingNotificationRuleManualRouting.UnparsedObject == nil {
			jsonFindingNotificationRuleManualRouting, _ := datadog.Marshal(obj.FindingNotificationRuleManualRouting)
			if string(jsonFindingNotificationRuleManualRouting) == "{}" { // empty struct
				obj.FindingNotificationRuleManualRouting = nil
			} else {
				match++
			}
		} else {
			obj.FindingNotificationRuleManualRouting = nil
		}
	} else {
		obj.FindingNotificationRuleManualRouting = nil
	}

	// try to unmarshal data into FindingNotificationRuleDynamicRouting
	err = datadog.Unmarshal(data, &obj.FindingNotificationRuleDynamicRouting)
	if err == nil {
		if obj.FindingNotificationRuleDynamicRouting != nil && obj.FindingNotificationRuleDynamicRouting.UnparsedObject == nil {
			jsonFindingNotificationRuleDynamicRouting, _ := datadog.Marshal(obj.FindingNotificationRuleDynamicRouting)
			if string(jsonFindingNotificationRuleDynamicRouting) == "{}" { // empty struct
				obj.FindingNotificationRuleDynamicRouting = nil
			} else {
				match++
			}
		} else {
			obj.FindingNotificationRuleDynamicRouting = nil
		}
	} else {
		obj.FindingNotificationRuleDynamicRouting = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.FindingNotificationRuleManualRouting = nil
		obj.FindingNotificationRuleDynamicRouting = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj FindingNotificationRuleRouting) MarshalJSON() ([]byte, error) {
	if obj.FindingNotificationRuleManualRouting != nil {
		return datadog.Marshal(&obj.FindingNotificationRuleManualRouting)
	}

	if obj.FindingNotificationRuleDynamicRouting != nil {
		return datadog.Marshal(&obj.FindingNotificationRuleDynamicRouting)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *FindingNotificationRuleRouting) GetActualInstance() interface{} {
	if obj.FindingNotificationRuleManualRouting != nil {
		return obj.FindingNotificationRuleManualRouting
	}

	if obj.FindingNotificationRuleDynamicRouting != nil {
		return obj.FindingNotificationRuleDynamicRouting
	}

	// all schemas are nil
	return nil
}
