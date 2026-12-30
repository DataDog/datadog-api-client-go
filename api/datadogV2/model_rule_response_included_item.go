// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleResponseIncludedItem - A resource related to a rule.
type RuleResponseIncludedItem struct {
	RuleIncludedScorecard              *RuleIncludedScorecard
	ScorecardIncludedPolicyScope       *ScorecardIncludedPolicyScope
	RuleIncludedPolicyScopeDiagnostics *RuleIncludedPolicyScopeDiagnostics
	RuleIncludedEntityScope            *RuleIncludedEntityScope
	RuleIncludedTemplate               *RuleIncludedTemplate
	RuleIncludedExecutionState         *RuleIncludedExecutionState

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// RuleIncludedScorecardAsRuleResponseIncludedItem is a convenience function that returns RuleIncludedScorecard wrapped in RuleResponseIncludedItem.
func RuleIncludedScorecardAsRuleResponseIncludedItem(v *RuleIncludedScorecard) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{RuleIncludedScorecard: v}
}

// ScorecardIncludedPolicyScopeAsRuleResponseIncludedItem is a convenience function that returns ScorecardIncludedPolicyScope wrapped in RuleResponseIncludedItem.
func ScorecardIncludedPolicyScopeAsRuleResponseIncludedItem(v *ScorecardIncludedPolicyScope) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{ScorecardIncludedPolicyScope: v}
}

// RuleIncludedPolicyScopeDiagnosticsAsRuleResponseIncludedItem is a convenience function that returns RuleIncludedPolicyScopeDiagnostics wrapped in RuleResponseIncludedItem.
func RuleIncludedPolicyScopeDiagnosticsAsRuleResponseIncludedItem(v *RuleIncludedPolicyScopeDiagnostics) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{RuleIncludedPolicyScopeDiagnostics: v}
}

// RuleIncludedEntityScopeAsRuleResponseIncludedItem is a convenience function that returns RuleIncludedEntityScope wrapped in RuleResponseIncludedItem.
func RuleIncludedEntityScopeAsRuleResponseIncludedItem(v *RuleIncludedEntityScope) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{RuleIncludedEntityScope: v}
}

// RuleIncludedTemplateAsRuleResponseIncludedItem is a convenience function that returns RuleIncludedTemplate wrapped in RuleResponseIncludedItem.
func RuleIncludedTemplateAsRuleResponseIncludedItem(v *RuleIncludedTemplate) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{RuleIncludedTemplate: v}
}

