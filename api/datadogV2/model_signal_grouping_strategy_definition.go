// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// SignalGroupingStrategyDefinition The resolved strategy definition.
type SignalGroupingStrategyDefinition struct {
	// Values extracted from a matching security signal for the query template.
	KeyParts []SignalGroupingStrategyKeyPart `json:"key_parts"`
	// The period, in seconds, used to search for related security signals.
	Lookback int64 `json:"lookback"`
	// The Event Platform expression used to match a triggering security signal.
	MatchingExpression string `json:"matching_expression"`
	// The Event Platform query template used to find related security signals.
	QueryTemplate string `json:"query_template"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewSignalGroupingStrategyDefinition instantiates a new SignalGroupingStrategyDefinition object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewSignalGroupingStrategyDefinition(keyParts []SignalGroupingStrategyKeyPart, lookback int64, matchingExpression string, queryTemplate string) *SignalGroupingStrategyDefinition {
	this := SignalGroupingStrategyDefinition{}
	this.KeyParts = keyParts
	this.Lookback = lookback
	this.MatchingExpression = matchingExpression
	this.QueryTemplate = queryTemplate
	return &this
}

// NewSignalGroupingStrategyDefinitionWithDefaults instantiates a new SignalGroupingStrategyDefinition object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewSignalGroupingStrategyDefinitionWithDefaults() *SignalGroupingStrategyDefinition {
	this := SignalGroupingStrategyDefinition{}
	return &this
}

// GetKeyParts returns the KeyParts field value.
func (o *SignalGroupingStrategyDefinition) GetKeyParts() []SignalGroupingStrategyKeyPart {
	if o == nil {
		var ret []SignalGroupingStrategyKeyPart
		return ret
	}
	return o.KeyParts
}

// GetKeyPartsOk returns a tuple with the KeyParts field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyDefinition) GetKeyPartsOk() (*[]SignalGroupingStrategyKeyPart, bool) {
	if o == nil {
		return nil, false
	}
	return &o.KeyParts, true
}

// SetKeyParts sets field value.
func (o *SignalGroupingStrategyDefinition) SetKeyParts(v []SignalGroupingStrategyKeyPart) {
	o.KeyParts = v
}

// GetLookback returns the Lookback field value.
func (o *SignalGroupingStrategyDefinition) GetLookback() int64 {
	if o == nil {
		var ret int64
		return ret
	}
	return o.Lookback
}

// GetLookbackOk returns a tuple with the Lookback field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyDefinition) GetLookbackOk() (*int64, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Lookback, true
}

// SetLookback sets field value.
func (o *SignalGroupingStrategyDefinition) SetLookback(v int64) {
	o.Lookback = v
}

// GetMatchingExpression returns the MatchingExpression field value.
func (o *SignalGroupingStrategyDefinition) GetMatchingExpression() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.MatchingExpression
}

// GetMatchingExpressionOk returns a tuple with the MatchingExpression field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyDefinition) GetMatchingExpressionOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.MatchingExpression, true
}

// SetMatchingExpression sets field value.
func (o *SignalGroupingStrategyDefinition) SetMatchingExpression(v string) {
	o.MatchingExpression = v
}

// GetQueryTemplate returns the QueryTemplate field value.
func (o *SignalGroupingStrategyDefinition) GetQueryTemplate() string {
	if o == nil {
		var ret string
		return ret
	}
	return o.QueryTemplate
}

// GetQueryTemplateOk returns a tuple with the QueryTemplate field value
// and a boolean to check if the value has been set.
func (o *SignalGroupingStrategyDefinition) GetQueryTemplateOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return &o.QueryTemplate, true
}

// SetQueryTemplate sets field value.
func (o *SignalGroupingStrategyDefinition) SetQueryTemplate(v string) {
	o.QueryTemplate = v
}

// MarshalJSON serializes the struct using spec logic.
func (o SignalGroupingStrategyDefinition) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	toSerialize["key_parts"] = o.KeyParts
	toSerialize["lookback"] = o.Lookback
	toSerialize["matching_expression"] = o.MatchingExpression
	toSerialize["query_template"] = o.QueryTemplate

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *SignalGroupingStrategyDefinition) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		KeyParts           *[]SignalGroupingStrategyKeyPart `json:"key_parts"`
		Lookback           *int64                           `json:"lookback"`
		MatchingExpression *string                          `json:"matching_expression"`
		QueryTemplate      *string                          `json:"query_template"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.KeyParts == nil {
		return fmt.Errorf("required field key_parts missing")
	}
	if all.Lookback == nil {
		return fmt.Errorf("required field lookback missing")
	}
	if all.MatchingExpression == nil {
		return fmt.Errorf("required field matching_expression missing")
	}
	if all.QueryTemplate == nil {
		return fmt.Errorf("required field query_template missing")
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"key_parts", "lookback", "matching_expression", "query_template"})
	} else {
		return err
	}
	o.KeyParts = *all.KeyParts
	o.Lookback = *all.Lookback
	o.MatchingExpression = *all.MatchingExpression
	o.QueryTemplate = *all.QueryTemplate

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
