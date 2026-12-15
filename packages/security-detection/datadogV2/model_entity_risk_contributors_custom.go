// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorsCustom Cloud SIEM-specific scoring data for the entity.
type EntityRiskContributorsCustom struct {
	// Top contributors across all types, selected by score impact. The `sort` parameter controls their order. Detection-rule contributors are grouped by rule ID, rule title, and severity, so a single rule may produce multiple entries at different severities.
	Contributors []EntityRiskContributor `json:"contributors"`
	// Entity-level modifiers applied to the risk score.
	ScoreModifiers []EntityRiskScoreModifier `json:"score_modifiers,omitempty"`
	// Per-type composition of the entity's risk score.
	StatsByType []EntityRiskContributorTypeStats `json:"stats_by_type"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskContributorsCustom instantiates a new EntityRiskContributorsCustom object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskContributorsCustom(contributors []EntityRiskContributor, statsByType []EntityRiskContributorTypeStats) *EntityRiskContributorsCustom {
	this := EntityRiskContributorsCustom{}
	this.Contributors = contributors
	this.StatsByType = statsByType
	return &this
}

// NewEntityRiskContributorsCustomWithDefaults instantiates a new EntityRiskContributorsCustom object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskContributorsCustomWithDefaults() *EntityRiskContributorsCustom {
	this := EntityRiskContributorsCustom{}
	return &this
}

// GetContributors returns the Contributors field value.
func (o *EntityRiskContributorsCustom) GetContributors() []EntityRiskContributor {
	if o == nil {
		var ret []EntityRiskContributor
		return ret
	}
	return o.Contributors
}

// GetContributorsOk returns a tuple with the Contributors field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorsCustom) GetContributorsOk() (*[]EntityRiskContributor, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Contributors, true
}

// SetContributors sets field value.
func (o *EntityRiskContributorsCustom) SetContributors(v []EntityRiskContributor) {
	o.Contributors = v
}

// GetScoreModifiers returns the ScoreModifiers field value if set, zero value otherwise.
func (o *EntityRiskContributorsCustom) GetScoreModifiers() []EntityRiskScoreModifier {
	if o == nil || o.ScoreModifiers == nil {
		var ret []EntityRiskScoreModifier
		return ret
	}
	return o.ScoreModifiers
}

// GetScoreModifiersOk returns a tuple with the ScoreModifiers field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorsCustom) GetScoreModifiersOk() (*[]EntityRiskScoreModifier, bool) {
	if o == nil || o.ScoreModifiers == nil {
		return nil, false
	}
	return &o.ScoreModifiers, true
}

// HasScoreModifiers returns a boolean if a field has been set.
func (o *EntityRiskContributorsCustom) HasScoreModifiers() bool {
	return o != nil && o.ScoreModifiers != nil
}

// SetScoreModifiers gets a reference to the given []EntityRiskScoreModifier and assigns it to the ScoreModifiers field.
func (o *EntityRiskContributorsCustom) SetScoreModifiers(v []EntityRiskScoreModifier) {
	o.ScoreModifiers = v
}

// GetStatsByType returns the StatsByType field value.
func (o *EntityRiskContributorsCustom) GetStatsByType() []EntityRiskContributorTypeStats {
	if o == nil {
		var ret []EntityRiskContributorTypeStats
		return ret
	}
	return o.StatsByType
}

// GetStatsByTypeOk returns a tuple with the StatsByType field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorsCustom) GetStatsByTypeOk() (*[]EntityRiskContributorTypeStats, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StatsByType, true
}

// SetStatsByType sets field value.
func (o *EntityRiskContributorsCustom) SetStatsByType(v []EntityRiskContributorTypeStats) {
	o.StatsByType = v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskContributorsCustom) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["contributors"] = o.Contributors
	if o.ScoreModifiers != nil {
		toSerialize["score_modifiers"] = o.ScoreModifiers
	}
	toSerialize["stats_by_type"] = o.StatsByType

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskContributorsCustom) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Contributors   *[]EntityRiskContributor          `json:"contributors"`
		ScoreModifiers []EntityRiskScoreModifier         `json:"score_modifiers,omitempty"`
		StatsByType    *[]EntityRiskContributorTypeStats `json:"stats_by_type"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Contributors == nil {
		return fmt.Errorf("required field contributors missing")
	}
	if all.StatsByType == nil {
		return fmt.Errorf("required field stats_by_type missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"contributors", "score_modifiers", "stats_by_type"})
	} else {
		return err
	}
	o.Contributors = *all.Contributors
	o.ScoreModifiers = all.ScoreModifiers
	o.StatsByType = *all.StatsByType

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
