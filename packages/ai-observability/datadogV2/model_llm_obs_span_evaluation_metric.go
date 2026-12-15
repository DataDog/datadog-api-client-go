// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// LLMObsSpanEvaluationMetric An evaluation metric associated with an Agent Observability span.
type LLMObsSpanEvaluationMetric struct {
	// Action taken based on the evaluation result.
	Action *string `json:"action,omitempty"`
	// Assessment result (e.g., pass or fail).
	Assessment *string `json:"assessment,omitempty"`
	// Error information for an evaluation that failed or was skipped.
	Error *LLMObsSpanEvaluationMetricError `json:"error,omitempty"`
	// Type of the evaluation metric (e.g., score, categorical, boolean).
	EvalMetricType *string `json:"eval_metric_type,omitempty"`
	// Granularity of the evaluation (e.g., span, trace, session).
	EvalScope *string `json:"eval_scope,omitempty"`
	// Version of the custom evaluator configuration that produced this result.
	EvalVersion *string `json:"eval_version,omitempty"`
	// Whether a higher numeric score is better. Absent when the metric has no score direction.
	HigherIsBetter *bool `json:"higher_is_better,omitempty"`
	// Raw output from the LLM call used to determine the evaluation result.
	LlmOutput *string `json:"llm_output,omitempty"`
	// Arbitrary JSON data associated with the evaluation.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// Human-readable reasoning for the evaluation result.
	Reasoning *string `json:"reasoning,omitempty"`
	// Status of the evaluation execution.
	Status *string `json:"status,omitempty"`
	// Tags associated with the evaluation metric.
	Tags []string `json:"tags,omitempty"`
	// Value of the evaluation result.
	Value interface{} `json:"value,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsSpanEvaluationMetric instantiates a new LLMObsSpanEvaluationMetric object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsSpanEvaluationMetric() *LLMObsSpanEvaluationMetric {
	this := LLMObsSpanEvaluationMetric{}
	return &this
}

// NewLLMObsSpanEvaluationMetricWithDefaults instantiates a new LLMObsSpanEvaluationMetric object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsSpanEvaluationMetricWithDefaults() *LLMObsSpanEvaluationMetric {
	this := LLMObsSpanEvaluationMetric{}
	return &this
}

// GetAction returns the Action field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetAction() string {
	if o == nil || o.Action == nil {
		var ret string
		return ret
	}
	return *o.Action
}

// GetActionOk returns a tuple with the Action field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetActionOk() (*string, bool) {
	if o == nil || o.Action == nil {
		return nil, false
	}
	return o.Action, true
}

// HasAction returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasAction() bool {
	return o != nil && o.Action != nil
}

// SetAction gets a reference to the given string and assigns it to the Action field.
func (o *LLMObsSpanEvaluationMetric) SetAction(v string) {
	o.Action = &v
}

// GetAssessment returns the Assessment field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetAssessment() string {
	if o == nil || o.Assessment == nil {
		var ret string
		return ret
	}
	return *o.Assessment
}

// GetAssessmentOk returns a tuple with the Assessment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetAssessmentOk() (*string, bool) {
	if o == nil || o.Assessment == nil {
		return nil, false
	}
	return o.Assessment, true
}

// HasAssessment returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasAssessment() bool {
	return o != nil && o.Assessment != nil
}

// SetAssessment gets a reference to the given string and assigns it to the Assessment field.
func (o *LLMObsSpanEvaluationMetric) SetAssessment(v string) {
	o.Assessment = &v
}

// GetError returns the Error field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetError() LLMObsSpanEvaluationMetricError {
	if o == nil || o.Error == nil {
		var ret LLMObsSpanEvaluationMetricError
		return ret
	}
	return *o.Error
}

// GetErrorOk returns a tuple with the Error field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetErrorOk() (*LLMObsSpanEvaluationMetricError, bool) {
	if o == nil || o.Error == nil {
		return nil, false
	}
	return o.Error, true
}

// HasError returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasError() bool {
	return o != nil && o.Error != nil
}

// SetError gets a reference to the given LLMObsSpanEvaluationMetricError and assigns it to the Error field.
func (o *LLMObsSpanEvaluationMetric) SetError(v LLMObsSpanEvaluationMetricError) {
	o.Error = &v
}

// GetEvalMetricType returns the EvalMetricType field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetEvalMetricType() string {
	if o == nil || o.EvalMetricType == nil {
		var ret string
		return ret
	}
	return *o.EvalMetricType
}

// GetEvalMetricTypeOk returns a tuple with the EvalMetricType field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetEvalMetricTypeOk() (*string, bool) {
	if o == nil || o.EvalMetricType == nil {
		return nil, false
	}
	return o.EvalMetricType, true
}

// HasEvalMetricType returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasEvalMetricType() bool {
	return o != nil && o.EvalMetricType != nil
}

// SetEvalMetricType gets a reference to the given string and assigns it to the EvalMetricType field.
func (o *LLMObsSpanEvaluationMetric) SetEvalMetricType(v string) {
	o.EvalMetricType = &v
}

// GetEvalScope returns the EvalScope field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetEvalScope() string {
	if o == nil || o.EvalScope == nil {
		var ret string
		return ret
	}
	return *o.EvalScope
}

// GetEvalScopeOk returns a tuple with the EvalScope field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetEvalScopeOk() (*string, bool) {
	if o == nil || o.EvalScope == nil {
		return nil, false
	}
	return o.EvalScope, true
}

// HasEvalScope returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasEvalScope() bool {
	return o != nil && o.EvalScope != nil
}

// SetEvalScope gets a reference to the given string and assigns it to the EvalScope field.
func (o *LLMObsSpanEvaluationMetric) SetEvalScope(v string) {
	o.EvalScope = &v
}

// GetEvalVersion returns the EvalVersion field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetEvalVersion() string {
	if o == nil || o.EvalVersion == nil {
		var ret string
		return ret
	}
	return *o.EvalVersion
}

// GetEvalVersionOk returns a tuple with the EvalVersion field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetEvalVersionOk() (*string, bool) {
	if o == nil || o.EvalVersion == nil {
		return nil, false
	}
	return o.EvalVersion, true
}

// HasEvalVersion returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasEvalVersion() bool {
	return o != nil && o.EvalVersion != nil
}

// SetEvalVersion gets a reference to the given string and assigns it to the EvalVersion field.
func (o *LLMObsSpanEvaluationMetric) SetEvalVersion(v string) {
	o.EvalVersion = &v
}

// GetHigherIsBetter returns the HigherIsBetter field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetHigherIsBetter() bool {
	if o == nil || o.HigherIsBetter == nil {
		var ret bool
		return ret
	}
	return *o.HigherIsBetter
}

// GetHigherIsBetterOk returns a tuple with the HigherIsBetter field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetHigherIsBetterOk() (*bool, bool) {
	if o == nil || o.HigherIsBetter == nil {
		return nil, false
	}
	return o.HigherIsBetter, true
}

// HasHigherIsBetter returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasHigherIsBetter() bool {
	return o != nil && o.HigherIsBetter != nil
}

// SetHigherIsBetter gets a reference to the given bool and assigns it to the HigherIsBetter field.
func (o *LLMObsSpanEvaluationMetric) SetHigherIsBetter(v bool) {
	o.HigherIsBetter = &v
}

// GetLlmOutput returns the LlmOutput field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetLlmOutput() string {
	if o == nil || o.LlmOutput == nil {
		var ret string
		return ret
	}
	return *o.LlmOutput
}

// GetLlmOutputOk returns a tuple with the LlmOutput field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetLlmOutputOk() (*string, bool) {
	if o == nil || o.LlmOutput == nil {
		return nil, false
	}
	return o.LlmOutput, true
}

// HasLlmOutput returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasLlmOutput() bool {
	return o != nil && o.LlmOutput != nil
}

// SetLlmOutput gets a reference to the given string and assigns it to the LlmOutput field.
func (o *LLMObsSpanEvaluationMetric) SetLlmOutput(v string) {
	o.LlmOutput = &v
}

// GetMetadata returns the Metadata field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetMetadata() map[string]interface{} {
	if o == nil || o.Metadata == nil {
		var ret map[string]interface{}
		return ret
	}
	return o.Metadata
}

// GetMetadataOk returns a tuple with the Metadata field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetMetadataOk() (*map[string]interface{}, bool) {
	if o == nil || o.Metadata == nil {
		return nil, false
	}
	return &o.Metadata, true
}

// HasMetadata returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasMetadata() bool {
	return o != nil && o.Metadata != nil
}

// SetMetadata gets a reference to the given map[string]interface{} and assigns it to the Metadata field.
func (o *LLMObsSpanEvaluationMetric) SetMetadata(v map[string]interface{}) {
	o.Metadata = v
}

// GetReasoning returns the Reasoning field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetReasoning() string {
	if o == nil || o.Reasoning == nil {
		var ret string
		return ret
	}
	return *o.Reasoning
}

// GetReasoningOk returns a tuple with the Reasoning field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetReasoningOk() (*string, bool) {
	if o == nil || o.Reasoning == nil {
		return nil, false
	}
	return o.Reasoning, true
}

// HasReasoning returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasReasoning() bool {
	return o != nil && o.Reasoning != nil
}

// SetReasoning gets a reference to the given string and assigns it to the Reasoning field.
func (o *LLMObsSpanEvaluationMetric) SetReasoning(v string) {
	o.Reasoning = &v
}

// GetStatus returns the Status field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetStatus() string {
	if o == nil || o.Status == nil {
		var ret string
		return ret
	}
	return *o.Status
}

// GetStatusOk returns a tuple with the Status field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetStatusOk() (*string, bool) {
	if o == nil || o.Status == nil {
		return nil, false
	}
	return o.Status, true
}

// HasStatus returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasStatus() bool {
	return o != nil && o.Status != nil
}

// SetStatus gets a reference to the given string and assigns it to the Status field.
func (o *LLMObsSpanEvaluationMetric) SetStatus(v string) {
	o.Status = &v
}

// GetTags returns the Tags field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetTags() []string {
	if o == nil || o.Tags == nil {
		var ret []string
		return ret
	}
	return o.Tags
}

// GetTagsOk returns a tuple with the Tags field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetTagsOk() (*[]string, bool) {
	if o == nil || o.Tags == nil {
		return nil, false
	}
	return &o.Tags, true
}

// HasTags returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasTags() bool {
	return o != nil && o.Tags != nil
}

// SetTags gets a reference to the given []string and assigns it to the Tags field.
func (o *LLMObsSpanEvaluationMetric) SetTags(v []string) {
	o.Tags = v
}

// GetValue returns the Value field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetric) GetValue() interface{} {
	if o == nil || o.Value == nil {
		var ret interface{}
		return ret
	}
	return o.Value
}

// GetValueOk returns a tuple with the Value field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetric) GetValueOk() (*interface{}, bool) {
	if o == nil || o.Value == nil {
		return nil, false
	}
	return &o.Value, true
}

// HasValue returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetric) HasValue() bool {
	return o != nil && o.Value != nil
}

// SetValue gets a reference to the given interface{} and assigns it to the Value field.
func (o *LLMObsSpanEvaluationMetric) SetValue(v interface{}) {
	o.Value = v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsSpanEvaluationMetric) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Action != nil {
		toSerialize["action"] = o.Action
	}
	if o.Assessment != nil {
		toSerialize["assessment"] = o.Assessment
	}
	if o.Error != nil {
		toSerialize["error"] = o.Error
	}
	if o.EvalMetricType != nil {
		toSerialize["eval_metric_type"] = o.EvalMetricType
	}
	if o.EvalScope != nil {
		toSerialize["eval_scope"] = o.EvalScope
	}
	if o.EvalVersion != nil {
		toSerialize["eval_version"] = o.EvalVersion
	}
	if o.HigherIsBetter != nil {
		toSerialize["higher_is_better"] = o.HigherIsBetter
	}
	if o.LlmOutput != nil {
		toSerialize["llm_output"] = o.LlmOutput
	}
	if o.Metadata != nil {
		toSerialize["metadata"] = o.Metadata
	}
	if o.Reasoning != nil {
		toSerialize["reasoning"] = o.Reasoning
	}
	if o.Status != nil {
		toSerialize["status"] = o.Status
	}
	if o.Tags != nil {
		toSerialize["tags"] = o.Tags
	}
	if o.Value != nil {
		toSerialize["value"] = o.Value
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsSpanEvaluationMetric) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Action         *string                          `json:"action,omitempty"`
		Assessment     *string                          `json:"assessment,omitempty"`
		Error          *LLMObsSpanEvaluationMetricError `json:"error,omitempty"`
		EvalMetricType *string                          `json:"eval_metric_type,omitempty"`
		EvalScope      *string                          `json:"eval_scope,omitempty"`
		EvalVersion    *string                          `json:"eval_version,omitempty"`
		HigherIsBetter *bool                            `json:"higher_is_better,omitempty"`
		LlmOutput      *string                          `json:"llm_output,omitempty"`
		Metadata       map[string]interface{}           `json:"metadata,omitempty"`
		Reasoning      *string                          `json:"reasoning,omitempty"`
		Status         *string                          `json:"status,omitempty"`
		Tags           []string                         `json:"tags,omitempty"`
		Value          interface{}                      `json:"value,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"action", "assessment", "error", "eval_metric_type", "eval_scope", "eval_version", "higher_is_better", "llm_output", "metadata", "reasoning", "status", "tags", "value"})
	} else {
		return err
	}

	hasInvalidField := false
	o.Action = all.Action
	o.Assessment = all.Assessment
	if all.Error != nil && all.Error.UnparsedObject != nil && o.UnparsedObject == nil {
		hasInvalidField = true
	}
	o.Error = all.Error
	o.EvalMetricType = all.EvalMetricType
	o.EvalScope = all.EvalScope
	o.EvalVersion = all.EvalVersion
	o.HigherIsBetter = all.HigherIsBetter
	o.LlmOutput = all.LlmOutput
	o.Metadata = all.Metadata
	o.Reasoning = all.Reasoning
	o.Status = all.Status
	o.Tags = all.Tags
	o.Value = all.Value

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