// RuleIncludedExecutionStateAsRuleResponseIncludedItem is a convenience function that returns RuleIncludedExecutionState wrapped in RuleResponseIncludedItem.
func RuleIncludedExecutionStateAsRuleResponseIncludedItem(v *RuleIncludedExecutionState) RuleResponseIncludedItem {
	return RuleResponseIncludedItem{RuleIncludedExecutionState: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *RuleResponseIncludedItem) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into RuleIncludedScorecard
	err = datadog.Unmarshal(data, &obj.RuleIncludedScorecard)
	if err == nil {
		if obj.RuleIncludedScorecard != nil && obj.RuleIncludedScorecard.UnparsedObject == nil {
			jsonRuleIncludedScorecard, _ := datadog.Marshal(obj.RuleIncludedScorecard)
			if string(jsonRuleIncludedScorecard) == "{}" { // empty struct
				obj.RuleIncludedScorecard = nil
			} else {
				match++
			}
		} else {
			obj.RuleIncludedScorecard = nil
		}
	} else {
		obj.RuleIncludedScorecard = nil
	}

	// try to unmarshal data into ScorecardIncludedPolicyScope
	err = datadog.Unmarshal(data, &obj.ScorecardIncludedPolicyScope)
	if err == nil {
		if obj.ScorecardIncludedPolicyScope != nil && obj.ScorecardIncludedPolicyScope.UnparsedObject == nil {
			jsonScorecardIncludedPolicyScope, _ := datadog.Marshal(obj.ScorecardIncludedPolicyScope)
			if string(jsonScorecardIncludedPolicyScope) == "{}" { // empty struct
				obj.ScorecardIncludedPolicyScope = nil
			} else {
				match++
			}
		} else {
			obj.ScorecardIncludedPolicyScope = nil
		}
	} else {
		obj.ScorecardIncludedPolicyScope = nil
	}

	// try to unmarshal data into RuleIncludedPolicyScopeDiagnostics
	err = datadog.Unmarshal(data, &obj.RuleIncludedPolicyScopeDiagnostics)
	if err == nil {
		if obj.RuleIncludedPolicyScopeDiagnostics != nil && obj.RuleIncludedPolicyScopeDiagnostics.UnparsedObject == nil {
			jsonRuleIncludedPolicyScopeDiagnostics, _ := datadog.Marshal(obj.RuleIncludedPolicyScopeDiagnostics)
			if string(jsonRuleIncludedPolicyScopeDiagnostics) == "{}" { // empty struct
				obj.RuleIncludedPolicyScopeDiagnostics = nil
			} else {
				match++
			}
		} else {
			obj.RuleIncludedPolicyScopeDiagnostics = nil
		}
	} else {
		obj.RuleIncludedPolicyScopeDiagnostics = nil
	}

	// try to unmarshal data into RuleIncludedEntityScope
	err = datadog.Unmarshal(data, &obj.RuleIncludedEntityScope)
	if err == nil {
		if obj.RuleIncludedEntityScope != nil && obj.RuleIncludedEntityScope.UnparsedObject == nil {
			jsonRuleIncludedEntityScope, _ := datadog.Marshal(obj.RuleIncludedEntityScope)
			if string(jsonRuleIncludedEntityScope) == "{}" { // empty struct
				obj.RuleIncludedEntityScope = nil
			} else {
				match++
			}
		} else {
			obj.RuleIncludedEntityScope = nil
		}
	} else {
		obj.RuleIncludedEntityScope = nil
	}

	// try to unmarshal data into RuleIncludedTemplate
	err = datadog.Unmarshal(data, &obj.RuleIncludedTemplate)
	if err == nil {
		if obj.RuleIncludedTemplate != nil && obj.RuleIncludedTemplate.UnparsedObject == nil {
			jsonRuleIncludedTemplate, _ := datadog.Marshal(obj.RuleIncludedTemplate)
			if string(jsonRuleIncludedTemplate) == "{}" { // empty struct
				obj.RuleIncludedTemplate = nil
			} else {
				match++
			}
		} else {
			obj.RuleIncludedTemplate = nil
		}
	} else {
		obj.RuleIncludedTemplate = nil
	}

	// try to unmarshal data into RuleIncludedExecutionState
	err = datadog.Unmarshal(data, &obj.RuleIncludedExecutionState)
	if err == nil {
		if obj.RuleIncludedExecutionState != nil && obj.RuleIncludedExecutionState.UnparsedObject == nil {
			jsonRuleIncludedExecutionState, _ := datadog.Marshal(obj.RuleIncludedExecutionState)
			if string(jsonRuleIncludedExecutionState) == "{}" { // empty struct
				obj.RuleIncludedExecutionState = nil
			} else {
				match++
			}
		} else {
			obj.RuleIncludedExecutionState = nil
		}
	} else {
		obj.RuleIncludedExecutionState = nil
	}

	if match != 1 { // more than 1 match
		// reset to nil
		obj.RuleIncludedScorecard = nil
		obj.ScorecardIncludedPolicyScope = nil
		obj.RuleIncludedPolicyScopeDiagnostics = nil
		obj.RuleIncludedEntityScope = nil
		obj.RuleIncludedTemplate = nil
		obj.RuleIncludedExecutionState = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj RuleResponseIncludedItem) MarshalJSON() ([]byte, error) {
	if obj.RuleIncludedScorecard != nil {
		return datadog.Marshal(&obj.RuleIncludedScorecard)
	}

	if obj.ScorecardIncludedPolicyScope != nil {
		return datadog.Marshal(&obj.ScorecardIncludedPolicyScope)
	}

	if obj.RuleIncludedPolicyScopeDiagnostics != nil {
		return datadog.Marshal(&obj.RuleIncludedPolicyScopeDiagnostics)
	}

	if obj.RuleIncludedEntityScope != nil {
		return datadog.Marshal(&obj.RuleIncludedEntityScope)
	}

	if obj.RuleIncludedTemplate != nil {
		return datadog.Marshal(&obj.RuleIncludedTemplate)
	}

	if obj.RuleIncludedExecutionState != nil {
		return datadog.Marshal(&obj.RuleIncludedExecutionState)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *RuleResponseIncludedItem) GetActualInstance() interface{} {
	if obj.RuleIncludedScorecard != nil {
		return obj.RuleIncludedScorecard
	}

	if obj.ScorecardIncludedPolicyScope != nil {
		return obj.ScorecardIncludedPolicyScope
	}

	if obj.RuleIncludedPolicyScopeDiagnostics != nil {
		return obj.RuleIncludedPolicyScopeDiagnostics
	}

	if obj.RuleIncludedEntityScope != nil {
		return obj.RuleIncludedEntityScope
	}

	if obj.RuleIncludedTemplate != nil {
		return obj.RuleIncludedTemplate
	}

	if obj.RuleIncludedExecutionState != nil {
		return obj.RuleIncludedExecutionState
	}

	// all schemas are nil
	return nil
}
