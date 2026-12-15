// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskScoreContribution How a contributor or modifier affects the risk score.
type EntityRiskScoreContribution struct {
	// The resulting impact on the risk score.
	ScoreImpact float64 `json:"score_impact"`
	// Whether the contribution is applied as points or as a multiplier.
	Type EntityRiskScoreContributionType `json:"type"`
	// The raw multiplier value, not its effect on the score. Only set for multiplier contributions, and never for the `rule_diversity` modifier.
	Value *float64 `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskScoreContribution instantiates a new EntityRiskScoreContribution object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskScoreContribution(scoreImpact float64, typeVar EntityRiskScoreContributionType) *EntityRiskScoreContribution {
	this := EntityRiskScoreContribution{}
	this.ScoreImpact = scoreImpact
	this.Type = typeVar
	return &this
}

// NewEntityRiskScoreContributionWithDefaults instantiates a new EntityRiskScoreContribution object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskScoreContributionWithDefaults() *EntityRiskScoreContribution {
	this := EntityRiskScoreContribution{}
	return &this
}

// GetScoreImpact returns the ScoreImpact field value.
func (o *EntityRiskScoreContribution) GetScoreImpact() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.ScoreImpact
}

// GetScoreImpactOk returns a tuple with the ScoreImpact field value
// and a boolean to check if the value has been set.
func (o *EntityRiskScoreContribution) GetScoreImpactOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScoreImpact, true
}

// SetScoreImpact sets field value.
func (o *EntityRiskScoreContribution) SetScoreImpact(v float64) {
	o.ScoreImpact = v
}

// GetType returns the Type field value.
func (o *EntityRiskScoreContribution) GetType() EntityRiskScoreContributionType {
	if o == nil {
		var ret EntityRiskScoreContributionType
		return ret
	}
	return o.Type
}

// GetTypeOk returns a tuple with the Type field value
// and a boolean to check if the value has been set.
func (o *EntityRiskScoreContribution) GetTypeOk() (*EntityRiskScoreContributionType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Type, true
}

// SetType sets field value.
func (o *EntityRiskScoreContribution) SetType(v EntityRiskScoreContributionType) {
	o.Type = v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *EntityRiskScoreContribution) GetValue() float64 {
	if o == nil || o.Value == nil {
		var ret float64
		return ret
	}
	return *o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskScoreContribution) GetValueOk() (*float64, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *EntityRiskScoreContribution) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given float64 and assigns it to the Value field.
func (o *EntityRiskScoreContribution) SetValue(v float64) {
	o.Value = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskScoreContribution) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["score_impact"] = o.ScoreImpact
	toSerialize["type"] = o.Type
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskScoreContribution) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		ScoreImpact *float64                         `json:"score_impact"`
		Type        *EntityRiskScoreContributionType `json:"type"`
		Value       *float64                         `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ScoreImpact == nil {
		return fmt.Errorf("required field score_impact missing")
	}
	if all.Type == nil {
		return fmt.Errorf("required field type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"score_impact", "type", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.ScoreImpact = *all.ScoreImpact
	if !all.Type.IsValid() {
		hasInvalidField = true
	} else {
		o.Type = *all.Type
	}
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
