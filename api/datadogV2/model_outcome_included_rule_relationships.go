// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// OutcomeIncludedRuleRelationships Resources related to the included rule.
type OutcomeIncludedRuleRelationships struct {
	// The execution state of the rule, returned with `include=rule,execution_state`. The resource is in `included`.
	ExecutionState *OutcomeIncludedRuleExecutionState `json:"execution_state,omitempty"`
	// Relationship data for a rule.
	Scorecard *RelationshipToRuleData `json:"scorecard,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewOutcomeIncludedRuleRelationships instantiates a new OutcomeIncludedRuleRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewOutcomeIncludedRuleRelationships() *OutcomeIncludedRuleRelationships {
	this := OutcomeIncludedRuleRelationships{}
	return &this
}

// NewOutcomeIncludedRuleRelationshipsWithDefaults instantiates a new OutcomeIncludedRuleRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewOutcomeIncludedRuleRelationshipsWithDefaults() *OutcomeIncludedRuleRelationships {
	this := OutcomeIncludedRuleRelationships{}
	return &this
}

// GetExecutionState returns the ExecutionState field value if set, zero value otherwise.
func (o *OutcomeIncludedRuleRelationships) GetExecutionState() OutcomeIncludedRuleExecutionState {
	if o == nil || o.ExecutionState == nil {
		var ret OutcomeIncludedRuleExecutionState
		return ret
	}
	return *o.ExecutionState
}

// GetExecutionStateOk returns a tuple with the ExecutionState field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedRuleRelationships) GetExecutionStateOk() (*OutcomeIncludedRuleExecutionState, bool) {
	if o == nil || o.ExecutionState == nil {
		return nil, false
	}
	return o.ExecutionState, true
}

// HasExecutionState returns a boolean if a field has been set.
func (o *OutcomeIncludedRuleRelationships) HasExecutionState() bool {
	return o != nil && o.ExecutionState != nil
}

// SetExecutionState gets a reference to the given OutcomeIncludedRuleExecutionState and assigns it to the ExecutionState field.
func (o *OutcomeIncludedRuleRelationships) SetExecutionState(v OutcomeIncludedRuleExecutionState) {
	o.ExecutionState = &v
}

// GetScorecard returns the Scorecard field value if set, zero value otherwise.
func (o *OutcomeIncludedRuleRelationships) GetScorecard() RelationshipToRuleData {
	if o == nil || o.Scorecard == nil {
		var ret RelationshipToRuleData
		return ret
	}
	return *o.Scorecard
}

// GetScorecardOk returns a tuple with the Scorecard field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *OutcomeIncludedRuleRelationships) GetScorecardOk() (*RelationshipToRuleData, bool) {
	if o == nil || o.Scorecard == nil {
		return nil, false
	}
	return o.Scorecard, true
}

// HasScorecard returns a boolean if a field has been set.
func (o *OutcomeIncludedRuleRelationships) HasScorecard() bool {
	return o != nil && o.Scorecard != nil
}

// SetScorecard gets a reference to the given RelationshipToRuleData and assigns it to the Scorecard field.
func (o *OutcomeIncludedRuleRelationships) SetScorecard(v RelationshipToRuleData) {
	o.Scorecard = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o OutcomeIncludedRuleRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.ExecutionState != nil {
		toSerialize["execution_state"] = o.ExecutionState
	}
	if o.Scorecard != nil {
		toSerialize["scorecard"] = o.Scorecard
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *OutcomeIncludedRuleRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ExecutionState *OutcomeIncludedRuleExecutionState `json:"execution_state,omitempty"`
		Scorecard      *RelationshipToRuleData            `json:"scorecard,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"execution_state", "scorecard"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ExecutionState != nil && all.ExecutionState.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ExecutionState = all.ExecutionState
	if all.Scorecard != nil && all.Scorecard.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Scorecard = all.Scorecard

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
