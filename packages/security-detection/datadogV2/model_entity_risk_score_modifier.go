// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskScoreModifier An entity-level modifier applied to the risk score.
type EntityRiskScoreModifier struct {
	// How a contributor or modifier affects the risk score.
	ScoreContribution EntityRiskScoreContribution `json:"score_contribution"`
	// The modifier type (for example, `rule_diversity`).
	Type string `json:"type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskScoreModifier instantiates a new EntityRiskScoreModifier object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskScoreModifier(scoreContribution EntityRiskScoreContribution, typeVar string) *EntityRiskScoreModifier {
	this := EntityRiskScoreModifier{}
	this.ScoreContribution = scoreContribution
	this.Type = typeVar
	return &this
}

// NewEntityRiskScoreModifierWithDefaults instantiates a new EntityRiskScoreModifier object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskScoreModifierWithDefaults() *EntityRiskScoreModifier {
	this := EntityRiskScoreModifier{}
	return &this
}

// GetScoreContribution returns the ScoreContribution field value.
func (o *EntityRiskScoreModifier) GetScoreContribution() EntityRiskScoreContribution {
	if o == nil {
		var ret EntityRiskScoreContribution
		return ret
	}
	return o.ScoreContribution
}

// GetScoreContributionOk returns a tuple with the ScoreContribution field value
// and a boolean to check if the value has been set.
func (o *EntityRiskScoreModifier) GetScoreContributionOk() (*EntityRiskScoreContribution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScoreContribution, true
}

// SetScoreContribution sets field value.
func (o *EntityRiskScoreModifier) SetScoreContribution(v EntityRiskScoreContribution) {
	o.ScoreContribution = v
}

// GetType returns the Type field value.
func (o *EntityRiskScoreModifier) GetType() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EntityRiskScoreModifier) GetTypeOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EntityRiskScoreModifier) SetType(v string) {
	o.Type = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskScoreModifier) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["score_contribution"] = o.ScoreContribution
	toSerialize["type"] = o.Type

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskScoreModifier) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ScoreContribution *EntityRiskScoreContribution `json:"score_contribution"`
		Type              *string                      `json:"type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ScoreContribution == nil {
		return fmt.Errorf("required field score_contribution missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"score_contribution", "type"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.ScoreContribution.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ScoreContribution = *all.ScoreContribution
	o.Type = *all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
