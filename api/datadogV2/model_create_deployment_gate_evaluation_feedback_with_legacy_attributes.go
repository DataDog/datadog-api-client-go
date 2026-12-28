// Unless explicitly stated otherwise all files in this repository are licensed under the Apache-2.0 License.
// This product includes software developed at Datadog (https://www.datadoghq.com/).
// Copyright 2019-Present Datadog, Inc.

package datadogV2

import (
	"fmt"

	"github.com/google/uuid"

	"github.com/DataDog/datadog-api-client-go/v2/api/datadog"
)

// CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes Attributes for using the legacy `feedback` field to create feedback on a deployment gate evaluation or one of its rule evaluations.
type CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes struct {
	// Optional free-text explanation for the verdict. The comment must be 2000 characters or fewer and must not contain NUL characters.
	Comment *string `json:"comment,omitempty"`
	// Legacy feedback alias accepted when `verdict` is omitted.
	// - `accurate`: Maps to `correct`.
	// - `false_positive`: Maps to `incorrect`.
	Feedback DeploymentGateFeedbackLegacyValue `json:"feedback"`
	// Notification context associated with the feedback.
	// - `blocking`: A blocking gate evaluation failure.
	// - `dry_run`: A gate evaluated in dry-run mode.
	// - `shadow`: A shadow rule evaluation.
	// - `dry_run_rule_failure`: A dry-run rule failure on an evaluation where the gate itself did not fail.
	NotificationKind *DeploymentGateFeedbackNotificationKind `json:"notification_kind,omitempty"`
	// Rule evaluation UUID belonging to the gate evaluation. Omit for gate-level feedback.
	RuleEvaluationId *uuid.UUID `json:"rule_evaluation_id,omitempty"`
	// UnparsedObject contains the raw value of the object if there was an error when deserializing into the struct
	UnparsedObject map[string]interface{} `json:"-"`
}

// NewCreateDeploymentGateEvaluationFeedbackWithLegacyAttributes instantiates a new CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes object.
// This constructor will assign default values to properties that have it defined,
// and makes sure properties required by API are set, but the set of arguments
// will change when the set of required properties is changed.
func NewCreateDeploymentGateEvaluationFeedbackWithLegacyAttributes(feedback DeploymentGateFeedbackLegacyValue) *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes {
	this := CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes{}
	this.Feedback = feedback
	return &this
}

// NewCreateDeploymentGateEvaluationFeedbackWithLegacyAttributesWithDefaults instantiates a new CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes object.
// This constructor will only assign default values to properties that have it defined,
// but it doesn't guarantee that properties required by API are set.
func NewCreateDeploymentGateEvaluationFeedbackWithLegacyAttributesWithDefaults() *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes {
	this := CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes{}
	return &this
}

// GetComment returns the Comment field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetComment() string {
	if o == nil || o.Comment == nil {
		var ret string
		return ret
	}
	return *o.Comment
}

// GetCommentOk returns a tuple with the Comment field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetCommentOk() (*string, bool) {
	if o == nil || o.Comment == nil {
		return nil, false
	}
	return o.Comment, true
}

// HasComment returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) HasComment() bool {
	return o != nil && o.Comment != nil
}

// SetComment gets a reference to the given string and assigns it to the Comment field.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) SetComment(v string) {
	o.Comment = &v
}

// GetFeedback returns the Feedback field value.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetFeedback() DeploymentGateFeedbackLegacyValue {
	if o == nil {
		var ret DeploymentGateFeedbackLegacyValue
		return ret
	}
	return o.Feedback
}

// GetFeedbackOk returns a tuple with the Feedback field value
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetFeedbackOk() (*DeploymentGateFeedbackLegacyValue, bool) {
	if o == nil {
		return nil, false
	}
	return &o.Feedback, true
}

// SetFeedback sets field value.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) SetFeedback(v DeploymentGateFeedbackLegacyValue) {
	o.Feedback = v
}

