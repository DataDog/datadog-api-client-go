// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/packages/core/api/datadog"
)

// LLMObsSpanEvaluationMetricError Error information for an evaluation that failed or was skipped.
type LLMObsSpanEvaluationMetricError struct {
	// A description of the error. This may include reasons the evaluation was skipped or an error message generated while running the evaluation.
	Message *string `json:"message,omitempty"`
	// The steps required to resolve the error.
	RecommendedResolution *string `json:"recommended_resolution,omitempty"`
	// The stack trace associated with the evaluation error.
	Stack *string `json:"stack,omitempty"`
	// The error category. One of a fixed set of reasons indicating why the evaluation was skipped or failed.
	Type *string `json:"type,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject       map[string]interface{} `json:"-"`
	AdditionalProperties map[string]interface{} `json:"-"`
}

// NewLLMObsSpanEvaluationMetricError instantiates a new LLMObsSpanEvaluationMetricError object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewLLMObsSpanEvaluationMetricError() *LLMObsSpanEvaluationMetricError {
	this := LLMObsSpanEvaluationMetricError{}
	return &this
}

// NewLLMObsSpanEvaluationMetricErrorWithDefaults instantiates a new LLMObsSpanEvaluationMetricError object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewLLMObsSpanEvaluationMetricErrorWithDefaults() *LLMObsSpanEvaluationMetricError {
	this := LLMObsSpanEvaluationMetricError{}
	return &this
}

// GetMessage returns the Message field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetricError) GetMessage() string {
	if o == nil || o.Message == nil {
		var ret string
		return ret
	}
	return *o.Message
}

// GetMessageOk returns a tuple with the Message field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetricError) GetMessageOk() (*string, bool) {
	if o == nil || o.Message == nil {
		return nil, false
	}
	return o.Message, true
}

// HasMessage returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetricError) HasMessage() bool {
	return o != nil && o.Message != nil
}

// SetMessage gets a reference to the given string and assigns it to the Message field.
func (o *LLMObsSpanEvaluationMetricError) SetMessage(v string) {
	o.Message = &v
}

// GetRecommendedResolution returns the RecommendedResolution field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetricError) GetRecommendedResolution() string {
	if o == nil || o.RecommendedResolution == nil {
		var ret string
		return ret
	}
	return *o.RecommendedResolution
}

// GetRecommendedResolutionOk returns a tuple with the RecommendedResolution field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetricError) GetRecommendedResolutionOk() (*string, bool) {
	if o == nil || o.RecommendedResolution == nil {
		return nil, false
	}
	return o.RecommendedResolution, true
}

// HasRecommendedResolution returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetricError) HasRecommendedResolution() bool {
	return o != nil && o.RecommendedResolution != nil
}

// SetRecommendedResolution gets a reference to the given string and assigns it to the RecommendedResolution field.
func (o *LLMObsSpanEvaluationMetricError) SetRecommendedResolution(v string) {
	o.RecommendedResolution = &v
}

// GetStack returns the Stack field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetricError) GetStack() string {
	if o == nil || o.Stack == nil {
		var ret string
		return ret
	}
	return *o.Stack
}

// GetStackOk returns a tuple with the Stack field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetricError) GetStackOk() (*string, bool) {
	if o == nil || o.Stack == nil {
		return nil, false
	}
	return o.Stack, true
}

// HasStack returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetricError) HasStack() bool {
	return o != nil && o.Stack != nil
}

// SetStack gets a reference to the given string and assigns it to the Stack field.
func (o *LLMObsSpanEvaluationMetricError) SetStack(v string) {
	o.Stack = &v
}

// GetType returns the Type field value if set, zero value otherwise.
func (o *LLMObsSpanEvaluationMetricError) GetType() string {
	if o == nil || o.Type == nil {
		var ret string
		return ret
	}
	return *o.Type
}

// GetTypeOk returns a tuple with the Type field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *LLMObsSpanEvaluationMetricError) GetTypeOk() (*string, bool) {
	if o == nil || o.Type == nil {
		return nil, false
	}
	return o.Type, true
}

// HasType returns a boolean if a field has been set.
func (o *LLMObsSpanEvaluationMetricError) HasType() bool {
	return o != nil && o.Type != nil
}

// SetType gets a reference to the given string and assigns it to the Type field.
func (o *LLMObsSpanEvaluationMetricError) SetType(v string) {
	o.Type = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o LLMObsSpanEvaluationMetricError) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Message != nil {
		toSerialize["message"] = o.Message
	}
	if o.RecommendedResolution != nil {
		toSerialize["recommended_resolution"] = o.RecommendedResolution
	}
	if o.Stack != nil {
		toSerialize["stack"] = o.Stack
	}
	if o.Type != nil {
		toSerialize["type"] = o.Type
	}

	for key, value := range o.AdditionalProperties {
		toSerialize[key] = value
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *LLMObsSpanEvaluationMetricError) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Message               *string `json:"message,omitempty"`
		RecommendedResolution *string `json:"recommended_resolution,omitempty"`
		Stack                 *string `json:"stack,omitempty"`
		Type                  *string `json:"type,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	additionalProperties := make(map[string]interface{})
	if err = datadog.UnmarshalUseNumber(bytes, &additionalProperties); err == nil {
		datadog.DeleteKeys(additionalProperties, &[]string{"message", "recommended_resolution", "stack", "type"})
	} else {
		return err
	}
	o.Message = all.Message
	o.RecommendedResolution = all.RecommendedResolution
	o.Stack = all.Stack
	o.Type = all.Type

	if len(additionalProperties) > 0 {
		o.AdditionalProperties = additionalProperties
	}

	return nil
}
