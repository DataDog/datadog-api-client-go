// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OutcomesResponseIncludedResource - A resource related to an outcome.
type OutcomesResponseIncludedResource struct {
	OutcomesResponseIncludedItem *OutcomesResponseIncludedItem
	OutcomeIncludedEntity        *OutcomeIncludedEntity
	RuleIncludedScorecard        *RuleIncludedScorecard
	RuleIncludedExecutionState   *RuleIncludedExecutionState
	RuleIncludedEntityScope      *RuleIncludedEntityScope

	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject interface{}
}

// OutcomesResponseIncludedItemAsOutcomesResponseIncludedResource is a convenience function that returns OutcomesResponseIncludedItem wrapped in OutcomesResponseIncludedResource.
func OutcomesResponseIncludedItemAsOutcomesResponseIncludedResource(v *OutcomesResponseIncludedItem) OutcomesResponseIncludedResource {
	return OutcomesResponseIncludedResource{OutcomesResponseIncludedItem: v}
}

// OutcomeIncludedEntityAsOutcomesResponseIncludedResource is a convenience function that returns OutcomeIncludedEntity wrapped in OutcomesResponseIncludedResource.
func OutcomeIncludedEntityAsOutcomesResponseIncludedResource(v *OutcomeIncludedEntity) OutcomesResponseIncludedResource {
	return OutcomesResponseIncludedResource{OutcomeIncludedEntity: v}
}

// RuleIncludedScorecardAsOutcomesResponseIncludedResource is a convenience function that returns RuleIncludedScorecard wrapped in OutcomesResponseIncludedResource.
func RuleIncludedScorecardAsOutcomesResponseIncludedResource(v *RuleIncludedScorecard) OutcomesResponseIncludedResource {
	return OutcomesResponseIncludedResource{RuleIncludedScorecard: v}
}

// RuleIncludedExecutionStateAsOutcomesResponseIncludedResource is a convenience function that returns RuleIncludedExecutionState wrapped in OutcomesResponseIncludedResource.
func RuleIncludedExecutionStateAsOutcomesResponseIncludedResource(v *RuleIncludedExecutionState) OutcomesResponseIncludedResource {
	return OutcomesResponseIncludedResource{RuleIncludedExecutionState: v}
}

// RuleIncludedEntityScopeAsOutcomesResponseIncludedResource is a convenience function that returns RuleIncludedEntityScope wrapped in OutcomesResponseIncludedResource.
func RuleIncludedEntityScopeAsOutcomesResponseIncludedResource(v *RuleIncludedEntityScope) OutcomesResponseIncludedResource {
	return OutcomesResponseIncludedResource{RuleIncludedEntityScope: v}
}

// UnmarshalJSON turns data into one of the pointers in the struct.
func (obj *OutcomesResponseIncludedResource) UnmarshalJSON(data []byte) error {
	var err error
	match := 0
	// try to unmarshal data into OutcomesResponseIncludedItem
	err = datadog.Unmarshal(data, &obj.OutcomesResponseIncludedItem)
	if err == nil {
		if obj.OutcomesResponseIncludedItem != nil && obj.OutcomesResponseIncludedItem.UnparsedObject == nil {
			jsonOutcomesResponseIncludedItem, _ := datadog.Marshal(obj.OutcomesResponseIncludedItem)
			if string(jsonOutcomesResponseIncludedItem) == "{}" { // empty struct
				obj.OutcomesResponseIncludedItem = nil
			} else {
				match++
			}
		} else {
			obj.OutcomesResponseIncludedItem = nil
		}
	} else {
		obj.OutcomesResponseIncludedItem = nil
	}

	// try to unmarshal data into OutcomeIncludedEntity
	err = datadog.Unmarshal(data, &obj.OutcomeIncludedEntity)
	if err == nil {
		if obj.OutcomeIncludedEntity != nil && obj.OutcomeIncludedEntity.UnparsedObject == nil {
			jsonOutcomeIncludedEntity, _ := datadog.Marshal(obj.OutcomeIncludedEntity)
			if string(jsonOutcomeIncludedEntity) == "{}" { // empty struct
				obj.OutcomeIncludedEntity = nil
			} else {
				match++
			}
		} else {
			obj.OutcomeIncludedEntity = nil
		}
	} else {
		obj.OutcomeIncludedEntity = nil
	}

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

	if match != 1 { // more than 1 match
		// reset to nil
		obj.OutcomesResponseIncludedItem = nil
		obj.OutcomeIncludedEntity = nil
		obj.RuleIncludedScorecard = nil
		obj.RuleIncludedExecutionState = nil
		obj.RuleIncludedEntityScope = nil
		return datadog.Unmarshal(data, &obj.UnparsedObject)
	}
	return nil // exactly one match
}

// MarshalJSON turns data from the first non-nil pointers in the struct to JSON.
func (obj OutcomesResponseIncludedResource) MarshalJSON() ([]byte, error) {
	if obj.OutcomesResponseIncludedItem != nil {
		return datadog.Marshal(&obj.OutcomesResponseIncludedItem)
	}

	if obj.OutcomeIncludedEntity != nil {
		return datadog.Marshal(&obj.OutcomeIncludedEntity)
	}

	if obj.RuleIncludedScorecard != nil {
		return datadog.Marshal(&obj.RuleIncludedScorecard)
	}

	if obj.RuleIncludedExecutionState != nil {
		return datadog.Marshal(&obj.RuleIncludedExecutionState)
	}

	if obj.RuleIncludedEntityScope != nil {
		return datadog.Marshal(&obj.RuleIncludedEntityScope)
	}

	if obj.UnparsedObject != nil {
		return datadog.Marshal(obj.UnparsedObject)
	}
	return nil, nil // no data in oneOf schemas
}

// GetActualInstance returns the actual instance.
func (obj *OutcomesResponseIncludedResource) GetActualInstance() interface{} {
	if obj.OutcomesResponseIncludedItem != nil {
		return obj.OutcomesResponseIncludedItem
	}

	if obj.OutcomeIncludedEntity != nil {
		return obj.OutcomeIncludedEntity
	}

	if obj.RuleIncludedScorecard != nil {
		return obj.RuleIncludedScorecard
	}

	if obj.RuleIncludedExecutionState != nil {
		return obj.RuleIncludedExecutionState
	}

	if obj.RuleIncludedEntityScope != nil {
		return obj.RuleIncludedEntityScope
	}

	// all schemas are nil
	return nil
}