// GetNotificationKind returns the NotificationKind field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetNotificationKind() DeploymentGateFeedbackNotificationKind {
	if o == nil || o.NotificationKind == nil {
		var ret DeploymentGateFeedbackNotificationKind
		return ret
	}
	return *o.NotificationKind
}

// GetNotificationKindOk returns a tuple with the NotificationKind field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetNotificationKindOk() (*DeploymentGateFeedbackNotificationKind, bool) {
	if o == nil || o.NotificationKind == nil {
		return nil, false
	}
	return o.NotificationKind, true
}

// HasNotificationKind returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) HasNotificationKind() bool {
	return o != nil && o.NotificationKind != nil
}

// SetNotificationKind gets a reference to the given DeploymentGateFeedbackNotificationKind and assigns it to the NotificationKind field.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) SetNotificationKind(v DeploymentGateFeedbackNotificationKind) {
	o.NotificationKind = &v
}

// GetRuleEvaluationId returns the RuleEvaluationId field value if set, zero value otherwise.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetRuleEvaluationId() uuid.UUID {
	if o == nil || o.RuleEvaluationId == nil {
		var ret uuid.UUID
		return ret
	}
	return *o.RuleEvaluationId
}

// GetRuleEvaluationIdOk returns a tuple with the RuleEvaluationId field value if set, nil otherwise
// and a boolean to check if the value has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) GetRuleEvaluationIdOk() (*uuid.UUID, bool) {
	if o == nil || o.RuleEvaluationId == nil {
		return nil, false
	}
	return o.RuleEvaluationId, true
}

// HasRuleEvaluationId returns a boolean if a field has been set.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) HasRuleEvaluationId() bool {
	return o != nil && o.RuleEvaluationId != nil
}

// SetRuleEvaluationId gets a reference to the given uuid.UUID and assigns it to the RuleEvaluationId field.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) SetRuleEvaluationId(v uuid.UUID) {
	o.RuleEvaluationId = &v
}

// MarshalJSON serializes the struct using spec logic.
func (o CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) MarshalJSON() ([]byte, error) {
	toSerialize := map[string]interface{}{}
	if o.UnparsedObject != nil {
		return datadog.Marshal(o.UnparsedObject)
	}
	if o.Comment != nil {
		toSerialize["comment"] = o.Comment
	}
	toSerialize["feedback"] = o.Feedback
	if o.NotificationKind != nil {
		toSerialize["notification_kind"] = o.NotificationKind
	}
	if o.RuleEvaluationId != nil {
		toSerialize["rule_evaluation_id"] = o.RuleEvaluationId
	}
	return datadog.Marshal(toSerialize)
}

// UnmarshalJSON deserializes the given payload.
func (o *CreateDeploymentGateEvaluationFeedbackWithLegacyAttributes) UnmarshalJSON(bytes []byte) (err error) {
	all := struct {
		Comment          *string                                 `json:"comment,omitempty"`
		Feedback         *DeploymentGateFeedbackLegacyValue      `json:"feedback"`
		NotificationKind *DeploymentGateFeedbackNotificationKind `json:"notification_kind,omitempty"`
		RuleEvaluationId *uuid.UUID                              `json:"rule_evaluation_id,omitempty"`
	}{}
	if err = datadog.Unmarshal(bytes, &all); err != nil {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}
	if all.Feedback == nil {
		return fmt.Errorf("required field feedback missing")
	}

	hasInvalidField := false
	o.Comment = all.Comment
	if !all.Feedback.IsValid() {
		hasInvalidField = true
	} else {
		o.Feedback = *all.Feedback
	}
	if all.NotificationKind != nil && !all.NotificationKind.IsValid() {
		hasInvalidField = true
	} else {
		o.NotificationKind = all.NotificationKind
	}
	o.RuleEvaluationId = all.RuleEvaluationId

	if hasInvalidField {
		return datadog.Unmarshal(bytes, &o.UnparsedObject)
	}

	return nil
}
