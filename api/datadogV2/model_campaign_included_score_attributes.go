// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CampaignIncludedScoreAttributes Attributes of a campaign score.
type CampaignIncludedScoreAttributes struct {
	// What the score covers, `campaign` or `campaign-rule`.
	Aggregation *string `json:"aggregation,omitempty"`
	// The denominator of the score.
	Denominator *int64 `json:"denominator,omitempty"`
	// The numerator of the score.
	Numerator *int64 `json:"numerator,omitempty"`
	// The score, as a percentage from 0 to 100.
	Score *float64 `json:"score,omitempty"`
	// The number of failing outcomes.
	TotalFail *int64 `json:"total_fail,omitempty"`
	// The number of outcomes with no data.
	TotalNoData *int64 `json:"total_no_data,omitempty"`
	// The number of passing outcomes.
	TotalPass *int64 `json:"total_pass,omitempty"`
	// The number of skipped outcomes.
	TotalSkip *int64 `json:"total_skip,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewCampaignIncludedScoreAttributes instantiates a new CampaignIncludedScoreAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCampaignIncludedScoreAttributes() *CampaignIncludedScoreAttributes {
	this := CampaignIncludedScoreAttributes{}
	return &this
}

// NewCampaignIncludedScoreAttributesWithDefaults instantiates a new CampaignIncludedScoreAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCampaignIncludedScoreAttributesWithDefaults() *CampaignIncludedScoreAttributes {
	this := CampaignIncludedScoreAttributes{}
	return &this
}

// GetAggregation returns the Aggregation field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetAggregation() string {
	if o == nil || o.Aggregation == nil {
		var ret string
		return ret
	}
	return *o.Aggregation
}

// GetAggregationOk returns a tuple with the Aggregation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetAggregationOk() (*string, bool) {
	if o == nil || o.Aggregation == nil {
		return nil, false
	}
	return o.Aggregation, true
}

// HasAggregation returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasAggregation() bool {
	return o != nil && o.Aggregation != nil
}

// SetAggregation gets a reference to the given string and assigns it to the Aggregation field.
func (o *CampaignIncludedScoreAttributes) SetAggregation(v string) {
	o.Aggregation = &v
}

// GetDenominator returns the Denominator field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetDenominator() int64 {
	if o == nil || o.Denominator == nil {
		var ret int64
		return ret
	}
	return *o.Denominator
}

// GetDenominatorOk returns a tuple with the Denominator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetDenominatorOk() (*int64, bool) {
	if o == nil || o.Denominator == nil {
		return nil, false
	}
	return o.Denominator, true
}

// HasDenominator returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasDenominator() bool {
	return o != nil && o.Denominator != nil
}

// SetDenominator gets a reference to the given int64 and assigns it to the Denominator field.
func (o *CampaignIncludedScoreAttributes) SetDenominator(v int64) {
	o.Denominator = &v
}

// GetNumerator returns the Numerator field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetNumerator() int64 {
	if o == nil || o.Numerator == nil {
		var ret int64
		return ret
	}
	return *o.Numerator
}

// GetNumeratorOk returns a tuple with the Numerator field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetNumeratorOk() (*int64, bool) {
	if o == nil || o.Numerator == nil {
		return nil, false
	}
	return o.Numerator, true
}

// HasNumerator returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasNumerator() bool {
	return o != nil && o.Numerator != nil
}

// SetNumerator gets a reference to the given int64 and assigns it to the Numerator field.
func (o *CampaignIncludedScoreAttributes) SetNumerator(v int64) {
	o.Numerator = &v
}

// GetScore returns the Score field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetScore() float64 {
	if o == nil || o.Score == nil {
		var ret float64
		return ret
	}
	return *o.Score
}

// GetScoreOk returns a tuple with the Score field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetScoreOk() (*float64, bool) {
	if o == nil || o.Score == nil {
		return nil, false
	}
	return o.Score, true
}

// HasScore returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasScore() bool {
	return o != nil && o.Score != nil
}

// SetScore gets a reference to the given float64 and assigns it to the Score field.
func (o *CampaignIncludedScoreAttributes) SetScore(v float64) {
	o.Score = &v
}

// GetTotalFail returns the TotalFail field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetTotalFail() int64 {
	if o == nil || o.TotalFail == nil {
		var ret int64
		return ret
	}
	return *o.TotalFail
}

// GetTotalFailOk returns a tuple with the TotalFail field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetTotalFailOk() (*int64, bool) {
	if o == nil || o.TotalFail == nil {
		return nil, false
	}
	return o.TotalFail, true
}

// HasTotalFail returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasTotalFail() bool {
	return o != nil && o.TotalFail != nil
}

// SetTotalFail gets a reference to the given int64 and assigns it to the TotalFail field.
func (o *CampaignIncludedScoreAttributes) SetTotalFail(v int64) {
	o.TotalFail = &v
}

// GetTotalNoData returns the TotalNoData field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetTotalNoData() int64 {
	if o == nil || o.TotalNoData == nil {
		var ret int64
		return ret
	}
	return *o.TotalNoData
}

// GetTotalNoDataOk returns a tuple with the TotalNoData field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetTotalNoDataOk() (*int64, bool) {
	if o == nil || o.TotalNoData == nil {
		return nil, false
	}
	return o.TotalNoData, true
}

// HasTotalNoData returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasTotalNoData() bool {
	return o != nil && o.TotalNoData != nil
}

// SetTotalNoData gets a reference to the given int64 and assigns it to the TotalNoData field.
func (o *CampaignIncludedScoreAttributes) SetTotalNoData(v int64) {
	o.TotalNoData = &v
}

// GetTotalPass returns the TotalPass field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetTotalPass() int64 {
	if o == nil || o.TotalPass == nil {
		var ret int64
		return ret
	}
	return *o.TotalPass
}

// GetTotalPassOk returns a tuple with the TotalPass field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetTotalPassOk() (*int64, bool) {
	if o == nil || o.TotalPass == nil {
		return nil, false
	}
	return o.TotalPass, true
}

// HasTotalPass returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasTotalPass() bool {
	return o != nil && o.TotalPass != nil
}

// SetTotalPass gets a reference to the given int64 and assigns it to the TotalPass field.
func (o *CampaignIncludedScoreAttributes) SetTotalPass(v int64) {
	o.TotalPass = &v
}

// GetTotalSkip returns the TotalSkip field value if set, zero value otherwise.
func (o *CampaignIncludedScoreAttributes) GetTotalSkip() int64 {
	if o == nil || o.TotalSkip == nil {
		var ret int64
		return ret
	}
	return *o.TotalSkip
}

// GetTotalSkipOk returns a tuple with the TotalSkip field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CampaignIncludedScoreAttributes) GetTotalSkipOk() (*int64, bool) {
	if o == nil || o.TotalSkip == nil {
		return nil, false
	}
	return o.TotalSkip, true
}

// HasTotalSkip returns a boolean if a field has been set.
func (o *CampaignIncludedScoreAttributes) HasTotalSkip() bool {
	return o != nil && o.TotalSkip != nil
}

// SetTotalSkip gets a reference to the given int64 and assigns it to the TotalSkip field.
func (o *CampaignIncludedScoreAttributes) SetTotalSkip(v int64) {
	o.TotalSkip = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CampaignIncludedScoreAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Aggregation != nil {
		toSerialize["aggregation"] = o.Aggregation
	}
	if o.Denominator != nil {
		toSerialize["denominator"] = o.Denominator
	}
	if o.Numerator != nil {
		toSerialize["numerator"] = o.Numerator
	}
	if o.Score != nil {
		toSerialize["score"] = o.Score
	}
	if o.TotalFail != nil {
		toSerialize["total_fail"] = o.TotalFail
	}
	if o.TotalNoData != nil {
		toSerialize["total_no_data"] = o.TotalNoData
	}
	if o.TotalPass != nil {
		toSerialize["total_pass"] = o.TotalPass
	}
	if o.TotalSkip != nil {
		toSerialize["total_skip"] = o.TotalSkip
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CampaignIncludedScoreAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Aggregation *string  `json:"aggregation,omitempty"`
		Denominator *int64   `json:"denominator,omitempty"`
		Numerator   *int64   `json:"numerator,omitempty"`
		Score       *float64 `json:"score,omitempty"`
		TotalFail   *int64   `json:"total_fail,omitempty"`
		TotalNoData *int64   `json:"total_no_data,omitempty"`
		TotalPass   *int64   `json:"total_pass,omitempty"`
		TotalSkip   *int64   `json:"total_skip,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"aggregation", "denominator", "numerator", "score", "total_fail", "total_no_data", "total_pass", "total_skip"})
	} else {
		return err
	}
	o.Aggregation = all.Aggregation
	o.Denominator = all.Denominator
	o.Numerator = all.Numerator
	o.Score = all.Score
	o.TotalFail = all.TotalFail
	o.TotalNoData = all.TotalNoData
	o.TotalPass = all.TotalPass
	o.TotalSkip = all.TotalSkip

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
