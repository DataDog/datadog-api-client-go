// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorCustom Cloud SIEM-specific scoring fields for a single contributor.
type EntityRiskContributorCustom struct {
	// Number of firings that counted toward the score. Only set for detection-rule contributors.
	CountedFirings *int64 `json:"counted_firings,omitempty"`
	// Log sources evaluated by the detection rule. Only set for detection-rule contributors.
	LogSources []string `json:"log_sources,omitempty"`
	// How a contributor or modifier affects the risk score.
	ScoreContribution EntityRiskScoreContribution `json:"score_contribution"`
	// Total number of times the rule fired. Only set for detection-rule contributors.
	TotalFirings *int64 `json:"total_firings,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskContributorCustom instantiates a new EntityRiskContributorCustom object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskContributorCustom(scoreContribution EntityRiskScoreContribution) *EntityRiskContributorCustom {
	this := EntityRiskContributorCustom{}
	this.ScoreContribution = scoreContribution
	return &this
}

// NewEntityRiskContributorCustomWithDefaults instantiates a new EntityRiskContributorCustom object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskContributorCustomWithDefaults() *EntityRiskContributorCustom {
	this := EntityRiskContributorCustom{}
	return &this
}

// GetCountedFirings returns the CountedFirings field value if set, zero value otherwise.
func (o *EntityRiskContributorCustom) GetCountedFirings() int64 {
	if o == nil || o.CountedFirings == nil {
		var ret int64
		return ret
	}
	return *o.CountedFirings
}

// GetCountedFiringsOk returns a tuple with the CountedFirings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorCustom) GetCountedFiringsOk() (*int64, bool) {
	if o == nil || o.CountedFirings == nil {
		return nil, false
	}
	return o.CountedFirings, true
}

// HasCountedFirings returns a boolean if a field has been set.
func (o *EntityRiskContributorCustom) HasCountedFirings() bool {
	return o != nil && o.CountedFirings != nil
}

// SetCountedFirings gets a reference to the given int64 and assigns it to the CountedFirings field.
func (o *EntityRiskContributorCustom) SetCountedFirings(v int64) {
	o.CountedFirings = &v
}

// GetLogSources returns the LogSources field value if set, zero value otherwise.
func (o *EntityRiskContributorCustom) GetLogSources() []string {
	if o == nil || o.LogSources == nil {
		var ret []string
		return ret
	}
	return o.LogSources
}

// GetLogSourcesOk returns a tuple with the LogSources field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorCustom) GetLogSourcesOk() (*[]string, bool) {
	if o == nil || o.LogSources == nil {
		return nil, false
	}
	return &o.LogSources, true
}

// HasLogSources returns a boolean if a field has been set.
func (o *EntityRiskContributorCustom) HasLogSources() bool {
	return o != nil && o.LogSources != nil
}

// SetLogSources gets a reference to the given []string and assigns it to the LogSources field.
func (o *EntityRiskContributorCustom) SetLogSources(v []string) {
	o.LogSources = v
}

// GetScoreContribution returns the ScoreContribution field value.
func (o *EntityRiskContributorCustom) GetScoreContribution() EntityRiskScoreContribution {
	if o == nil {
		var ret EntityRiskScoreContribution
		return ret
	}
	return o.ScoreContribution
}

// GetScoreContributionOk returns a tuple with the ScoreContribution field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorCustom) GetScoreContributionOk() (*EntityRiskScoreContribution, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ScoreContribution, true
}

// SetScoreContribution sets field value.
func (o *EntityRiskContributorCustom) SetScoreContribution(v EntityRiskScoreContribution) {
	o.ScoreContribution = v
}

// GetTotalFirings returns the TotalFirings field value if set, zero value otherwise.
func (o *EntityRiskContributorCustom) GetTotalFirings() int64 {
	if o == nil || o.TotalFirings == nil {
		var ret int64
		return ret
	}
	return *o.TotalFirings
}

// GetTotalFiringsOk returns a tuple with the TotalFirings field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorCustom) GetTotalFiringsOk() (*int64, bool) {
	if o == nil || o.TotalFirings == nil {
		return nil, false
	}
	return o.TotalFirings, true
}

// HasTotalFirings returns a boolean if a field has been set.
func (o *EntityRiskContributorCustom) HasTotalFirings() bool {
	return o != nil && o.TotalFirings != nil
}

// SetTotalFirings gets a reference to the given int64 and assigns it to the TotalFirings field.
func (o *EntityRiskContributorCustom) SetTotalFirings(v int64) {
	o.TotalFirings = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskContributorCustom) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.CountedFirings != nil {
		toSerialize["counted_firings"] = o.CountedFirings
	}
	if o.LogSources != nil {
		toSerialize["log_sources"] = o.LogSources
	}
	toSerialize["score_contribution"] = o.ScoreContribution
	if o.TotalFirings != nil {
		toSerialize["total_firings"] = o.TotalFirings
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskContributorCustom) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		CountedFirings    *int64                       `json:"counted_firings,omitempty"`
		LogSources        []string                     `json:"log_sources,omitempty"`
		ScoreContribution *EntityRiskScoreContribution `json:"score_contribution"`
		TotalFirings      *int64                       `json:"total_firings,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.ScoreContribution == nil {
		return fmt.Errorf("required field score_contribution missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"counted_firings", "log_sources", "score_contribution", "total_firings"})
	} else {
		return err
	}

	hasInvalidField := false
	o.CountedFirings = all.CountedFirings
	o.LogSources = all.LogSources
	if all.ScoreContribution.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.ScoreContribution = *all.ScoreContribution
	o.TotalFirings = all.TotalFirings

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
