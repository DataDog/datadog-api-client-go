// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CampaignRelationships Resources related to a campaign.
type CampaignRelationships struct {
	// The score of the campaign, returned with `include=scores`. The resource is in `included`.
	CampaignScore *CampaignRelationshipScore `json:"campaign_score,omitempty"`
	// The policy scope of the campaign, set when the campaign has a scope. The resource is in `included`.
	PolicyScope *CampaignRelationshipPolicyScope `json:"policy_scope,omitempty"`
	// The score of each rule of the campaign that has one, returned with `include=scores`. The resources are in `included`.
	RuleScores *CampaignRelationshipScores `json:"rule_scores,omitempty"`
	// The rules of the campaign.
	Rules *CampaignRelationshipRules `json:"rules,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCampaignRelationships instantiates a new CampaignRelationships object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCampaignRelationships() *CampaignRelationships {
	this := CampaignRelationships{}
	return &this
}

// NewCampaignRelationshipsWithDefaults instantiates a new CampaignRelationships object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCampaignRelationshipsWithDefaults() *CampaignRelationships {
	this := CampaignRelationships{}
	return &this
}

// GetCampaignScore returns the CampaignScore field value if set, zero value otherwise.
func (o *CampaignRelationships) GetCampaignScore() CampaignRelationshipScore {
	if o == nil || o.CampaignScore == nil {
		var ret CampaignRelationshipScore
		return ret
	}
	return *o.CampaignScore
}

// GetCampaignScoreOk returns a tuple with the CampaignScore field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignRelationships) GetCampaignScoreOk() (*CampaignRelationshipScore, bool) {
	if o == nil || o.CampaignScore == nil {
		return nil, false
	}
	return o.CampaignScore, true
}

// HasCampaignScore returns a boolean if a field has been set.
func (o *CampaignRelationships) HasCampaignScore() bool {
	return o != nil && o.CampaignScore != nil
}

// SetCampaignScore gets a reference to the given CampaignRelationshipScore and assigns it to the CampaignScore field.
func (o *CampaignRelationships) SetCampaignScore(v CampaignRelationshipScore) {
	o.CampaignScore = &v
}

// GetPolicyScope returns the PolicyScope field value if set, zero value otherwise.
func (o *CampaignRelationships) GetPolicyScope() CampaignRelationshipPolicyScope {
	if o == nil || o.PolicyScope == nil {
		var ret CampaignRelationshipPolicyScope
		return ret
	}
	return *o.PolicyScope
}

// GetPolicyScopeOk returns a tuple with the PolicyScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignRelationships) GetPolicyScopeOk() (*CampaignRelationshipPolicyScope, bool) {
	if o == nil || o.PolicyScope == nil {
		return nil, false
	}
	return o.PolicyScope, true
}

// HasPolicyScope returns a boolean if a field has been set.
func (o *CampaignRelationships) HasPolicyScope() bool {
	return o != nil && o.PolicyScope != nil
}

// SetPolicyScope gets a reference to the given CampaignRelationshipPolicyScope and assigns it to the PolicyScope field.
func (o *CampaignRelationships) SetPolicyScope(v CampaignRelationshipPolicyScope) {
	o.PolicyScope = &v
}

// GetRuleScores returns the RuleScores field value if set, zero value otherwise.
func (o *CampaignRelationships) GetRuleScores() CampaignRelationshipScores {
	if o == nil || o.RuleScores == nil {
		var ret CampaignRelationshipScores
		return ret
	}
	return *o.RuleScores
}

// GetRuleScoresOk returns a tuple with the RuleScores field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignRelationships) GetRuleScoresOk() (*CampaignRelationshipScores, bool) {
	if o == nil || o.RuleScores == nil {
		return nil, false
	}
	return o.RuleScores, true
}

// HasRuleScores returns a boolean if a field has been set.
func (o *CampaignRelationships) HasRuleScores() bool {
	return o != nil && o.RuleScores != nil
}

// SetRuleScores gets a reference to the given CampaignRelationshipScores and assigns it to the RuleScores field.
func (o *CampaignRelationships) SetRuleScores(v CampaignRelationshipScores) {
	o.RuleScores = &v
}

// GetRules returns the Rules field value if set, zero value otherwise.
func (o *CampaignRelationships) GetRules() CampaignRelationshipRules {
	if o == nil || o.Rules == nil {
		var ret CampaignRelationshipRules
		return ret
	}
	return *o.Rules
}

// GetRulesOk returns a tuple with the Rules field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignRelationships) GetRulesOk() (*CampaignRelationshipRules, bool) {
	if o == nil || o.Rules == nil {
		return nil, false
	}
	return o.Rules, true
}

// HasRules returns a boolean if a field has been set.
func (o *CampaignRelationships) HasRules() bool {
	return o != nil && o.Rules != nil
}

// SetRules gets a reference to the given CampaignRelationshipRules and assigns it to the Rules field.
func (o *CampaignRelationships) SetRules(v CampaignRelationshipRules) {
	o.Rules = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CampaignRelationships) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CampaignScore != nil {
		toSerialize["campaign_score"] = o.CampaignScore
	}
	if o.PolicyScope != nil {
		toSerialize["policy_scope"] = o.PolicyScope
	}
	if o.RuleScores != nil {
		toSerialize["rule_scores"] = o.RuleScores
	}
	if o.Rules != nil {
		toSerialize["rules"] = o.Rules
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CampaignRelationships) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CampaignScore *CampaignRelationshipScore       `json:"campaign_score,omitempty"`
		PolicyScope   *CampaignRelationshipPolicyScope `json:"policy_scope,omitempty"`
		RuleScores    *CampaignRelationshipScores      `json:"rule_scores,omitempty"`
		Rules         *CampaignRelationshipRules       `json:"rules,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"campaign_score", "policy_scope", "rule_scores", "rules"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.CampaignScore != nil && all.CampaignScore.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.CampaignScore = all.CampaignScore
	if all.PolicyScope != nil && all.PolicyScope.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.PolicyScope = all.PolicyScope
	if all.RuleScores != nil && all.RuleScores.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.RuleScores = all.RuleScores
	if all.Rules != nil && all.Rules.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Rules = all.Rules

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
