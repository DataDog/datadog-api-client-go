// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SecurityAgentGroupingStrategy A Cloud SIEM signal grouping strategy selected for Bits Security Analyst.
type SecurityAgentGroupingStrategy struct {
	// Behavior applied when a signal matches a grouping strategy.
	OnMatch SecurityAgentGroupingOnMatch `json:"on_match"`
	// Identifier of the Cloud SIEM signal grouping strategy.
	StrategyId string `json:"strategy_id"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSecurityAgentGroupingStrategy instantiates a new SecurityAgentGroupingStrategy object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSecurityAgentGroupingStrategy(onMatch SecurityAgentGroupingOnMatch, strategyId string) *SecurityAgentGroupingStrategy {
	this := SecurityAgentGroupingStrategy{}
	this.OnMatch = onMatch
	this.StrategyId = strategyId
	return &this
}

// NewSecurityAgentGroupingStrategyWithDefaults instantiates a new SecurityAgentGroupingStrategy object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSecurityAgentGroupingStrategyWithDefaults() *SecurityAgentGroupingStrategy {
	this := SecurityAgentGroupingStrategy{}
	return &this
}

// GetOnMatch returns the OnMatch field value.
func (o *SecurityAgentGroupingStrategy) GetOnMatch() SecurityAgentGroupingOnMatch {
	if o == nil {
		var ret SecurityAgentGroupingOnMatch
		return ret
	}
	return o.OnMatch
}

// GetOnMatchOk returns a tuple with the OnMatch field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGroupingStrategy) GetOnMatchOk() (*SecurityAgentGroupingOnMatch, bool) {
	if o == nil {
		return nil, false
	}
	return &o.OnMatch, true
}

// SetOnMatch sets field value.
func (o *SecurityAgentGroupingStrategy) SetOnMatch(v SecurityAgentGroupingOnMatch) {
	o.OnMatch = v
}

// GetStrategyId returns the StrategyId field value.
func (o *SecurityAgentGroupingStrategy) GetStrategyId() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.StrategyId
}

// GetStrategyIdOk returns a tuple with the StrategyId field value
// and a boolean to check if the value has been set.
func (o *SecurityAgentGroupingStrategy) GetStrategyIdOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.StrategyId, true
}

// SetStrategyId sets field value.
func (o *SecurityAgentGroupingStrategy) SetStrategyId(v string) {
	o.StrategyId = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SecurityAgentGroupingStrategy) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["on_match"] = o.OnMatch
	toSerialize["strategy_id"] = o.StrategyId

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SecurityAgentGroupingStrategy) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		OnMatch    *SecurityAgentGroupingOnMatch `json:"on_match"`
		StrategyId *string                       `json:"strategy_id"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.OnMatch == nil {
		return fmt.Errorf("required field on_match missing")
	}
	if all.StrategyId == nil {
		return fmt.Errorf("required field strategy_id missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"on_match", "strategy_id"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.OnMatch.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.OnMatch = *all.OnMatch
	o.StrategyId = *all.StrategyId

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
