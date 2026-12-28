// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// UpdateDeploymentGateEvaluationFeedbackAttributes Attributes for updating existing deployment gate evaluation feedback.
// At least one of `verdict` (or legacy `feedback`) or `comment` must be provided.
type UpdateDeploymentGateEvaluationFeedbackAttributes struct {
	// Updated free-text comment. The comment must be 2000 characters or fewer and must not contain NUL characters.
	// Pass an empty string to clear the existing comment. Omit the field or pass `null` to leave the comment unchanged.
	Comment datadog.NullableString `json:"comment,omitempty"`
	// Legacy feedback alias accepted when `verdict` is omitted.
	// - `accurate`: Maps to `correct`.
	// - `false_positive`: Maps to `incorrect`.
	Feedback *DeploymentGateFeedbackLegacyValue `json:"feedback,omitempty"`
	// User verdict on whether the gate or rule evaluation outcome was correct.
	// - `correct`: The evaluation outcome was accurate.
	// - `incorrect`: The evaluation outcome was wrong (for example, a false positive or false negative).
	Verdict *DeploymentGateFeedbackVerdict `json:"verdict,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewUpdateDeploymentGateEvaluationFeedbackAttributes instantiates a new UpdateDeploymentGateEvaluationFeedbackAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewUpdateDeploymentGateEvaluationFeedbackAttributes() *UpdateDeploymentGateEvaluationFeedbackAttributes {
	this := UpdateDeploymentGateEvaluationFeedbackAttributes{}
	return &this
}

// NewUpdateDeploymentGateEvaluationFeedbackAttributesWithDefaults instantiates a new UpdateDeploymentGateEvaluationFeedbackAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewUpdateDeploymentGateEvaluationFeedbackAttributesWithDefaults() *UpdateDeploymentGateEvaluationFeedbackAttributes {
	this := UpdateDeploymentGateEvaluationFeedbackAttributes{}
	return &this
}

// GetComment returns the Comment field value if set, zero value otherwise (both if not set or set to explicit null).
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetComment() string {
	if o == nil || o.Comment.Get() == nil {
		var ret string
		return ret
	}
	return *o.Comment.Get()
}

// GetCommentOk returns a tuple with the Comment field value if set, nil otherwise
// and a boolean to check if the value has been set.
// NOTE: If the value is an explicit nil, `nil, true` will be returned.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetCommentOk() (*string, bool) {
	if o == nil {
		return nil, false
	}
	return o.Comment.Get(), o.Comment.IsSet()
}

// HasComment returns a boolean if a field has been set.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) HasComment() bool {
	return o != nil && o.Comment.IsSet()
}

// SetComment gets a reference to the given datadog.NullableString and assigns it to the Comment field.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) SetComment(v string) {
	o.Comment.Set(&v)
}

// SetCommentNil sets the value for Comment to be an explicit nil.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) SetCommentNil() {
	o.Comment.Set(nil)
}

// UnsetComment ensures that no value is present for Comment, not even an explicit nil.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) UnsetComment() {
	o.Comment.Unset()
}

// GetFeedback returns the Feedback field value if set, zero value otherwise.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetFeedback() DeploymentGateFeedbackLegacyValue {
	if o == nil || o.Feedback == nil {
		var ret DeploymentGateFeedbackLegacyValue
		return ret
	}
	return *o.Feedback
}

// GetFeedbackOk returns a tuple with the Feedback field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetFeedbackOk() (*DeploymentGateFeedbackLegacyValue, bool) {
	if o == nil || o.Feedback == nil {
		return nil, false
	}
	return o.Feedback, true
}

// HasFeedback returns a boolean if a field has been set.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) HasFeedback() bool {
	return o != nil && o.Feedback != nil
}

// SetFeedback gets a reference to the given DeploymentGateFeedbackLegacyValue and assigns it to the Feedback field.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) SetFeedback(v DeploymentGateFeedbackLegacyValue) {
	o.Feedback = &v
}

// GetVerdict returns the Verdict field value if set, zero value otherwise.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetVerdict() DeploymentGateFeedbackVerdict {
	if o == nil || o.Verdict == nil {
		var ret DeploymentGateFeedbackVerdict
		return ret
	}
	return *o.Verdict
}

// GetVerdictOk returns a tuple with the Verdict field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) GetVerdictOk() (*DeploymentGateFeedbackVerdict, bool) {
	if o == nil || o.Verdict == nil {
		return nil, false
	}
	return o.Verdict, true
}

// HasVerdict returns a boolean if a field has been set.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) HasVerdict() bool {
	return o != nil && o.Verdict != nil
}

// SetVerdict gets a reference to the given DeploymentGateFeedbackVerdict and assigns it to the Verdict field.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) SetVerdict(v DeploymentGateFeedbackVerdict) {
	o.Verdict = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o UpdateDeploymentGateEvaluationFeedbackAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Comment.IsSet() {
		toSerialize["comment"] = o.Comment.Get()
	}
	if o.Feedback != nil {
		toSerialize["feedback"] = o.Feedback
	}
	if o.Verdict != nil {
		toSerialize["verdict"] = o.Verdict
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *UpdateDeploymentGateEvaluationFeedbackAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Comment  datadog.NullableString             `json:"comment,omitempty"`
		Feedback *DeploymentGateFeedbackLegacyValue `json:"feedback,omitempty"`
		Verdict  *DeploymentGateFeedbackVerdict     `json:"verdict,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	hasInvalidField := false
	o.Comment = all.Comment
	if all.Feedback != nil && !all.Feedback.IsValid() {
		hasInvalidField = true
	} else {
		o.Feedback = all.Feedback
	}
	if all.Verdict != nil && !all.Verdict.IsValid() {
		hasInvalidField = true
	} else {
		o.Verdict = all.Verdict
	}

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
