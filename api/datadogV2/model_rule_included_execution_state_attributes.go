// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// RuleIncludedExecutionStateAttributes Attributes of a rule execution state.
type RuleIncludedExecutionStateAttributes struct {
	// The latest run of one step of a rule execution. `evaluation` computes the outcomes of the rule; `indexing` makes them visible in scores and campaigns.
	Evaluation *RuleExecutionLifecycle `json:"evaluation,omitempty"`
	// The latest run of one step of a rule execution. `evaluation` computes the outcomes of the rule; `indexing` makes them visible in scores and campaigns.
	Indexing *RuleExecutionLifecycle `json:"indexing,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewRuleIncludedExecutionStateAttributes instantiates a new RuleIncludedExecutionStateAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewRuleIncludedExecutionStateAttributes() *RuleIncludedExecutionStateAttributes {
	this := RuleIncludedExecutionStateAttributes{}
	return &this
}

// NewRuleIncludedExecutionStateAttributesWithDefaults instantiates a new RuleIncludedExecutionStateAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewRuleIncludedExecutionStateAttributesWithDefaults() *RuleIncludedExecutionStateAttributes {
	this := RuleIncludedExecutionStateAttributes{}
	return &this
}

// GetEvaluation returns the Evaluation field value if set, zero value otherwise.
func (o *RuleIncludedExecutionStateAttributes) GetEvaluation() RuleExecutionLifecycle {
	if o == nil || o.Evaluation == nil {
		var ret RuleExecutionLifecycle
		return ret
	}
	return *o.Evaluation
}

// GetEvaluationOk returns a tuple with the Evaluation field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedExecutionStateAttributes) GetEvaluationOk() (*RuleExecutionLifecycle, bool) {
	if o == nil || o.Evaluation == nil {
		return nil, false
	}
	return o.Evaluation, true
}

// HasEvaluation returns a boolean if a field has been set.
func (o *RuleIncludedExecutionStateAttributes) HasEvaluation() bool {
	return o != nil && o.Evaluation != nil
}

// SetEvaluation gets a reference to the given RuleExecutionLifecycle and assigns it to the Evaluation field.
func (o *RuleIncludedExecutionStateAttributes) SetEvaluation(v RuleExecutionLifecycle) {
	o.Evaluation = &v
}

// GetIndexing returns the Indexing field value if set, zero value otherwise.
func (o *RuleIncludedExecutionStateAttributes) GetIndexing() RuleExecutionLifecycle {
	if o == nil || o.Indexing == nil {
		var ret RuleExecutionLifecycle
		return ret
	}
	return *o.Indexing
}

// GetIndexingOk returns a tuple with the Indexing field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *RuleIncludedExecutionStateAttributes) GetIndexingOk() (*RuleExecutionLifecycle, bool) {
	if o == nil || o.Indexing == nil {
		return nil, false
	}
	return o.Indexing, true
}

// HasIndexing returns a boolean if a field has been set.
func (o *RuleIncludedExecutionStateAttributes) HasIndexing() bool {
	return o != nil && o.Indexing != nil
}

// SetIndexing gets a reference to the given RuleExecutionLifecycle and assigns it to the Indexing field.
func (o *RuleIncludedExecutionStateAttributes) SetIndexing(v RuleExecutionLifecycle) {
	o.Indexing = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o RuleIncludedExecutionStateAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Evaluation != nil {
		toSerialize["evaluation"] = o.Evaluation
	}
	if o.Indexing != nil {
		toSerialize["indexing"] = o.Indexing
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *RuleIncludedExecutionStateAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Evaluation *RuleExecutionLifecycle `json:"evaluation,omitempty"`
		Indexing   *RuleExecutionLifecycle `json:"indexing,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"evaluation", "indexing"})
	} else {
		return err
	}

	hasInvalidField := false
	if all.Evaluation != nil && all.Evaluation.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Evaluation = all.Evaluation
	if all.Indexing != nil && all.Indexing.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Indexing = all.Indexing

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
