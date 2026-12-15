// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// EntityRiskContributorTypeStats Aggregated statistics for one contributor type.
type EntityRiskContributorTypeStats struct {
	// Number of elements counted for this type. For `signals` this is the number of signal firings.
	Count int64 `json:"count"`
	// The contributor type these statistics describe.
	ElementType EntityRiskContributorStatsElementType `json:"element_type"`
	// Total risk score contributed by this type.
	RiskScore float64 `json:"risk_score"`
	// Number of distinct detection rules. Only set when `element_type` is `signals`.
	RuleCount *int64 `json:"rule_count,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewEntityRiskContributorTypeStats instantiates a new EntityRiskContributorTypeStats object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewEntityRiskContributorTypeStats(count int64, elementType EntityRiskContributorStatsElementType, riskScore float64) *EntityRiskContributorTypeStats {
	this := EntityRiskContributorTypeStats{}
	this.Count = count
	this.ElementType = elementType
	this.RiskScore = riskScore
	return &this
}

// NewEntityRiskContributorTypeStatsWithDefaults instantiates a new EntityRiskContributorTypeStats object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewEntityRiskContributorTypeStatsWithDefaults() *EntityRiskContributorTypeStats {
	this := EntityRiskContributorTypeStats{}
	return &this
}

// GetCount returns the Count field value.
func (o *EntityRiskContributorTypeStats) GetCount() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Count
}

// GetCountOk returns a tuple with the Count field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorTypeStats) GetCountOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Count, true
}

// SetCount sets field value.
func (o *EntityRiskContributorTypeStats) SetCount(v int64) {
	o.Count = v
}

// GetElementType returns the ElementType field value.
func (o *EntityRiskContributorTypeStats) GetElementType() EntityRiskContributorStatsElementType {
	if o == nil {
		var ret EntityRiskContributorStatsElementType
		return ret
	}
	return o.ElementType
}

// GetElementTypeOk returns a tuple with the ElementType field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorTypeStats) GetElementTypeOk() (*EntityRiskContributorStatsElementType, bool) {
	if o == nil {
		return nil, false
	}
	return &o.ElementType, true
}

// SetElementType sets field value.
func (o *EntityRiskContributorTypeStats) SetElementType(v EntityRiskContributorStatsElementType) {
	o.ElementType = v
}

// GetRiskScore returns the RiskScore field value.
func (o *EntityRiskContributorTypeStats) GetRiskScore() float64 {
	if o == nil {
		var ret float64
		return ret
	}
	return o.RiskScore
}

// GetRiskScoreOk returns a tuple with the RiskScore field value
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorTypeStats) GetRiskScoreOk() (*float64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.RiskScore, true
}

// SetRiskScore sets field value.
func (o *EntityRiskContributorTypeStats) SetRiskScore(v float64) {
	o.RiskScore = v
}

// GetRuleCount returns the RuleCount field value if set, zero value otherwise.
func (o *EntityRiskContributorTypeStats) GetRuleCount() int64 {
	if o == nil || o.RuleCount == nil {
		var ret int64
		return ret
	}
	return *o.RuleCount
}

// GetRuleCountOk returns a tuple with the RuleCount field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *EntityRiskContributorTypeStats) GetRuleCountOk() (*int64, bool) {
	if o == nil || o.RuleCount == nil {
		return nil, false
	}
	return o.RuleCount, true
}

// HasRuleCount returns a boolean if a field has been set.
func (o *EntityRiskContributorTypeStats) HasRuleCount() bool {
	return o != nil && o.RuleCount != nil
}

// SetRuleCount gets a reference to the given int64 and assigns it to the RuleCount field.
func (o *EntityRiskContributorTypeStats) SetRuleCount(v int64) {
	o.RuleCount = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o EntityRiskContributorTypeStats) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["count"] = o.Count
	toSerialize["element_type"] = o.ElementType
	toSerialize["risk_score"] = o.RiskScore
	if o.RuleCount != nil {
		toSerialize["rule_count"] = o.RuleCount
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *EntityRiskContributorTypeStats) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Count       *int64                                 `json:"count"`
		ElementType *EntityRiskContributorStatsElementType `json:"element_type"`
		RiskScore   *float64                               `json:"risk_score"`
		RuleCount   *int64                                 `json:"rule_count,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Count == nil {
		return fmt.Errorf("required field count missing")
	}
	if all.ElementType == nil {
		return fmt.Errorf("required field element_type missing")
	}
	if all.RiskScore == nil {
		return fmt.Errorf("required field risk_score missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"count", "element_type", "risk_score", "rule_count"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Count = *all.Count
	if !all.ElementType.IsValid() {
		hasInvalidField = true
	} else {
		o.ElementType = *all.ElementType
	}
	o.RiskScore = *all.RiskScore
	o.RuleCount = all.RuleCount

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
