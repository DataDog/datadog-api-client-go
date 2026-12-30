// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleOutcomeRelationships The JSON:API relationships of an outcome.
type RuleOutcomeRelationships struct {
	// The entity of the outcome. With `include=entity`, the entity is in `included`.
	Entity *OutcomeRelationshipEntity `json:"entity,omitempty"`
	// The JSON:API relationship to a scorecard outcome.
	Rule *RelationshipToOutcome `json:"rule,omitempty"`
	// Relationship data for a rule.
	Scorecard *RelationshipToRuleData `json:"scorecard,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleOutcomeRelationships instantiates a new RuleOutcomeRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleOutcomeRelationships() *RuleOutcomeRelationships {
	this := RuleOutcomeRelationships{}
	return &this
}

// NewRuleOutcomeRelationshipsWithDefaults instantiates a new RuleOutcomeRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleOutcomeRelationshipsWithDefaults() *RuleOutcomeRelationships {
	this := RuleOutcomeRelationships{}
	return &this
}

// GetEntity returns the Entity field value if set, zero value otherwise.
func (o *RuleOutcomeRelationships) GetEntity() OutcomeRelationshipEntity {
	if o == nil || o.Entity == nil {
		var ret OutcomeRelationshipEntity
		return ret
	}
	return *o.Entity
}

// GetEntityOk returns a tuple with the Entity field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleOutcomeRelationships) GetEntityOk() (*OutcomeRelationshipEntity, bool) {
	if o == nil || o.Entity == nil {
		return nil, false
	}
	return o.Entity, true
}

// HasEntity returns a boolean if a field has been set.
func (o *RuleOutcomeRelationships) HasEntity() bool {
	return o != nil && o.Entity != nil
}

// SetEntity gets a reference to the given OutcomeRelationshipEntity and assigns it to the Entity field.
func (o *RuleOutcomeRelationships) SetEntity(v OutcomeRelationshipEntity) {
	o.Entity = &v
}

// GetRule returns the Rule field value if set, zero value otherwise.
func (o *RuleOutcomeRelationships) GetRule() RelationshipToOutcome {
	if o == nil || o.Rule == nil {
		var ret RelationshipToOutcome
		return ret
	}
	return *o.Rule
}

// GetRuleOk returns a tuple with the Rule field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleOutcomeRelationships) GetRuleOk() (*RelationshipToOutcome, bool) {
	if o == nil || o.Rule == nil {
		return nil, false
	}
	return o.Rule, true
}

// HasRule returns a boolean if a field has been set.
func (o *RuleOutcomeRelationships) HasRule() bool {
	return o != nil && o.Rule != nil
}

// SetRule gets a reference to the given RelationshipToOutcome and assigns it to the Rule field.
func (o *RuleOutcomeRelationships) SetRule(v RelationshipToOutcome) {
	o.Rule = &v
}

// GetScorecard returns the Scorecard field value if set, zero value otherwise.
func (o *RuleOutcomeRelationships) GetScorecard() RelationshipToRuleData {
	if o == nil || o.Scorecard == nil {
		var ret RelationshipToRuleData
		return ret
	}
	return *o.Scorecard
}

// GetScorecardOk returns a tuple with the Scorecard field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleOutcomeRelationships) GetScorecardOk() (*RelationshipToRuleData, bool) {
	if o == nil || o.Scorecard == nil {
		return nil, false
	}
	return o.Scorecard, true
}

// HasScorecard returns a boolean if a field has been set.
func (o *RuleOutcomeRelationships) HasScorecard() bool {
	return o != nil && o.Scorecard != nil
}

// SetScorecard gets a reference to the given RelationshipToRuleData and assigns it to the Scorecard field.
func (o *RuleOutcomeRelationships) SetScorecard(v RelationshipToRuleData) {
	o.Scorecard = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleOutcomeRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Entity != nil {
		toSerialize["entity"] = o.Entity
	}
	if o.Rule != nil {
		toSerialize["rule"] = o.Rule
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
func (o *RuleOutcomeRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Entity    *OutcomeRelationshipEntity `json:"entity,omitempty"`
		Rule      *RelationshipToOutcome     `json:"rule,omitempty"`
		Scorecard *RelationshipToRuleData    `json:"scorecard,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"entity", "rule", "scorecard"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Entity != nil && all.Entity.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Entity = all.Entity
	if all.Rule != nil && all.Rule.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Rule = all.Rule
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
